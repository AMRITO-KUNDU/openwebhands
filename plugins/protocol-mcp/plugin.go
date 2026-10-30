package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
	"openwebhands/kernel"
)

// MCPProtocol implements kernel.Plugin and provides an MCP server built on the
// official Model Context Protocol Go SDK (github.com/modelcontextprotocol/go-sdk).
type MCPProtocol struct {
	browser    contracts.Browser
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	tab        contracts.Tab
	bus        contracts.EventBus
	session    contracts.SessionStore
	observer   contracts.Observer
	captcha    contracts.Captcha
	recorder   contracts.Recorder

	// Per-client isolation: a workspace each, with a default fallback.
	workspaces contracts.WorkspacePool
	def        contracts.Workspace
}

func (p *MCPProtocol) Name() string { return "protocol-mcp" }

func (p *MCPProtocol) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-mcp",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"mcp"},
	}
}

// wsFor resolves the calling client's workspace, so two agents sharing the
// daemon keep their own page, refs and action state.
func (p *MCPProtocol) wsFor(ctx context.Context) contracts.Workspace {
	if w, ok := ctx.Value(workspaceContextKey{}).(contracts.Workspace); ok && w != nil {
		return w
	}
	if p.workspaces != nil {
		// The tenant first. A browser belongs to the customer, not to one
		// connection: keying by MCP session gave every reconnect a fresh blank
		// browser, which is not what "my agent's browser" means, and it is why the
		// live view showed nothing while an agent worked. The tenant reaches here
		// from the bearer token, so every session of one customer shares one
		// browser.
		if id := contracts.ClientID(ctx); id != "" {
			if w, err := p.workspaces.For(contracts.TenantWorkspaceKey(id)); err == nil {
				return w
			}
		}
		if id := sessionID(ctx); id != "" {
			if w, err := p.workspaces.For(id); err == nil {
				return w
			}
		}
	}
	return p.def
}

// obsFor returns the observer for the calling client's tab.
func (p *MCPProtocol) obsFor(ctx context.Context) contracts.Observer {
	if o, ok := p.wsFor(ctx).Tab().(contracts.Observer); ok {
		return o
	}
	return p.observer
}

// elementFor returns the handle a call should act on: an explicit handle, or the
// one element that a person's description refers to.
func (p *MCPProtocol) elementFor(ctx context.Context, req *mcp.CallToolRequest) (string, error) {
	if h := argStr(req, "handle"); h != "" {
		return h, nil
	}
	target := argStr(req, "target")
	if target == "" {
		return "", fmt.Errorf("give a target (the element's visible name) or a handle")
	}
	matches, err := p.wsFor(ctx).Mapper().Resolve(ctx, p.wsFor(ctx).Tab(), target)
	if err != nil {
		return "", err
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("nothing on the page matches %q — call browser_look to see what is there", target)
	case 1:
		return matches[0].Handle, nil
	default:
		var sb strings.Builder
		fmt.Fprintf(&sb, "%q matches %d elements, so I have not acted. Say which one, by handle:", target, len(matches))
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

func (p *MCPProtocol) Init(ctx context.Context, deps kernel.Dependencies) error {
	p.browser = deps.Browser
	p.mapper = deps.Mapper
	p.dispatcher = deps.Dispatcher
	p.tab = deps.Tab
	p.bus = deps.Bus
	p.session = deps.Session
	p.observer = deps.Observer
	p.captcha = deps.Captcha
	p.recorder = deps.Recorder
	if p.observer == nil {
		if obs, ok := deps.Tab.(contracts.Observer); ok {
			p.observer = obs
		}
	}
	p.workspaces = deps.Workspaces
	p.def = contracts.NewWorkspace(deps.Tab, deps.Mapper, deps.Dispatcher)
	return nil
}

// publish emits an event on the bus if one is wired, tagging it with the
// authenticated tenant so HTTP event streams can enforce isolation.
func (p *MCPProtocol) publish(ctx context.Context, topic string, payload map[string]any) {
	if p.bus == nil {
		return
	}
	if client := contracts.ClientID(ctx); client != "" {
		payload["client"] = client
	}
	p.bus.Publish(topic, contracts.Event{
		Topic:     topic,
		Timestamp: time.Now(),
		Source:    p.Name(),
		Payload:   payload,
	})
}

func (p *MCPProtocol) Start(ctx context.Context) error {
	return p.buildServer().Run(ctx, &mcp.StdioTransport{})
}

// BuildServer constructs the MCP server with the full tool surface, so other
// transports (HTTP) can serve exactly the same tools.
func BuildServer(deps kernel.Dependencies) (*mcp.Server, error) {
	p := &MCPProtocol{}
	if err := p.Init(context.Background(), deps); err != nil {
		return nil, err
	}
	return p.buildServer(), nil
}

// coreTools is what browsing needs: see the page, act on it, wait for it, read
// it. Everything else — PDF export, request blocking, device emulation, TOTP,
// the observability views — is a capability, not a step in a navigation, and it
// stays out of the way until it is asked for.
var coreTools = map[string]bool{
	"browser_look":       true,
	"browser_click":      true,
	"browser_hover":      true,
	"browser_fill":       true,
	"browser_keys":       true,
	"browser_navigate":   true,
	"browser_scroll":     true,
	"browser_back":       true,
	"browser_wait":       true,
	"browser_act":        true,
	"browser_read":       true,
	"browser_screenshot": true,
	// A real sign-in stops for a phone or a message. That is part of browsing a
	// site, not an advanced capability, so asking a person belongs in the core.
	"browser_ask": true,
}

func init() {
	coreTools["browser_pause"] = true
	coreTools["browser_resume"] = true
}

// allToolsEnabled reports whether the full surface was asked for.
func allToolsEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("OPENWEBHANDS_TOOLS")))
	return v == "all" || v == "full" || v == "1"
}
func (p *MCPProtocol) buildServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: contracts.ProductName, Version: "0.1.0"}, nil)
	s.AddReceivingMiddleware(p.contextMiddleware, p.metricsMiddleware)

	// Which tools a caller is offered.
	//
	// A person's browser does not put PDF export, request blocking and device
	// emulation in front of them either — it shows a page, a place to type and a
	// back button, and keeps the rest under the hood. An agent browsing is no
	// different: the core set is what browsing needs, and the rest is a
	// capability turned on deliberately with OPENWEBHANDS_TOOLS=all.
	//
	// Every tool here is the smallest set that can complete a real navigation
	// task: see the page, act on it, wait for it, and read it.
	registerTool := func(t *mcp.Tool, h mcp.ToolHandler) {
		wrapped := func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			// Pause/resume are the control plane and must remain callable while the
			// workspace is paused. Every other tenant tool call takes a short lease,
			// preventing new automation from racing a human takeover action.
			if t.Name != "browser_pause" && t.Name != "browser_resume" {
				owner := ""
				if tenant := contracts.ClientID(ctx); tenant != "" {
					owner = contracts.TenantWorkspaceKey(tenant)
				}
				release, err := contracts.BeginBrowserAction(owner)
				if err != nil {
					return nil, err
				}
				defer release()
			}
			return h(ctx, req)
		}
		s.AddTool(t, wrapped)
	}
	addTool := registerTool
	if !allToolsEnabled() {
		addTool = func(t *mcp.Tool, h mcp.ToolHandler) {
			if coreTools[t.Name] {
				registerTool(t, h)
			}
		}
	}

	p.addControlTools(addTool)
	p.addRunRecordTool(addTool)

	// browser_fill
	addTool(tool("browser_fill", "Type into a field. Prefer `target` — use the field's accessible name as shown on the page, in its original language and script. The framework finds it, so there is no ref to remember. `handle` is also accepted.", str("target", "The field's accessible name as shown on the page, in its original language and script"), str("handle", "Element handle from browser_look or browser_map"), req("value", "Text to fill into the element")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		value := argStr(req, "value")
		result, err := p.wsFor(ctx).Dispatcher().Fill(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "fill", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_click
	addTool(tool("browser_click", "Click something on the page by its accessible name as shown there, in its original language and script, or by handle.", str("target", "The element's accessible name as shown on the page, in its original language and script"), str("handle", "Element handle from browser_look or browser_map")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "click", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_navigate
	// browser_record
	addTool(tool("browser_record", "Record the session to a file, for the run nobody was watching. Frames are written as JPEGs with a manifest; an MP4 is also produced when ffmpeg is on PATH. `action` is start or stop.", str("action", "start | stop"), str("dir", "Directory to write to (start)"), num("interval_ms", "Milliseconds between frames (start, default 400)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_record is unavailable to tenant-scoped HTTP clients because the recorder is process-global")
		}
		rec := p.recorder
		if rec == nil {
			return textResult("recording is not available in this build"), nil
		}
		switch argStr(req, "action") {
		case "start":
			ms := argInt(req, "interval_ms")
			if ms <= 0 {
				ms = 400
			}
			if err := rec.Start(p.wsFor(ctx).Tab(), argStr(req, "dir"), time.Duration(ms)*time.Millisecond); err != nil {
				return nil, err
			}
			return textResult("recording"), nil
		case "stop":
			sum, err := rec.Stop()
			if err != nil {
				return nil, err
			}
			return textResult(fmt.Sprintf("recorded %d frames over %.1fs to %s%s", sum.Frames, sum.Seconds, sum.Dir, videoNote(sum))), nil
		default:
			return nil, fmt.Errorf("action must be start or stop")
		}
	})

	// browser_webmcp
	addTool(tool("browser_webmcp", "The page's own tools, offered to agents through navigator.modelContext. With no `name`, lists them. With a `name`, calls it — cheaper and steadier than driving the UI that wraps it.", str("name", "Tool to call; omit to list"), str("arguments", "JSON object of arguments for the call")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tab := p.wsFor(ctx).Tab()
		name := argStr(req, "name")
		if name == "" {
			tools, err := tab.WebMCPTools(ctx)
			if err != nil {
				return nil, err
			}
			if len(tools) == 0 {
				return textResult("this page exposes no tools to agents"), nil
			}
			var sb strings.Builder
			for _, tl := range tools {
				fmt.Fprintf(&sb, "%s", tl.Name)
				if tl.Description != "" {
					fmt.Fprintf(&sb, " — %s", tl.Description)
				}
				if tl.Schema != "" {
					fmt.Fprintf(&sb, "\n    args: %s", tl.Schema)
				}
				sb.WriteString("\n")
			}
			return textResult(sb.String()), nil
		}
		var args map[string]any
		if raw := argStr(req, "arguments"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &args); err != nil {
				return nil, fmt.Errorf("arguments must be a JSON object: %w", err)
			}
		}
		out, err := tab.WebMCPCall(ctx, name, args)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_scroll
	addTool(tool("browser_scroll", "Move the page by a number of pixels. A look only describes what is on screen, so use this to reach anything below the fold. `dy` is pixels down (negative scrolls up), `dx` is pixels right.", num("dy", "Pixels down (negative scrolls up). A screenful is about 800."), num("dx", "Pixels right (default 0)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		result, err := ws.Dispatcher().Scroll(ctx, ws.Tab(), argFloat(req, "dx"), argFloat(req, "dy"))
		if err != nil {
			return nil, err
		}
		return textResult(resultText(result)), nil
	})

	// browser_keys
	addTool(tool("browser_keys", "Press a key or a chord — Enter to submit, Escape to dismiss a dialog, Tab to move on, Control+A to select all. Use it whenever a control only responds to the keyboard.", req("keys", "Key or chord, e.g. \"Enter\", \"Escape\", \"Tab\", \"Control+A\"")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		result, err := p.wsFor(ctx).Dispatcher().Keys(ctx, p.wsFor(ctx).Tab(), argStr(req, "keys"))
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "keys", "keys": argStr(req, "keys"), "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_hover
	addTool(tool("browser_hover", "Move the pointer over an element without pressing.", str("target", "The element's visible name, e.g. \"Products\""), str("handle", "Element handle from browser_look or browser_map")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Hover(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "hover", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	// browser_drag
	addTool(tool("browser_drag", "Drag an element by a number of pixels — for sliders, drag handles, sortable rows and drag-and-drop targets.", str("target", "The element's visible name, e.g. \"Volume\""), str("handle", "Element handle from browser_look or browser_map"), numReq("dx", "Pixels to move horizontally (negative moves left)"), numReq("dy", "Pixels to move vertically (negative moves up)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Drag(ctx, p.wsFor(ctx).Tab(), handle, argFloat(req, "dx"), argFloat(req, "dy"))
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "drag", "handle": handle, "ok": result.OK})
		return textResult(resultText(result)), nil
	})

	addTool(tool("browser_navigate", "Navigate to a URL. Tenant-scoped HTTP clients may use HTTP(S) and about:blank only.", req("url", "URL to navigate to")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := argStr(req, "url")
		if url == "" {
			return nil, fmt.Errorf("url is required")
		}
		if contracts.ClientID(ctx) != "" {
			if err := validateTenantNavigationURL(url); err != nil {
				return nil, err
			}
		}
		result, err := p.wsFor(ctx).Dispatcher().Navigate(ctx, p.wsFor(ctx).Tab(), url)
		if err != nil {
			return nil, err
		}
		pageURL, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": pageURL})
		out := "URL: " + pageURL
		if d := deltaText(result); d != "" {
			out += "\n" + d
		}
		return textResult(out), nil
	})

	// browser_read - readable page text, capped by a token budget
	addTool(tool("browser_read", "Read the current page's text (for understanding where to go next, not just interactive elements).", intArg("max_chars", "Maximum characters to return (default 8000)"), intArg("offset", "Start reading from this character offset"), str("selector", "CSS selector to restrict reading (default body)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content, err := p.wsFor(ctx).Mapper().Read(ctx, p.wsFor(ctx).Tab(), contracts.ReadOptions{
			MaxChars: argInt(req, "max_chars"),
			Offset:   argInt(req, "offset"),
			Selector: argStr(req, "selector"),
		})
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		fmt.Fprintf(&sb, "URL: %s\nTitle: %s\n", content.URL, content.Title)
		sb.WriteString(content.Text)
		if content.Truncated {
			fmt.Fprintf(&sb, "\n\n[truncated at %d of %d chars; continue with offset=%d]",
				len(content.Text), content.TotalChars, len(content.Text))
		}
		return textResult(sb.String()), nil
	})

	// browser_wait - wait for a page condition (resilience, not guessing)
	addTool(tool("browser_wait", "Wait until a JavaScript expression is truthy (e.g.", req("condition", "JavaScript expression that becomes truthy when the page is ready"), intArg("timeout_ms", "Timeout in milliseconds (default 30000)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := argStr(req, "condition")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		timeout := time.Duration(argIntDef(req, "timeout_ms", 30000)) * time.Millisecond
		if err := p.wsFor(ctx).Tab().WaitFor(ctx, condition, timeout); err != nil {
			return nil, err
		}
		return textResult("condition met"), nil
	})

	// browser_back
	addTool(tool("browser_back", "Go back to the previous page in history."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Back(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "back"})
		return textResult("URL: " + u), nil
	})

	// browser_forward
	addTool(tool("browser_forward", "Go forward to the next page in history."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Forward(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "forward"})
		return textResult("URL: " + u), nil
	})

	// browser_reload
	addTool(tool("browser_reload", "Reload the current page."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Reload(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish(ctx, "navigate.after", map[string]any{"url": u, "action": "reload"})
		return textResult("URL: " + u), nil
	})

	// browser_snapshot - accessibility tree as compact text
	addTool(tool("browser_download", "Click something that produces a file, and return the file.", str("target", "The element's visible name, e.g. \"Download receipt\""), str("handle", "Element handle from browser_look or browser_map"), str("dir", "Where to save it (default: a temp directory)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_download is unavailable to tenant-scoped HTTP clients because CDP download capture is process-global")
		}
		dir := argStr(req, "dir")
		if contracts.ClientID(ctx) != "" {
			if dir == "" {
				dir = "downloads"
			}
			var err error
			dir, err = scopedTenantPath(ctx, dir, scopedWriteDir)
			if err != nil {
				return nil, err
			}
		}
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		dl, err := p.browser.WaitDownload(ctx, dir, func() error {
			_, cerr := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
			return cerr
		})
		if err != nil {
			return nil, err
		}
		return textResult(fmt.Sprintf("downloaded %s (%d bytes) to %s", dl.Name, dl.Bytes, dl.Path)), nil
	})

	addTool(tool("browser_look", "See what is on the page and act by name — no ref needed.", str("mode", "compact (default): one line per actionable element. full: the whole page in reading order."), str("query", "Only elements whose role, name or destination match these words")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		view, err := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return nil, err
		}
		// The lean list is the default. A caller that wants the whole page in
		// reading order asks for it; the common case is "what can I act on", and
		// paying for the full outline every step is the wrong default.
		if !strings.EqualFold(strings.TrimSpace(argStr(req, "mode")), "full") {
			// A query is how a caller asks a smaller question. Grounding is where
			// agents lose accuracy, and a list of the twelve elements that could
			// matter beats four hundred the model has to search.
			if q := argStr(req, "query"); q != "" {
				return textResult(view.CompactMatching(q)), nil
			}
			return textResult(view.Compact()), nil
		}
		return textResult(view.Outline), nil
	})

	addTool(tool("browser_captcha", "Detect and, where a solver account is configured, answer the human-verification challenge on the page (reCAPTCHA, hCaptcha, Cloudflare Turnstile).", str("action", "solve (default) answers the challenge; detect only reports which challenge is present.")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.captcha == nil {
			return textResult("no captcha solver is configured; set OPENWEBHANDS_CAPTCHA_KEY, or use browser_ask"), nil
		}
		tab := p.wsFor(ctx).Tab()
		if strings.ToLower(strings.TrimSpace(argStrDef(req, "action", "solve"))) == "detect" {
			kind, err := p.captcha.Kind(ctx, tab)
			if err != nil {
				return nil, err
			}
			if kind == "" {
				return textResult("no challenge on this page"), nil
			}
			return textResult("challenge: " + kind), nil
		}
		msg, err := p.captcha.Solve(ctx, tab)
		if err != nil {
			return nil, err
		}
		return textResult(msg), nil
	})

	// browser_storage_save - persist cookies + localStorage
	addTool(tool("browser_storage_save", "Save the current session (cookies + localStorage) to a file, so it can be restored later instead of logging in again.", req("path", "File path to write the session to")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_storage_save is unavailable to tenant-scoped HTTP clients because the session store is process-global")
		}
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := argStr(req, "path")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		path, err := scopedTenantPath(ctx, path, scopedWriteFile)
		if err != nil {
			return nil, err
		}
		st, err := p.session.Save(ctx, path)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "session.saved", map[string]any{"path": path, "cookies": len(st.Cookies)})
		return textResult(fmt.Sprintf("saved %d cookies to %s", len(st.Cookies), path)), nil
	})

	// browser_storage_load - restore a saved session
	addTool(tool("browser_storage_load", "Restore a previously saved session (cookies + localStorage) from a file.", req("path", "File path to read the session from")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_storage_load is unavailable to tenant-scoped HTTP clients because the session store is process-global")
		}
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := argStr(req, "path")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		path, err := scopedTenantPath(ctx, path, scopedReadFile)
		if err != nil {
			return nil, err
		}
		if err := p.session.Load(ctx, path); err != nil {
			return nil, err
		}
		return textResult("session restored from " + path), nil
	})

	// browser_select
	addTool(tool("browser_select", "Select an option in a dropdown by visible text or value. Returns only what changed.", req("handle", "Element handle from browser_map/browser_snapshot"), req("value", "Option text or value to select")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		value := argStr(req, "value")
		if handle == "" || value == "" {
			return nil, fmt.Errorf("handle and value are required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Select(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "select", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_check
	addTool(tool("browser_check", "Set a checkbox or radio to a state (default: check it).", req("handle", "Element handle from browser_map/browser_snapshot"), boolArg("checked", "Desired state (default true)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		checked := argBoolDef(req, "checked", true)
		res, err := p.wsFor(ctx).Dispatcher().Check(ctx, p.wsFor(ctx).Tab(), handle, checked)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "check", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_upload
	addTool(tool("browser_upload", "Set files on a file input.", req("handle", "Element handle of the file input"), req("path", "File path to upload")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		path := argStr(req, "path")
		if handle == "" || path == "" {
			return nil, fmt.Errorf("handle and path are required")
		}
		path, err := scopedTenantPath(ctx, path, scopedReadFile)
		if err != nil {
			return nil, err
		}
		res, err := p.wsFor(ctx).Dispatcher().Upload(ctx, p.wsFor(ctx).Tab(), handle, path)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "upload", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_submit
	addTool(tool("browser_submit", "Submit the form containing the given element. Returns only what changed.", req("handle", "Element handle inside the form")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := argStr(req, "handle")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Submit(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish(ctx, "action.after", map[string]any{"action": "submit", "handle": handle, "ok": res.OK})
		return textResult(resultText(res)), nil
	})

	// browser_tabs
	addTool(tool("browser_tabs", "Manage tabs: list, open, switch or close. Multi-page work happens across tabs.", req("action", "list | open | switch | close"), str("id", "Tab id, for switch and close")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if contracts.ClientID(ctx) != "" {
			return nil, fmt.Errorf("browser_tabs is unavailable to HTTP tenants because this tab manager is process-global")
		}
		action := argStrDef(req, "action", "list")
		switch action {
		case "list":
			tabs, err := p.browser.Tabs(ctx)
			if err != nil {
				return nil, err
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
			return textResult(strings.TrimRight(sb.String(), "\n")), nil
		case "open":
			t, err := p.browser.OpenTab(ctx)
			if err != nil {
				return nil, err
			}
			p.wsFor(ctx).SetTab(t)
			return textResult("opened " + t.ID()), nil
		case "switch":
			id := argStr(req, "id")
			if id == "" {
				return nil, fmt.Errorf("id is required")
			}
			if err := p.browser.SwitchTab(ctx, id); err != nil {
				return nil, err
			}
			if t, err := p.browser.CurrentTab(ctx); err == nil {
				p.wsFor(ctx).SetTab(t)
			}
			return textResult("switched to " + id), nil
		case "close":
			id := argStr(req, "id")
			if id == "" {
				return nil, fmt.Errorf("id is required")
			}
			if err := p.browser.CloseTab(ctx, id); err != nil {
				return nil, err
			}
			if t, err := p.browser.CurrentTab(ctx); err == nil {
				p.wsFor(ctx).SetTab(t)
			} else {
				p.wsFor(ctx).SetTab(nil)
			}
			return textResult("closed " + id), nil
		default:
			return nil, fmt.Errorf("unknown action %q (want list|open|switch|close)", action)
		}
	})

	// browser_eval
	addTool(tool("browser_eval", "Run a JavaScript expression in the page and return its value.", req("script", "JavaScript expression to evaluate")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		script := argStr(req, "script")
		if script == "" {
			return nil, fmt.Errorf("script is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Eval(ctx, p.wsFor(ctx).Tab(), script)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_extract
	addTool(tool("browser_extract", "Extract named fields from the page by CSS selector.", req("fields", "JSON object of {field: cssSelector}")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fields := argStr(req, "fields")
		if fields == "" {
			return nil, fmt.Errorf("fields is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Extract(ctx, p.wsFor(ctx).Tab(), fields)
		if err != nil {
			return nil, err
		}
		return textResult(out), nil
	})

	// browser_assert
	addTool(tool("browser_assert", "Evaluate a JavaScript condition and return PASS or FAIL. Use it to verify an action worked.", req("condition", "JavaScript expression expected to be truthy, e.g. document.querySelector('#done')")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := argStr(req, "condition")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Assert(ctx, p.wsFor(ctx).Tab(), condition)
		if err != nil {
			return nil, err
		}
		return textResult(res.Message), nil
	})

	// browser_totp
	addTool(tool("browser_totp", "Generate the current 2FA code (RFC 6238 TOTP) from a base32 secret, to fill a two-factor prompt. Fill it with browser_fill.", req("secret", "Base32 TOTP secret")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		secret := argStr(req, "secret")
		if secret == "" {
			return nil, fmt.Errorf("secret is required")
		}
		code, err := p.wsFor(ctx).Dispatcher().TOTP(secret)
		if err != nil {
			return nil, err
		}
		return textResult(code), nil
	})

	// browser_screenshot
	addTool(tool("browser_screenshot", "Capture the page as an image (PNG). mark=true outlines every actionable element and labels it with its handle, so a vision model and the text name the same elements.", boolArg("full_page", "Capture the whole page (default false)"), boolArg("mark", "Outline and label actionable elements (default false)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		if !argBool(req, "mark") {
			png, err := ws.Tab().Screenshot(ctx, argBool(req, "full_page"))
			if err != nil {
				return nil, err
			}
			return imageResult("screenshot", base64.StdEncoding.EncodeToString(png), "image/png"), nil
		}
		// Describe the page first, so the picture carries exactly the handles the
		// text outline carries. A vision model and the text must name the same
		// elements, or grounding an action is guesswork.
		view, err := ws.Mapper().Look(ctx, ws.Tab())
		if err != nil {
			return nil, err
		}
		var marks []contracts.Grounding
		var legend strings.Builder
		for _, t := range view.Targets {
			loc, ok := ws.Mapper().Locator(t.Handle)
			if !ok {
				continue
			}
			marks = append(marks, contracts.Grounding{Identifier: loc, Label: t.Handle})
			fmt.Fprintf(&legend, "  [%s] %s %q\n", t.Handle, t.Role, t.Name)
		}
		if len(marks) == 0 {
			return nil, fmt.Errorf("nothing actionable to draw on this page")
		}
		img, err := ws.Tab().See(ctx, marks, argBool(req, "full_page"))
		if err != nil {
			return nil, err
		}
		return imageResult(
			fmt.Sprintf("annotated screenshot — each box is labelled with the handle to act on:\n%s", legend.String()),
			base64.StdEncoding.EncodeToString(img), "image/png"), nil
	})

	// browser_ask
	addTool(tool("browser_ask", "Ask the person for the one thing the page is waiting on — a code to scan, a one-time code, a captcha, an approval — and use their answer. Call it with no arguments to see what is needed: it returns a live picture of the part of the page that needs attention and says what to do. Then either open the live view (the /live page has a box to fill) or call it again with `answer`.", str("answer", "What the person gave you. Omit it to ask.")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		tab := ws.Tab()

		// The answer can arrive two ways and both are the same thing: the caller
		// passes it, or the person typed it into the live view's box. Neither is a
		// special case, which is the point.
		owner := contracts.ClientID(ctx)
		pending, havePending := contracts.PendingAskFor(owner)
		answer := argStr(req, "answer")
		if answer == "" && havePending {
			if v, ok := contracts.TakeAnswerFor(owner, pending.ID); ok {
				answer = v
			}
		}

		if answer != "" {
			if !havePending || pending.Field == "" {
				return textResult("I have an answer but nothing pending that takes one. Look at the page with browser_look."), nil
			}
			matches, rerr := ws.Mapper().Resolve(ctx, tab, pending.Field)
			if rerr != nil || len(matches) == 0 {
				return textResult(fmt.Sprintf("the answer is ready, but no field matching %q was found. Look at the page with browser_look.", pending.Field)), nil
			}
			res, ferr := ws.Dispatcher().Fill(ctx, tab, matches[0].Handle, answer)
			if ferr != nil {
				return nil, ferr
			}
			if !res.OK {
				return textResult("could not fill the answer: " + res.Message), nil
			}
			if _, kerr := ws.Dispatcher().Keys(ctx, tab, "Enter"); kerr != nil {
				return nil, kerr
			}
			contracts.ClearAskFor(owner)
			return textResult(fmt.Sprintf(
				"Put the person's answer into %q and pressed Enter.\n"+
					"Check the page with browser_look — if it says the code was wrong or expired, "+
					"call browser_ask again.", pending.Field)), nil
		}

		// Nothing to use yet: find what is needed, take a live picture of it, and
		// leave the question standing so the live view can show it.
		blk, _ := tab.FindBlock(ctx)
		if blk.Kind == "" {
			if havePending {
				contracts.ClearAskFor(owner)
				return textResult("the page is not waiting on anything now — it was " + pending.Detail + ". Carry on with browser_look."), nil
			}
			return textResult("nothing on this page needs a person. Carry on with browser_look."), nil
		}
		ask := contracts.Ask{
			ID:     fmt.Sprintf("ask-%d", time.Now().UnixNano()),
			Owner:  owner,
			Kind:   blk.Kind,
			Detail: blk.Detail,
			Field:  blk.Where,
		}
		if len(blk.Box) == 4 {
			if png, cerr := tab.CropPNG(ctx, blk.Box[0], blk.Box[1], blk.Box[2], blk.Box[3]); cerr == nil {
				ask.Image = png
			}
		}
		contracts.PostAsk(ask)

		what := "something only a person can give"
		switch blk.Kind {
		case "qr":
			what = "a code to scan — show it to the person and they scan it with their phone"
		case "code":
			what = "a one-time code the person received elsewhere"
			if ask.Field != "" {
				what += " (it goes into " + ask.Field + ")"
			}
		}
		caption := fmt.Sprintf(
			"The page is waiting on %s.\n"+
				"Below is a live picture of exactly that part of the page.\n"+
				"Open the live view and fill the box, or call browser_ask again with the answer.\n"+
				"The framework does not read anyone's messages and does not hold their credentials.",
			what)
		if len(ask.Image) == 0 {
			return textResult(caption), nil
		}
		return imageResult(caption, base64.StdEncoding.EncodeToString(ask.Image), "image/png"), nil
	})

	// browser_act
	actTool := &mcp.Tool{
		Name:        "browser_act",
		Description: "Run caller-supplied actions in order. Each target may be a visible/accessibility name in the page's language or a handle. Names are resolved against the current page before each step; ambiguity stops the batch without guessing. Each step returns its page delta. This tool does not plan the task.",
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"steps": map[string]any{
					"type":     "array",
					"minItems": 1,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"action": map[string]any{"type": "string", "enum": []string{"click", "fill", "select", "check", "uncheck", "navigate", "submit", "upload", "eval", "wait"}},
							"target": map[string]any{"type": "string", "description": "Visible/accessibility name in the page's language, or a handle from browser_look/browser_map"},
							"value":  map[string]any{"type": "string", "description": "Text, option, URL, file path, or condition, depending on action"},
						},
						"required": []string{"action"},
					},
				},
			},
			"required": []string{"steps"},
		},
		OutputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"status":          map[string]any{"type": "string", "enum": []string{"completed", "stopped"}},
				"steps_total":     map[string]any{"type": "integer"},
				"steps_completed": map[string]any{"type": "integer"},
				"failed_step":     map[string]any{"type": "integer", "description": "One-based step number; present only when status is stopped"},
				"results": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"index":  map[string]any{"type": "integer", "description": "Zero-based step index"},
							"action": map[string]any{"type": "string"},
							"ok":     map[string]any{"type": "boolean"},
							"detail": map[string]any{"type": "string"},
							"delta": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"from_url": map[string]any{"type": "string"},
									"to_url":   map[string]any{"type": "string"},
									"added":    map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
									"removed":  map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
									"changed":  map[string]any{"type": "array", "items": map[string]any{"type": "object"}},
								},
							},
						},
						"required": []string{"index", "action", "ok"},
					},
				},
			},
			"required": []string{"status", "steps_total", "steps_completed", "results"},
		},
	}
	addTool(actTool, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		steps, err := stepsOf(req)
		if err != nil {
			return nil, err
		}
		ws := p.wsFor(ctx)
		results, err := ws.Dispatcher().Act(ctx, ws.Tab(), steps)
		if err != nil {
			return nil, err
		}
		failed := -1
		completed := 0
		for _, r := range results {
			if r.OK {
				completed++
			} else if failed < 0 {
				failed = r.Index
			}
		}
		status := "completed"
		head := fmt.Sprintf("completed %d of %d steps", completed, len(steps))
		if failed >= 0 {
			status = "stopped"
			head = fmt.Sprintf("stopped before step %d of %d (%d completed)", failed+1, len(steps), completed)
		}
		b, err := json.MarshalIndent(results, "", " ")
		if err != nil {
			return nil, err
		}
		structured := map[string]any{
			"status": status, "steps_total": len(steps), "steps_completed": completed, "results": results,
		}
		if failed >= 0 {
			structured["failed_step"] = failed + 1
		}
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: head + "\n" + string(b)}},
			StructuredContent: structured,
		}, nil
	})

	// browser_objects
	addTool(tool("browser_objects", "The page as objects: every element with its role, name, value, state, action and depth, in reading order — not only the ones that can be acted on.", boolArg("targets_only", "Return only the elements that can be acted on (default false)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		view, err := ws.Mapper().Look(ctx, ws.Tab())
		if err != nil {
			return nil, err
		}
		els := view.Nodes
		if argBool(req, "targets_only") {
			els = view.Targets
		}
		if els == nil {
			els = []contracts.Element{}
		}
		out := struct {
			URL   string              `json:"url"`
			Title string              `json:"title"`
			Count int                 `json:"count"`
			Nodes []contracts.Element `json:"nodes"`
		}{URL: view.URL, Title: view.Title, Count: len(els), Nodes: els}
		b, err := json.MarshalIndent(out, "", " ")
		if err != nil {
			return nil, err
		}
		return textResult(string(b)), nil
	})

	// browser_console
	addTool(tool("browser_console", "Return the console messages captured from the page since the last clear — the framework records them so you do not have to."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatConsole(p.obsFor(ctx).Console())), nil
	})

	// browser_network
	addTool(tool("browser_network", "Return the network requests observed by the page since the last clear."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatNetwork(p.obsFor(ctx).Network())), nil
	})

	// browser_dialogs
	addTool(tool("browser_dialogs", "Return the JavaScript dialogs seen on the page. Dialogs are auto-dismissed so they cannot stall a run."), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return textResult(contracts.FormatDialogs(p.obsFor(ctx).Dialogs())), nil
	})

	// browser_find
	addTool(tool("browser_find", "Find elements by description and get their refs.", req("query", "Text to match, a regular expression, or a role name"), str("by", "text | regex | role (default text)")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		els, err := p.wsFor(ctx).Mapper().Find(ctx, p.wsFor(ctx).Tab(), argStr(req, "query"), argStrDef(req, "by", "text"))
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		for _, e := range els {
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
		}
		if sb.Len() == 0 {
			return textResult("no matches"), nil
		}
		return textResult(strings.TrimRight(sb.String(), "\n")), nil
	})

	// browser_emulate
	addTool(tool("browser_emulate", "Override device metrics, locale, geolocation, colour scheme or network state.", num("width", "Viewport width"), num("height", "Viewport height"), num("device_scale", "Device scale factor (default 1)"), boolArg("mobile", "Emulate a mobile device"), str("user_agent", "User agent override"), str("timezone", "IANA timezone, e.g. Asia/Kolkata"), str("locale", "Locale, e.g. en-IN"), num("latitude", "Geolocation latitude"), num("longitude", "Geolocation longitude"), boolArg("offline", "Go offline"), str("color_scheme", "light | dark"), str("reduced_motion", "reduce | no-preference"), str("forced_colors", "active | none"), str("contrast", "more | less | no-preference"), num("cpu_throttle", "CPU slowdown multiplier, e.g. 4"), num("latency_ms", "Network latency in milliseconds"), num("download_kbps", "Download speed in kilobits per second"), num("upload_kbps", "Upload speed in kilobits per second")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		em := contracts.Emulation{
			Width:            argInt(req, "width"),
			Height:           argInt(req, "height"),
			DeviceScale:      argFloat(req, "device_scale"),
			Mobile:           argBool(req, "mobile"),
			UserAgent:        argStr(req, "user_agent"),
			Timezone:         argStr(req, "timezone"),
			Locale:           argStr(req, "locale"),
			Latitude:         argFloat(req, "latitude"),
			Longitude:        argFloat(req, "longitude"),
			Offline:          argBool(req, "offline"),
			ColorScheme:      argStr(req, "color_scheme"),
			CPUThrottle:      argFloat(req, "cpu_throttle"),
			NetworkLatencyMS: argInt(req, "latency_ms"),
			DownloadKbps:     argInt(req, "download_kbps"),
			UploadKbps:       argInt(req, "upload_kbps"),
		}
		em.MediaFeatures = contracts.MediaFeatures(
			argStr(req, "reduced_motion"), argStr(req, "forced_colors"), argStr(req, "contrast"))
		if err := p.wsFor(ctx).Tab().Emulate(ctx, em); err != nil {
			return nil, err
		}
		return textResult("emulated"), nil
	})

	// browser_pdf
	addTool(tool("browser_pdf", "Render the page to PDF, returned as base64.", boolArg("landscape", "Landscape orientation"), boolArg("print_background", "Print background graphics")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pdf, err := p.wsFor(ctx).Tab().PDF(ctx, contracts.PDFOptions{
			Landscape:       argBool(req, "landscape"),
			PrintBackground: argBool(req, "print_background"),
		})
		if err != nil {
			return nil, err
		}
		return textResult(base64.StdEncoding.EncodeToString(pdf)), nil
	})

	// browser_block
	addTool(tool("browser_block", "Block requests whose URL matches the given patterns (comma-separated).", req("patterns", "Comma-separated URL patterns, e.g. *.png,*/ads/*")), func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var pats []string
		for _, s := range strings.Split(argStr(req, "patterns"), ",") {
			if s = strings.TrimSpace(s); s != "" {
				pats = append(pats, s)
			}
		}
		if err := p.wsFor(ctx).Tab().BlockURLs(ctx, pats); err != nil {
			return nil, err
		}
		return textResult(fmt.Sprintf("blocked %d pattern(s)", len(pats))), nil
	})

	return s
}

func (p *MCPProtocol) Stop(ctx context.Context) error { return nil }

// metricsMiddleware times every tool call and publishes a tool.call event for
// the observability plugin, with the size of the returned text as a rough token
// count. The official SDK's middleware wraps every JSON-RPC method, so it filters
// to tools/call itself.
func (p *MCPProtocol) metricsMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		start := time.Now()
		res, err := next(ctx, method, req)
		if method != "tools/call" {
			return res, err
		}
		name := ""
		if req != nil {
			if pr, ok := req.GetParams().(*mcp.CallToolParamsRaw); ok && pr != nil {
				name = pr.Name
			}
		}
		status := "ok"
		if err != nil {
			status = "error"
		}
		tokens := 0
		if cr, ok := res.(*mcp.CallToolResult); ok && cr != nil {
			for _, c := range cr.Content {
				if tc, ok := c.(*mcp.TextContent); ok {
					tokens += len(tc.Text)
				}
			}
		}
		// The client identity rides along, so an audit log can attribute a call
		// to a tenant without the transport knowing about auditing.
		p.publish(ctx, "tool.call", map[string]any{
			"tool":        name,
			"client":      contracts.ClientID(ctx),
			"duration_ms": time.Since(start).Milliseconds(),
			"status":      status,
			"tokens":      tokens / 4,
		})
		return res, err
	}
}

// resultText formats an action result plus its page delta (a delta-only
// response: the caller sees what changed, not the whole page again).
// resultText renders what an action did.
//
// It never returns an empty string. An action that reports nothing is
// indistinguishable from one that failed silently, and a caller cannot tell
// whether to retry, try something else, or carry on — which is exactly the
// position a mis-addressed call used to leave an agent in. The outcome is always
// stated, even when the action had nothing else to say.
func resultText(res contracts.ActionResult) string {
	s := res.Message
	if d := deltaText(res); d != "" {
		if s != "" {
			s += "\n"
		}
		s += d
	}
	if s != "" {
		return s
	}
	if res.OK {
		return "done — the page did not change"
	}
	return "the action did not happen and gave no reason; call browser_look to see the page"
}

func deltaText(res contracts.ActionResult) string {
	if res.Delta == nil || res.Delta.Empty() {
		return ""
	}
	return formatDelta(*res.Delta)
}

// formatDelta renders a PageDelta compactly.
func formatDelta(d contracts.PageDelta) string { return d.String() }

// formatState formats a PageState as a numbered list.
func formatState(state contracts.PageState) string {
	var sb strings.Builder
	for _, e := range state.Elements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return sb.String()
}
