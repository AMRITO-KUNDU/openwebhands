// Package socket serves the agentbrowser command protocol over a Unix socket.
// It is the daemon side of the CLI: a coding agent runs `agentbrowser click 3`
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
	"strconv"
	"strings"
	"time"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// Request is one CLI command.
type Request struct {
	Op   string         `json:"op"`
	Args map[string]any `json:"args,omitempty"`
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
	tab        contracts.Tab
	listener   net.Listener
}

// New creates a socket protocol bound to the given socket path.
func New(path string) *Protocol {
	if path == "" {
		path = DefaultPath()
	}
	return &Protocol{path: path}
}

// DefaultPath is the default socket location ($AGENTBROWSER_SOCK or /tmp).
func DefaultPath() string {
	if p := os.Getenv("AGENTBROWSER_SOCK"); p != "" {
		return p
	}
	return "/tmp/agentbrowser.sock"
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

func (p *Protocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.browser = deps.Browser
	p.mapper = deps.Mapper
	p.dispatcher = deps.Dispatcher
	p.session = deps.Session
	p.tab = deps.Tab
	p.observer = deps.Observer
	if p.observer == nil {
		if obs, ok := deps.Tab.(contracts.Observer); ok {
			p.observer = obs
		}
	}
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
func (p *Protocol) dispatch(ctx context.Context, req Request) Response {
	switch req.Op {
	case "ping":
		return Response{OK: true, Text: "pong"}
	case "url":
		u, err := p.tabURL(ctx)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: u}

	case "navigate", "open":
		url := argStr(req, "url")
		if url == "" {
			return Response{Err: "url is required"}
		}
		res, err := p.dispatcher.Navigate(ctx, p.tab, url)
		return p.action(res, err, "navigated")

	case "back":
		if err := p.tab.Back(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "went back"}
	case "forward":
		if err := p.tab.Forward(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "went forward"}
	case "reload":
		if err := p.tab.Reload(ctx); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "reloaded"}

	case "read":
		c, err := p.mapper.Read(ctx, p.tab, contracts.ReadOptions{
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

	case "snapshot":
		txt, err := p.mapper.Snapshot(ctx, p.tab)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: txt}

	case "map", "elements":
		st, err := p.mapper.Map(ctx, p.tab)
		if err != nil {
			return Response{Err: err.Error()}
		}
		var sb strings.Builder
		for _, e := range st.Elements {
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
		}
		return Response{OK: true, Text: strings.TrimRight(sb.String(), "\n")}

	case "click":
		res, err := p.dispatcher.Click(ctx, p.tab, argStr(req, "ref"))
		return p.action(res, err, "clicked")
	case "fill":
		res, err := p.dispatcher.Fill(ctx, p.tab, argStr(req, "ref"), argStr(req, "value"))
		return p.action(res, err, "filled")
	case "select":
		res, err := p.dispatcher.Select(ctx, p.tab, argStr(req, "ref"), argStr(req, "value"))
		return p.action(res, err, "selected")
	case "check":
		res, err := p.dispatcher.Check(ctx, p.tab, argStr(req, "ref"), argBool(req, "checked", true))
		return p.action(res, err, "checked")
	case "upload":
		res, err := p.dispatcher.Upload(ctx, p.tab, argStr(req, "ref"), argStr(req, "path"))
		return p.action(res, err, "uploaded")
	case "submit":
		res, err := p.dispatcher.Submit(ctx, p.tab, argStr(req, "ref"))
		return p.action(res, err, "submitted")

	case "eval":
		script := argStr(req, "script")
		if script == "" {
			return Response{Err: "script is required"}
		}
		out, err := p.dispatcher.Eval(ctx, p.tab, script)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: out}
	case "extract":
		fields := argStr(req, "fields")
		if fields == "" {
			return Response{Err: "fields is required"}
		}
		out, err := p.dispatcher.Extract(ctx, p.tab, fields)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: out}
	case "assert":
		cond := argStr(req, "condition")
		if cond == "" {
			return Response{Err: "condition is required"}
		}
		res, err := p.dispatcher.Assert(ctx, p.tab, cond)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: res.OK, Text: res.Message}
	case "totp":
		secret := argStr(req, "secret")
		if secret == "" {
			return Response{Err: "secret is required"}
		}
		code, err := p.dispatcher.TOTP(secret)
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: code}

	case "screenshot":
		png, err := p.tab.Screenshot(ctx, argBool(req, "full_page", false))
		if err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: base64.StdEncoding.EncodeToString(png)}
	case "console":
		if p.observer == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatConsole(p.observer.Console())}
	case "network":
		if p.observer == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatNetwork(p.observer.Network())}
	case "dialogs":
		if p.observer == nil {
			return Response{Err: "observer not available"}
		}
		return Response{OK: true, Text: contracts.FormatDialogs(p.observer.Dialogs())}
	case "clear_events":
		if p.observer != nil {
			p.observer.ClearEvents()
		}
		return Response{OK: true, Text: "cleared"}

	case "find":
		els, err := p.mapper.Find(ctx, p.tab, argStr(req, "query"), argStr(req, "by"))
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
			Width:       argInt(req, "width", 0),
			Height:      argInt(req, "height", 0),
			DeviceScale: argFloat(req, "device_scale", 0),
			Mobile:      argBool(req, "mobile", false),
			UserAgent:   argStr(req, "user_agent"),
			Timezone:    argStr(req, "timezone"),
			Locale:      argStr(req, "locale"),
			Latitude:    argFloat(req, "latitude", 0),
			Longitude:   argFloat(req, "longitude", 0),
			Offline:     argBool(req, "offline", false),
			ColorScheme: argStr(req, "color_scheme"),
		}
		if err := p.tab.Emulate(ctx, em); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: "emulated"}
	case "pdf":
		data, err := p.tab.PDF(ctx, contracts.PDFOptions{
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
		if err := p.tab.BlockURLs(ctx, pats); err != nil {
			return Response{Err: err.Error()}
		}
		return Response{OK: true, Text: fmt.Sprintf("blocked %d pattern(s)", len(pats))}

	case "wait":
		cond := argStr(req, "condition")
		if cond == "" {
			return Response{Err: "condition is required"}
		}
		timeout := time.Duration(argInt(req, "timeout_ms", 30000)) * time.Millisecond
		if err := p.tab.WaitFor(ctx, cond, timeout); err != nil {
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
	if p.tab == nil {
		return "", fmt.Errorf("no open tab")
	}
	return p.tab.URL(ctx)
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
		p.tab = t
		return Response{OK: true, Text: "opened " + t.ID()}
	case "switch":
		id := argStr(req, "id")
		if err := p.browser.SwitchTab(ctx, id); err != nil {
			return Response{Err: err.Error()}
		}
		if t, err := p.browser.CurrentTab(ctx); err == nil {
			p.tab = t
		}
		return Response{OK: true, Text: "switched to " + id}
	case "close":
		id := argStr(req, "id")
		if err := p.browser.CloseTab(ctx, id); err != nil {
			return Response{Err: err.Error()}
		}
		if t, err := p.browser.CurrentTab(ctx); err == nil {
			p.tab = t
		} else {
			p.tab = nil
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
