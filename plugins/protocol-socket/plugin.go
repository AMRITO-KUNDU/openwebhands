// Package socket serves the openwebhands command protocol over a Unix socket.
// It is the daemon side of the CLI: a coding agent runs `openwebhands click 3`
// and the framework — which owns the browser session, the waits, the element
// resolution and the stable refs — does the hard part.
package socket

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// Request is one CLI command.
type Request struct {
	Op   string         `json:"op"`
	Args map[string]any `json:"args,omitempty"`
	// Client optionally names the caller, giving it its own workspace. Leave it
	// empty for the shared one — the normal case, where one person drives one
	// browser from several shells and expects the page to persist between
	// commands.
	Client string `json:"client,omitempty"`
}

// Response is the result of a command.
type Response struct {
	OK   bool   `json:"ok"`
	Text string `json:"text,omitempty"`
	Err  string `json:"err,omitempty"`
}

// Protocol implements kernel.Plugin.
type Protocol struct {
	path       string
	browser    contracts.Browser
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	session    contracts.SessionStore
	observer   contracts.Observer
	captcha    contracts.Captcha
	recorder   contracts.Recorder
	bus        contracts.EventBus
	tab        contracts.Tab
	listener   net.Listener

	// Per-client isolation: a workspace each, with a default fallback.
	workspaces contracts.WorkspacePool
	def        contracts.Workspace
}

// New creates a socket protocol bound to the given socket path.
func New(path string) *Protocol {
	if path == "" {
		path = DefaultPath()
	}
	return &Protocol{path: path}
}

// DefaultPath is the default socket location ($OPENWEBHANDS_SOCK or the temp dir).
func DefaultPath() string {
	if p := contracts.Env("SOCK"); p != "" {
		return p
	}
	// os.TempDir is /tmp on Unix and %LOCALAPPDATA%\Temp on Windows. The old
	// hardcoded "/tmp/..." resolved to C:\tmp\openwebhands.sock there, and that
	// directory usually does not exist — so the daemon could not start at all
	// unless the socket variable was set by hand.
	return filepath.Join(os.TempDir(), "openwebhands.sock")
}

func (p *Protocol) Name() string { return "protocol-socket" }

func (p *Protocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-socket",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"cli"},
	}
}

// wsFor resolves the calling connection's workspace, so two terminals sharing
// the daemon keep their own page, refs and action state.
func (p *Protocol) wsFor(ctx context.Context) contracts.Workspace {
	if p.workspaces != nil {
		if id := contracts.ClientID(ctx); id != "" {
			if w, err := p.workspaces.For(id); err == nil {
				return w
			}
		}
	}
	return p.def
}

// obsFor returns the observer for the calling connection's tab.
func (p *Protocol) obsFor(ctx context.Context) contracts.Observer {
	if o, ok := p.wsFor(ctx).Tab().(contracts.Observer); ok {
		return o
	}
	return p.observer
}

func (p *Protocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.browser = deps.Browser
	p.mapper = deps.Mapper
	p.dispatcher = deps.Dispatcher
	p.session = deps.Session
	p.tab = deps.Tab
	p.observer = deps.Observer
	p.captcha = deps.Captcha
	p.recorder = deps.Recorder
	p.bus = deps.Bus
	if p.observer == nil {
		if obs, ok := deps.Tab.(contracts.Observer); ok {
			p.observer = obs
		}
	}
	p.workspaces = deps.Workspaces
	p.def = contracts.NewWorkspace(deps.Tab, deps.Mapper, deps.Dispatcher)
	return nil
}

func (p *Protocol) Start(ctx context.Context) error {
	_ = os.Remove(p.path)
	l, err := net.Listen("unix", p.path)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", p.path, err)
	}
	p.listener = l
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go p.serveConn(ctx, conn)
		}
	}()
	return nil
}

func (p *Protocol) Stop(ctx context.Context) error {
	if p.listener != nil {
		return p.listener.Close()
	}
	return nil
}

func (p *Protocol) serveConn(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	// Deliberately no per-connection identity: the daemon is a single-user
	// surface, and a workspace per connection would give every command its own
	// tab — so `open` in one command and `map` in the next would see different
	// pages. Per-client isolation belongs to the HTTP transport, where many
	// agents really do share one daemon.
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeResp(conn, Response{Err: "bad request: " + err.Error()})
			continue
		}
		writeResp(conn, p.dispatch(ctx, req))
		if req.Op == "shutdown" {
			os.Exit(0)
		}
	}
}

func writeResp(conn net.Conn, r Response) {
	b, _ := json.Marshal(r)
	_, _ = conn.Write(append(b, '\n'))
}

// dispatch runs one command. This is the whole CLI surface.
// elementRef returns the handle to act on: an explicit ref, or the one element a
// person's description refers to. An ambiguous target is refused, not guessed —
// that refusal is what stops a misclick.
func (p *Protocol) elementRef(ctx context.Context, req Request) (string, error) {
	if r := argStr(req, "ref"); r != "" {
		return r, nil
	}
	target := argStr(req, "target")
	if target == "" {
		return "", fmt.Errorf("give a ref, or a target (the element's visible name)")
	}
	matches, err := p.wsFor(ctx).Mapper().Resolve(ctx, p.wsFor(ctx).Tab(), target)
	if err != nil {
		return "", err
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("nothing matches %q — run `openwebhands look` to see the page", target)
	case 1:
		return matches[0].Handle, nil
	default:
		var sb strings.Builder
		fmt.Fprintf(&sb, "%q matches %d elements, so I have not acted. Say which, by ref:", target, len(matches))
		for _, m := range matches {
			line := fmt.Sprintf("[%s] %s %q", m.Handle, m.Role, m.Name)
			if c := m.Attrs["context"]; c != "" {
				line += " — in " + c
			}
			fmt.Fprintf(&sb, "\n  %s", line)
		}
		return "", fmt.Errorf("%s", sb.String())
	}
}

func (p *Protocol) dispatch(ctx context.Context, req Request) Response {
	if req.Client != "" {
		ctx = contracts.WithClientID(ctx, req.Client)
	}
	switch req.Op {
	case "ping":
		return Response{OK: true, Text: "pong"}
	case "url":
		u, err := p.wsFor(ctx).Tab().URL(ctx)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: u}

	case "navigate", "open":
		url := argStr(req, "url")
		if url == "" {
			return Response{Err: "url is required"}
		}
		res, err := p.wsFor(ctx).Dispatcher().Navigate(ctx, p.wsFor(ctx).Tab(), url)
		return p.action(res, err, "navigated")

	case "back":
		if err := p.wsFor(ctx).Tab().Back(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "went back"}
	case "forward":
		if err := p.wsFor(ctx).Tab().Forward(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "went forward"}
	case "reload":
		if err := p.wsFor(ctx).Tab().Reload(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "reloaded"}

	case "read":
		c, err := p.wsFor(ctx).Mapper().Read(ctx, p.wsFor(ctx).Tab(), contracts.ReadOptions{
			MaxChars: argInt(req, "max_chars", 0),
			Offset:   argInt(req, "offset", 0),
			Selector: argStr(req, "selector"),
		})
		if err != nil {
			return Response{Err: err.Error()}
		}
		text := c.Text
		if c.Truncated {
			text += fmt.Sprintf("\n\n[truncated at %d of %d chars; continue with --offset %d]",
				len(c.Text), c.TotalChars, len(c.Text))
		}
		return Response{OK: true, Text: text}

	case "map":
		state, err := p.wsFor(ctx).Mapper().Map(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return Response{Err: err.Error()}
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "Page: %q — %s\n", state.Title, state.URL)
		for _, el := range state.Elements {
			fmt.Fprintf(&sb, "[%s] %s", el.Handle, el.Role)
			if el.Name != "" {
				fmt.Fprintf(&sb, " %q", el.Name)
			}
			if len(el.State) > 0 {
				fmt.Fprintf(&sb, " (%s)", strings.Join(el.State, ", "))
			}
			sb.WriteByte('\n')
		}
		return Response{OK: true, Text: strings.TrimRight(sb.String(), "\n")}
	case "snapshot":
		view, err := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: view.Outline}

	case "download":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		dl, err := p.browser.WaitDownload(ctx, argStr(req, "dir"), func() error {
			_, cerr := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), ref)
			return cerr
		})
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: fmt.Sprintf("downloaded %s (%d bytes) to %s", dl.Name, dl.Bytes, dl.Path)}
	case "look":
		view, err := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return Response{Err: err.Error()}
		}
		// The CLI starts with the full delta-first outline. A caller that only
		// needs actionable targets can opt into the lean list with --mode compact.
		if q, _ := req.Args["query"].(string); strings.TrimSpace(q) != "" {
			return Response{OK: true, Text: view.CompactMatching(q)}
		}
		if m, _ := req.Args["mode"].(string); strings.EqualFold(strings.TrimSpace(m), "compact") {
			return Response{OK: true, Text: view.Compact()}
		}
		return Response{OK: true, Text: view.Outline}
	case "captcha":
		if p.captcha == nil {
			return Response{OK: true, Text: "no captcha solver is configured"}
		}
		msg, err := p.captcha.Solve(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: msg}
	case "click":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), ref)
		return p.action(res, err, "clicked")
	case "ask":
		v, _ := req.Args["answer"].(string)
		if v != "" {
			a, ok := contracts.PendingAsk()
			if !ok || a.Field == "" {
				return Response{Err: "an answer needs something pending that takes one"}
			}
			ref, err := p.wsFor(ctx).Mapper().Resolve(ctx, p.wsFor(ctx).Tab(), a.Field)
			if err != nil || len(ref) == 0 {
				return Response{Err: "no field matches " + a.Field}
			}
			res, ferr := p.wsFor(ctx).Dispatcher().Fill(ctx, p.wsFor(ctx).Tab(), ref[0].Handle, v)
			if ferr != nil {
				return Response{Err: ferr.Error()}
			}
			_, _ = p.wsFor(ctx).Dispatcher().Keys(ctx, p.wsFor(ctx).Tab(), "Enter")
			contracts.ClearAsk()
			return p.action(res, nil, "answered")
		}
		a, ok := contracts.PendingAsk()
		if !ok {
			return Response{OK: true, Text: "nothing on this page needs a person"}
		}
		return Response{OK: true, Text: fmt.Sprintf("waiting on %s: %s (field %q)", a.Kind, a.Detail, a.Field)}
	case "record":
		rec := p.recorder
		if rec == nil {
			return Response{Err: "recording is not available in this build"}
		}
		switch argStr(req, "action") {
		case "start":
			ms := argInt(req, "interval_ms", 400)
			if ms <= 0 {
				ms = 400
			}
			if err := rec.Start(p.wsFor(ctx).Tab(), argStr(req, "dir"), time.Duration(ms)*time.Millisecond); err != nil {
				return Response{Err: err.Error()}
			}
			return Response{OK: true, Text: "recording"}
		case "stop":
			sum, err := rec.Stop()
			if err != nil {
				return Response{Err: err.Error()}
			}
			note := ""
			if sum.Video != "" {
				note = " — " + sum.Video
			} else if sum.VideoErr != "" {
				note = " (" + sum.VideoErr + ")"
			}
			return Response{OK: true, Text: fmt.Sprintf("recorded %d frames over %.1fs to %s%s", sum.Frames, sum.Seconds, sum.Dir, note)}
		default:
			return Response{Err: "action must be start or stop"}
		}
	case "webmcp":
		tab := p.wsFor(ctx).Tab()
		name := argStr(req, "name")
		if name == "" {
			tools, err := tab.WebMCPTools(ctx)
			if err != nil {
				return Response{Err: err.Error()}
			}
			var sb strings.Builder
			for _, tl := range tools {
				fmt.Fprintf(&sb, "%s", tl.Name)
				if tl.Description != "" {
					fmt.Fprintf(&sb, " — %s", tl.Description)
				}
				sb.WriteString("\n")
			}
			if sb.Len() == 0 {
				return Response{OK: true, Text: "this page exposes no tools to agents"}
			}
			return Response{OK: true, Text: sb.String()}
		}
		var args map[string]any
		if raw := argStr(req, "arguments"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &args); err != nil {
				return Response{Err: "arguments must be a JSON object: " + err.Error()}
			}
		}
		out, err := tab.WebMCPCall(ctx, name, args)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: out}
	case "scroll":
		dy, _ := req.Args["dy"].(float64)
		dx, _ := req.Args["dx"].(float64)
		res, err := p.wsFor(ctx).Dispatcher().Scroll(ctx, p.wsFor(ctx).Tab(), dx, dy)
		return p.action(res, err, "scrolled")
	case "keys":
		k, _ := req.Args["keys"].(string)
		res, err := p.wsFor(ctx).Dispatcher().Keys(ctx, p.wsFor(ctx).Tab(), k)
		return p.action(res, err, "pressed")
	case "hover":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Hover(ctx, p.wsFor(ctx).Tab(), ref)
		return p.action(res, err, "hovered")
	case "drag":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		dx := argFloat(req, "dx", 0)
		dy := argFloat(req, "dy", 0)
		res, err := p.wsFor(ctx).Dispatcher().Drag(ctx, p.wsFor(ctx).Tab(), ref, dx, dy)
		return p.action(res, err, "dragged")
	case "fill":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Fill(ctx, p.wsFor(ctx).Tab(), ref, argStr(req, "value"))
		return p.action(res, err, "filled")
	case "select":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Select(ctx, p.wsFor(ctx).Tab(), ref, argStr(req, "value"))
		return p.action(res, err, "selected")
	case "check":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Check(ctx, p.wsFor(ctx).Tab(), ref, argBool(req, "checked", true))
		return p.action(res, err, "checked")
	case "upload":
		ref, err := p.elementRef(ctx, req)
		if err != nil {
			return Response{Err: err.Error()}
		}
		res, err := p.wsFor(ctx).Dispatcher().Upload(ctx, p.wsFor(ctx).Tab(), ref, argStr(req, "path"))
		return p.action(res, err, "uploaded")
	case "submit":
		res, err := p.wsFor(ctx).Dispatcher().Submit(ctx, p.wsFor(ctx).Tab(), argStr(req, "ref"))
		return p.action(res, err, "submitted")

	case "eval":
		script := argStr(req, "script")
		if script == "" {
			return Response{Err: "script is required"}
		}
		out, err := p.wsFor(ctx).Dispatcher().Eval(ctx, p.wsFor(ctx).Tab(), script)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: out}
	case "extract":
		fields := argStr(req, "fields")
		if fields == "" {
			return Response{Err: "fields is required"}
		}
		out, err := p.wsFor(ctx).Dispatcher().Extract(ctx, p.wsFor(ctx).Tab(), fields)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: out}
	case "assert":
		cond := argStr(req, "condition")
		if cond == "" {
			return Response{Err: "condition is required"}
		}
		res, err := p.wsFor(ctx).Dispatcher().Assert(ctx, p.wsFor(ctx).Tab(), cond)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: res.OK, Text: res.Message}
	case "totp":
		secret := argStr(req, "secret")
		if secret == "" {
			return Response{Err: "secret is required"}
		}
		code, err := p.wsFor(ctx).Dispatcher().TOTP(secret)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: code}

	case "screenshot":
		png, err := p.wsFor(ctx).Tab().Screenshot(ctx, argBool(req, "full_page", false))
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: base64.StdEncoding.EncodeToString(png)}
	case "console":
		if p.obsFor(ctx) == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatConsole(p.obsFor(ctx).Console())}
	case "network":
		if p.obsFor(ctx) == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatNetwork(p.obsFor(ctx).Network())}
	case "dialogs":
		if p.obsFor(ctx) == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatDialogs(p.obsFor(ctx).Dialogs())}
	case "clear_events":
		if p.obsFor(ctx) != nil {
			p.obsFor(ctx).ClearEvents()
		}
		return Response{OK: true, Text: "cleared"}

	case "find":
		els, err := p.wsFor(ctx).Mapper().Find(ctx, p.wsFor(ctx).Tab(), argStr(req, "query"), argStr(req, "by"))
		if err != nil {
			return Response{Err: err.Error()}
		}
		var sb strings.Builder
		for _, e := range els {
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
		}
		if sb.Len() == 0 {
			return Response{OK: true, Text: "no matches"}
		}
		return Response{OK: true, Text: strings.TrimRight(sb.String(), "\n")}
	case "emulate":
		em := contracts.Emulation{
			Width:            argInt(req, "width", 0),
			Height:           argInt(req, "height", 0),
			DeviceScale:      argFloat(req, "device_scale", 0),
			Mobile:           argBool(req, "mobile", false),
			UserAgent:        argStr(req, "user_agent"),
			Timezone:         argStr(req, "timezone"),
			Locale:           argStr(req, "locale"),
			Latitude:         argFloat(req, "latitude", 0),
			Longitude:        argFloat(req, "longitude", 0),
			Offline:          argBool(req, "offline", false),
			ColorScheme:      argStr(req, "color_scheme"),
			CPUThrottle:      argFloat(req, "cpu_throttle", 0),
			NetworkLatencyMS: argInt(req, "latency_ms", 0),
			DownloadKbps:     argInt(req, "download_kbps", 0),
			UploadKbps:       argInt(req, "upload_kbps", 0),
			MediaFeatures:    contracts.MediaFeatures(argStr(req, "reduced_motion"), argStr(req, "forced_colors"), argStr(req, "contrast")),
		}
		if err := p.wsFor(ctx).Tab().Emulate(ctx, em); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "emulated"}
	case "pdf":
		data, err := p.wsFor(ctx).Tab().PDF(ctx, contracts.PDFOptions{
			Landscape:       argBool(req, "landscape", false),
			PrintBackground: argBool(req, "background", false),
		})
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: base64.StdEncoding.EncodeToString(data)}
	case "block":
		var pats []string
		for _, s := range strings.Split(argStr(req, "patterns"), ",") {
			if s = strings.TrimSpace(s); s != "" {
				pats = append(pats, s)
			}
		}
		if err := p.wsFor(ctx).Tab().BlockURLs(ctx, pats); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: fmt.Sprintf("blocked %d pattern(s)", len(pats))}

	case "wait":
		cond := argStr(req, "condition")
		if cond == "" {
			return Response{Err: "condition is required"}
		}
		timeout := time.Duration(argInt(req, "timeout_ms", 30000)) * time.Millisecond
		if err := p.wsFor(ctx).Tab().WaitFor(ctx, cond, timeout); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "condition met"}

	case "tabs":
		return p.tabs(ctx, req)

	case "session":
		if p.session == nil {
			return Response{Err: "session store is not available"}
		}
		path := argStr(req, "path")
		switch argStr(req, "action") {
		case "save":
			st, err := p.session.Save(ctx, path)
			if err != nil {
				return Response{Err: err.Error()}
			}
			return Response{OK: true, Text: fmt.Sprintf("saved %d cookies to %s", len(st.Cookies), path)}
		case "load":
			if err := p.session.Load(ctx, path); err != nil {
				return Response{Err: err.Error()}
			}
			return Response{OK: true, Text: "session restored from " + path}
		default:
			return Response{Err: "session action must be save|load"}
		}

	case "shutdown":
		return Response{OK: true, Text: "bye"}

	default:
		return Response{Err: "unknown command: " + req.Op}
	}
}

// action formats an action result plus its delta.
func (p *Protocol) action(res contracts.ActionResult, err error, verb string) Response {
	// Publish what happened, so a webhook, a metrics counter or an SSE listener
	// sees a CLI-driven action the same way it sees one driven over MCP. Only the
	// MCP surface published before, which meant the events that reach a backend
	// depended on which door the caller came in through.
	if p.bus != nil {
		ok := err == nil && res.OK
		p.bus.Publish("action.after", contracts.Event{
			Topic:     "action.after",
			Timestamp: time.Now(),
			Source:    "socket",
			Payload:   map[string]any{"action": verb, "ok": ok},
		})
	}
	if err != nil {
		return Response{Err: err.Error()}
	}
	if !res.OK {
		return Response{OK: false, Err: res.Message}
	}
	out := res.Message
	if out == "" {
		out = verb
	}
	if res.Delta != nil && !res.Delta.Empty() {
		out += "\n" + res.Delta.String()
	}
	return Response{OK: true, Text: strings.TrimSpace(out)}
}

func (p *Protocol) tabURL(ctx context.Context) (string, error) {
	if p.wsFor(ctx).Tab() == nil {
		return "", fmt.Errorf("no open tab")
	}
	return p.wsFor(ctx).Tab().URL(ctx)
}

func (p *Protocol) tabs(ctx context.Context, req Request) Response {
	action := argStr(req, "action")
	if action == "" {
		action = "list"
	}
	switch action {
	case "list":
		tabs, err := p.browser.Tabs(ctx)
		if err != nil {
			return Response{Err: err.Error()}
		}
		curID := ""
		if cur, err := p.browser.CurrentTab(ctx); err == nil && cur != nil {
			curID = cur.ID()
		}
		var sb strings.Builder
		for _, t := range tabs {
			mark := " "
			if t.ID() == curID {
				mark = "*"
			}
			fmt.Fprintf(&sb, "%s %s\n", mark, t.ID())
		}
		return Response{OK: true, Text: strings.TrimRight(sb.String(), "\n")}
	case "open":
		t, err := p.browser.OpenTab(ctx)
		if err != nil {
			return Response{Err: err.Error()}
		}
		p.wsFor(ctx).SetTab(t)
		return Response{OK: true, Text: "opened " + t.ID()}
	case "switch":
		id := argStr(req, "id")
		if err := p.browser.SwitchTab(ctx, id); err != nil {
			return Response{Err: err.Error()}
		}
		if t, err := p.browser.CurrentTab(ctx); err == nil {
			p.wsFor(ctx).SetTab(t)
		}
		return Response{OK: true, Text: "switched to " + id}
	case "close":
		id := argStr(req, "id")
		if err := p.browser.CloseTab(ctx, id); err != nil {
			return Response{Err: err.Error()}
		}
		if t, err := p.browser.CurrentTab(ctx); err == nil {
			p.wsFor(ctx).SetTab(t)
		} else {
			p.wsFor(ctx).SetTab(nil)
		}
		return Response{OK: true, Text: "closed " + id}
	}
	return Response{Err: "tabs action must be list|open|switch|close"}
}

func argFloat(r Request, k string, def float64) float64 {
	v, ok := r.Args[k]
	if !ok {
		return def
	}
	switch n := v.(type) {
	case float64:
		return n
	case string:
		if f, err := strconv.ParseFloat(n, 64); err == nil {
			return f
		}
	}
	return def
}

func argStr(r Request, k string) string {
	if r.Args == nil {
		return ""
	}
	if v, ok := r.Args[k]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		return fmt.Sprint(v)
	}
	return ""
}

func argInt(r Request, k string, def int) int {
	if r.Args == nil {
		return def
	}
	if v, ok := r.Args[k]; ok {
		switch n := v.(type) {
		case float64:
			return int(n)
		case int:
			return n
		case string:
			if i, err := strconv.Atoi(n); err == nil {
				return i
			}
		}
	}
	return def
}

func argBool(r Request, k string, def bool) bool {
	if r.Args == nil {
		return def
	}
	if v, ok := r.Args[k]; ok {
		switch b := v.(type) {
		case bool:
			return b
		case string:
			return b == "true" || b == "1"
		}
	}
	return def
}
