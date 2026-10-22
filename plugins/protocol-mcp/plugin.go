package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"openwebhands/contracts"
	"openwebhands/kernel"
)

// MCPProtocol implements kernel.Plugin and provides an MCP server built on
// mark3labs/mcp-go.
type MCPProtocol struct {
	browser    contracts.Browser
	mapper     contracts.PageMapper
	dispatcher contracts.ActionDispatcher
	tab        contracts.Tab
	bus        contracts.EventBus
	session    contracts.SessionStore
	observer   contracts.Observer
	captcha    contracts.Captcha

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
	if p.workspaces != nil {
		// The tenant first. A browser belongs to the customer, not to one
		// connection: keying by MCP session gave every reconnect a fresh blank
		// browser, which is not what "my agent's browser" means, and it is why the
		// live view showed nothing while an agent worked. The tenant reaches here
		// from the bearer token, so every session of one customer shares one
		// browser.
		if id := contracts.ClientID(ctx); id != "" {
			if w, err := p.workspaces.For(id); err == nil {
				return w
			}
		}
		if s := server.ClientSessionFromContext(ctx); s != nil {
			if id := s.SessionID(); id != "" {
				if w, err := p.workspaces.For(id); err == nil {
					return w
				}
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
func (p *MCPProtocol) elementFor(ctx context.Context, req mcp.CallToolRequest) (string, error) {
	if h := req.GetString("handle", ""); h != "" {
		return h, nil
	}
	target := req.GetString("target", "")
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
	if p.observer == nil {
		if obs, ok := deps.Tab.(contracts.Observer); ok {
			p.observer = obs
		}
	}
	p.workspaces = deps.Workspaces
	p.def = contracts.NewWorkspace(deps.Tab, deps.Mapper, deps.Dispatcher)
	return nil
}

// publish emits an event on the bus if one is wired.
func (p *MCPProtocol) publish(topic string, payload map[string]any) {
	if p.bus == nil {
		return
	}
	p.bus.Publish(topic, contracts.Event{
		Topic:     topic,
		Timestamp: time.Now(),
		Source:    p.Name(),
		Payload:   payload,
	})
}

func (p *MCPProtocol) Start(ctx context.Context) error {
	return server.ServeStdio(p.buildServer())
}

// BuildServer constructs the MCP server with the full tool surface, so other
// transports (HTTP) can serve exactly the same tools.
func BuildServer(deps kernel.Dependencies) (*server.MCPServer, error) {
	p := &MCPProtocol{}
	if err := p.Init(context.Background(), deps); err != nil {
		return nil, err
	}
	return p.buildServer(), nil
}

func (p *MCPProtocol) buildServer() *server.MCPServer {
	s := server.NewMCPServer(contracts.ProductName, "0.1.0", server.WithToolHandlerMiddleware(p.metricsMiddleware))

	// browser_map
	s.AddTool(mcp.NewTool("browser_map",
		mcp.WithDescription("Return the current page's interactive elements as a numbered list. Call this first to see what you can interact with."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		state, err := p.wsFor(ctx).Mapper().Map(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(formatState(state)), nil
	})

	// browser_fill
	s.AddTool(mcp.NewTool("browser_fill",
		mcp.WithDescription("Type into a field. Prefer `target` — the field's visible name, e.g. \"Email\". The framework finds it, so there is no ref to remember. `handle` is the lower-level alternative."),
		mcp.WithString("target", mcp.Description("The field's visible name, e.g. \"Email\"")),
		mcp.WithString("handle", mcp.Description("Element handle from browser_look or browser_map")),
		mcp.WithString("value", mcp.Required(), mcp.Description("Text to fill into the element")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		value := req.GetString("value", "")
		result, err := p.wsFor(ctx).Dispatcher().Fill(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "fill", "handle": handle, "ok": result.OK})
		return mcp.NewToolResultText(resultText(result)), nil
	})

	// browser_click
	s.AddTool(mcp.NewTool("browser_click",
		mcp.WithDescription("Click something on the page. Prefer `target` — the element's visible name, e.g. \"Sign in\". The framework finds it, so there is no ref to remember and no misclick when the page re-renders. `handle` is the lower-level alternative."),
		mcp.WithString("target", mcp.Description("The element's visible name, e.g. \"Sign in\"")),
		mcp.WithString("handle", mcp.Description("Element handle from browser_look or browser_map")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		result, err := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "click", "handle": handle, "ok": result.OK})
		return mcp.NewToolResultText(resultText(result)), nil
	})

	// browser_navigate
	s.AddTool(mcp.NewTool("browser_navigate",
		mcp.WithDescription("Navigate to a URL. Returns the new page URL and title."),
		mcp.WithString("url", mcp.Required(), mcp.Description("URL to navigate to")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		url := req.GetString("url", "")
		if url == "" {
			return nil, fmt.Errorf("url is required")
		}
		result, err := p.wsFor(ctx).Dispatcher().Navigate(ctx, p.wsFor(ctx).Tab(), url)
		if err != nil {
			return nil, err
		}
		pageURL, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish("navigate.after", map[string]any{"url": pageURL})
		out := "URL: " + pageURL
		if d := deltaText(result); d != "" {
			out += "\n" + d
		}
		return mcp.NewToolResultText(out), nil
	})

	// browser_read - readable page text, capped by a token budget
	s.AddTool(mcp.NewTool("browser_read",
		mcp.WithDescription("Read the current page's text (for understanding where to go next, not just interactive elements). Text is capped; page through long content with offset."),
		mcp.WithInteger("max_chars", mcp.Description("Maximum characters to return (default 8000)")),
		mcp.WithInteger("offset", mcp.Description("Start reading from this character offset")),
		mcp.WithString("selector", mcp.Description("CSS selector to restrict reading (default body)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		content, err := p.wsFor(ctx).Mapper().Read(ctx, p.wsFor(ctx).Tab(), contracts.ReadOptions{
			MaxChars: req.GetInt("max_chars", 0),
			Offset:   req.GetInt("offset", 0),
			Selector: req.GetString("selector", ""),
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
		return mcp.NewToolResultText(sb.String()), nil
	})

	// browser_wait - wait for a page condition (resilience, not guessing)
	s.AddTool(mcp.NewTool("browser_wait",
		mcp.WithDescription("Wait until a JavaScript expression is truthy (e.g. \"document.querySelector('#done') !== null\") or the timeout elapses. Prefer this to guessing/sleeping."),
		mcp.WithString("condition", mcp.Required(), mcp.Description("JavaScript expression that becomes truthy when the page is ready")),
		mcp.WithInteger("timeout_ms", mcp.Description("Timeout in milliseconds (default 30000)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := req.GetString("condition", "")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		timeout := time.Duration(req.GetInt("timeout_ms", 30000)) * time.Millisecond
		if err := p.wsFor(ctx).Tab().WaitFor(ctx, condition, timeout); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText("condition met"), nil
	})

	// browser_back
	s.AddTool(mcp.NewTool("browser_back",
		mcp.WithDescription("Go back to the previous page in history."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Back(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "back"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_forward
	s.AddTool(mcp.NewTool("browser_forward",
		mcp.WithDescription("Go forward to the next page in history."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Forward(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "forward"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_reload
	s.AddTool(mcp.NewTool("browser_reload",
		mcp.WithDescription("Reload the current page."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if err := p.wsFor(ctx).Tab().Reload(ctx); err != nil {
			return nil, err
		}
		u, _ := p.wsFor(ctx).Tab().URL(ctx)
		p.publish("navigate.after", map[string]any{"url": u, "action": "reload"})
		return mcp.NewToolResultText("URL: " + u), nil
	})

	// browser_snapshot - accessibility tree as compact text
	s.AddTool(mcp.NewTool("browser_download",
		mcp.WithDescription("Click something that produces a file, and return the file. Use it for receipts, statements, exports and anything else where the page answers with a download rather than a page — the click otherwise looks like it did nothing."),
		mcp.WithString("target", mcp.Description("The element's visible name, e.g. \"Download receipt\"")),
		mcp.WithString("handle", mcp.Description("Element handle from browser_look or browser_map")),
		mcp.WithString("dir", mcp.Description("Where to save it (default: a temp directory)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle, err := p.elementFor(ctx, req)
		if err != nil {
			return nil, err
		}
		dl, err := p.browser.WaitDownload(ctx, req.GetString("dir", ""), func() error {
			_, cerr := p.wsFor(ctx).Dispatcher().Click(ctx, p.wsFor(ctx).Tab(), handle)
			return cerr
		})
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("downloaded %s (%d bytes) to %s", dl.Name, dl.Bytes, dl.Path)), nil
	})

	s.AddTool(mcp.NewTool("browser_look",
		mcp.WithDescription("See the page the way a person would: the layout in reading order, what each element is, its state, and what it will do. Call this first, then act by name. It replaces snapshot+map+read for understanding a page, and needs no ref. Pass mode=compact for a flat, cheaper list of only the things you can act on."),
		mcp.WithString("mode", mcp.Description("full (default): the whole page in reading order. compact: one line per actionable element, no structure — the cheapest way to see what can be acted on, and smaller than any rival's summary.")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		view, err := p.wsFor(ctx).Mapper().Look(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(strings.TrimSpace(req.GetString("mode", "")), "compact") {
			return mcp.NewToolResultText(view.Compact()), nil
		}
		return mcp.NewToolResultText(view.Outline), nil
	})

	s.AddTool(mcp.NewTool("browser_captcha",
		mcp.WithDescription("Detect and, where a solver account is configured, answer the human-verification challenge on the page (reCAPTCHA, hCaptcha, Cloudflare Turnstile). Use it when a page presents a challenge. If no solver is configured it says so, and browser_await_human hands the challenge to a person instead. It never pretends to be a person."),
		mcp.WithString("action", mcp.Description("solve (default) answers the challenge; detect only reports which challenge is present.")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.captcha == nil {
			return mcp.NewToolResultText("no captcha solver is configured; set OPENWEBHANDS_CAPTCHA_KEY, or use browser_await_human"), nil
		}
		tab := p.wsFor(ctx).Tab()
		if strings.ToLower(strings.TrimSpace(req.GetString("action", "solve"))) == "detect" {
			kind, err := p.captcha.Kind(ctx, tab)
			if err != nil {
				return nil, err
			}
			if kind == "" {
				return mcp.NewToolResultText("no challenge on this page"), nil
			}
			return mcp.NewToolResultText("challenge: " + kind), nil
		}
		msg, err := p.captcha.Solve(ctx, tab)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(msg), nil
	})

	s.AddTool(mcp.NewTool("browser_snapshot",
		mcp.WithDescription("Return the page's accessibility tree as compact text (roles + names). An engine-native, LLM-friendly view of a page for understanding it."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		txt, err := p.wsFor(ctx).Mapper().Snapshot(ctx, p.wsFor(ctx).Tab())
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(txt), nil
	})

	// browser_storage_save - persist cookies + localStorage
	s.AddTool(mcp.NewTool("browser_storage_save",
		mcp.WithDescription("Save the current session (cookies + localStorage) to a file, so it can be restored later instead of logging in again."),
		mcp.WithString("path", mcp.Required(), mcp.Description("File path to write the session to")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := req.GetString("path", "")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		st, err := p.session.Save(ctx, path)
		if err != nil {
			return nil, err
		}
		p.publish("session.saved", map[string]any{"path": path, "cookies": len(st.Cookies)})
		return mcp.NewToolResultText(fmt.Sprintf("saved %d cookies to %s", len(st.Cookies), path)), nil
	})

	// browser_storage_load - restore a saved session
	s.AddTool(mcp.NewTool("browser_storage_load",
		mcp.WithDescription("Restore a previously saved session (cookies + localStorage) from a file."),
		mcp.WithString("path", mcp.Required(), mcp.Description("File path to read the session from")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.session == nil {
			return nil, fmt.Errorf("session store is not available")
		}
		path := req.GetString("path", "")
		if path == "" {
			return nil, fmt.Errorf("path is required")
		}
		if err := p.session.Load(ctx, path); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText("session restored from " + path), nil
	})

	// browser_select
	s.AddTool(mcp.NewTool("browser_select",
		mcp.WithDescription("Select an option in a dropdown by visible text or value. Returns only what changed."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle from browser_map/browser_snapshot")),
		mcp.WithString("value", mcp.Required(), mcp.Description("Option text or value to select")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		value := req.GetString("value", "")
		if handle == "" || value == "" {
			return nil, fmt.Errorf("handle and value are required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Select(ctx, p.wsFor(ctx).Tab(), handle, value)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "select", "handle": handle, "ok": res.OK})
		return mcp.NewToolResultText(resultText(res)), nil
	})

	// browser_check
	s.AddTool(mcp.NewTool("browser_check",
		mcp.WithDescription("Set a checkbox or radio to a state (default: check it)."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle from browser_map/browser_snapshot")),
		mcp.WithBoolean("checked", mcp.Description("Desired state (default true)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		checked := req.GetBool("checked", true)
		res, err := p.wsFor(ctx).Dispatcher().Check(ctx, p.wsFor(ctx).Tab(), handle, checked)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "check", "handle": handle, "ok": res.OK})
		return mcp.NewToolResultText(resultText(res)), nil
	})

	// browser_upload
	s.AddTool(mcp.NewTool("browser_upload",
		mcp.WithDescription("Set files on a file input."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle of the file input")),
		mcp.WithString("path", mcp.Required(), mcp.Description("File path to upload")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		path := req.GetString("path", "")
		if handle == "" || path == "" {
			return nil, fmt.Errorf("handle and path are required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Upload(ctx, p.wsFor(ctx).Tab(), handle, path)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "upload", "handle": handle, "ok": res.OK})
		return mcp.NewToolResultText(resultText(res)), nil
	})

	// browser_submit
	s.AddTool(mcp.NewTool("browser_submit",
		mcp.WithDescription("Submit the form containing the given element. Returns only what changed."),
		mcp.WithString("handle", mcp.Required(), mcp.Description("Element handle inside the form")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		handle := req.GetString("handle", "")
		if handle == "" {
			return nil, fmt.Errorf("handle is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Submit(ctx, p.wsFor(ctx).Tab(), handle)
		if err != nil {
			return nil, err
		}
		p.publish("action.after", map[string]any{"action": "submit", "handle": handle, "ok": res.OK})
		return mcp.NewToolResultText(resultText(res)), nil
	})

	// browser_tabs
	s.AddTool(mcp.NewTool("browser_tabs",
		mcp.WithDescription("Manage tabs: list, open, switch or close. Multi-page work happens across tabs."),
		mcp.WithString("action", mcp.Required(), mcp.Description("list | open | switch | close")),
		mcp.WithString("id", mcp.Description("Tab id, for switch and close")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		action := req.GetString("action", "list")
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
			return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
		case "open":
			t, err := p.browser.OpenTab(ctx)
			if err != nil {
				return nil, err
			}
			p.wsFor(ctx).SetTab(t)
			return mcp.NewToolResultText("opened " + t.ID()), nil
		case "switch":
			id := req.GetString("id", "")
			if id == "" {
				return nil, fmt.Errorf("id is required")
			}
			if err := p.browser.SwitchTab(ctx, id); err != nil {
				return nil, err
			}
			if t, err := p.browser.CurrentTab(ctx); err == nil {
				p.wsFor(ctx).SetTab(t)
			}
			return mcp.NewToolResultText("switched to " + id), nil
		case "close":
			id := req.GetString("id", "")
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
			return mcp.NewToolResultText("closed " + id), nil
		default:
			return nil, fmt.Errorf("unknown action %q (want list|open|switch|close)", action)
		}
	})

	// browser_eval
	s.AddTool(mcp.NewTool("browser_eval",
		mcp.WithDescription("Run a JavaScript expression in the page and return its value. The deterministic primitive for reading structured data (e.g. `() => JSON.stringify([...])`)."),
		mcp.WithString("script", mcp.Required(), mcp.Description("JavaScript expression to evaluate")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		script := req.GetString("script", "")
		if script == "" {
			return nil, fmt.Errorf("script is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Eval(ctx, p.wsFor(ctx).Tab(), script)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(out), nil
	})

	// browser_extract
	s.AddTool(mcp.NewTool("browser_extract",
		mcp.WithDescription("Extract named fields from the page by CSS selector. Pass a JSON object mapping field names to selectors, e.g. {\"title\":\"h1\",\"price\":\".price\"}. Returns JSON."),
		mcp.WithString("fields", mcp.Required(), mcp.Description("JSON object of {field: cssSelector}")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fields := req.GetString("fields", "")
		if fields == "" {
			return nil, fmt.Errorf("fields is required")
		}
		out, err := p.wsFor(ctx).Dispatcher().Extract(ctx, p.wsFor(ctx).Tab(), fields)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(out), nil
	})

	// browser_assert
	s.AddTool(mcp.NewTool("browser_assert",
		mcp.WithDescription("Evaluate a JavaScript condition and return PASS or FAIL. Use it to verify an action worked."),
		mcp.WithString("condition", mcp.Required(), mcp.Description("JavaScript expression expected to be truthy, e.g. document.querySelector('#done')")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		condition := req.GetString("condition", "")
		if condition == "" {
			return nil, fmt.Errorf("condition is required")
		}
		res, err := p.wsFor(ctx).Dispatcher().Assert(ctx, p.wsFor(ctx).Tab(), condition)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(res.Message), nil
	})

	// browser_totp
	s.AddTool(mcp.NewTool("browser_totp",
		mcp.WithDescription("Generate the current 2FA code (RFC 6238 TOTP) from a base32 secret, to fill a two-factor prompt. Fill it with browser_fill."),
		mcp.WithString("secret", mcp.Required(), mcp.Description("Base32 TOTP secret")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		secret := req.GetString("secret", "")
		if secret == "" {
			return nil, fmt.Errorf("secret is required")
		}
		code, err := p.wsFor(ctx).Dispatcher().TOTP(secret)
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(code), nil
	})

	// browser_screenshot
	s.AddTool(mcp.NewTool("browser_screenshot",
		mcp.WithDescription("Capture the page as an image (PNG). The visual fallback for pages the accessibility tree cannot describe."),
		mcp.WithBoolean("full_page", mcp.Description("Capture the whole page (default false)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		png, err := p.wsFor(ctx).Tab().Screenshot(ctx, req.GetBool("full_page", false))
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultImage("screenshot", base64.StdEncoding.EncodeToString(png), "image/png"), nil
	})

	// browser_await_human
	s.AddTool(mcp.NewTool("browser_await_human",
		mcp.WithDescription("Wait for a person to clear a browser check, a sign-in or an approval, and tell them where to act. Use this when browser_look reports a browser check or an access denial. The framework does not defeat those checks — that is somebody else's access control and a human has to satisfy it — so this hands the page to a person through the live view and waits for the page to stop being the challenge. It returns as soon as the check clears, or says plainly that it did not."),
		mcp.WithNumber("seconds", mcp.Description("How long to wait for the person (default 180)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		secs := req.GetInt("seconds", 180)
		if secs <= 0 {
			secs = 180
		}
		live := strings.TrimSuffix(contracts.Env("PUBLIC_URL"), "/") + "/live"
		if strings.TrimSuffix(contracts.Env("PUBLIC_URL"), "/") == "" {
			live = "/live"
		}

		challenged := func() string {
			view, err := ws.Mapper().Look(ctx, ws.Tab())
			if err != nil {
				return ""
			}
			// The outline names a challenge instead of the site. That marker is the
			// signal: the page loaded, but it is not the page the caller wanted.
			if i := strings.Index(view.Outline, "!! This is "); i >= 0 {
				rest := view.Outline[i+len("!! This is "):]
				if j := strings.Index(rest, ", not the page"); j >= 0 {
					return rest[:j]
				}
				return "a browser check"
			}
			return ""
		}

		first := challenged()
		deadline := time.Now().Add(time.Duration(secs) * time.Second)
		for time.Now().Before(deadline) {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(2 * time.Second):
			}
			if challenged() == "" {
				return mcp.NewToolResultText(fmt.Sprintf(
					"cleared — the page is the site now. It was %s.\nCarry on with browser_look.",
					first)), nil
			}
		}

		if first == "" {
			return mcp.NewToolResultText(
				"nothing needed a person — this page is not a browser check. Use browser_look."), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf(
			"still %s after %ds, so no person acted.\n"+
				"Open %s in a browser and solve it there, then call browser_await_human again.\n"+
				"Credentials and approvals are the person's own — the framework does not hold them "+
				"and does not defeat the check.", first, secs, live)), nil
	})

	// browser_act
	s.AddTool(mcp.NewTool("browser_act",
		mcp.WithDescription("Run several actions in one call — one round trip instead of many. Each step is {\"action\":\"fill\",\"target\":\"12\",\"value\":\"a@b.c\"} in the same vocabulary as the single-action tools: click, fill, select, check, uncheck, navigate, submit, upload, eval, wait. The sequence stops at the first step that fails and says which one."),
		mcp.WithString("steps", mcp.Required(), mcp.Description("JSON array of steps")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var steps []contracts.Step
		if err := json.Unmarshal([]byte(req.GetString("steps", "")), &steps); err != nil {
			return nil, fmt.Errorf("steps must be a JSON array of {action,target,value}: %w", err)
		}
		ws := p.wsFor(ctx)
		results, err := ws.Dispatcher().Act(ctx, ws.Tab(), steps)
		if err != nil {
			return nil, err
		}
		failed := -1
		for _, r := range results {
			if !r.OK {
				failed = r.Index
				break
			}
		}
		head := fmt.Sprintf("%d of %d steps ran", len(results), len(steps))
		if failed >= 0 {
			head = fmt.Sprintf("stopped at step %d of %d", failed, len(steps))
		}
		b, err := json.MarshalIndent(results, "", " ")
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(head + "\n" + string(b)), nil
	})

	// browser_objects
	s.AddTool(mcp.NewTool("browser_objects",
		mcp.WithDescription("The page as objects: every element with its role, name, value, state, action and depth, in reading order — not only the ones that can be acted on. This is the same page `browser_look` describes in text, for a caller that would rather read fields than parse prose."),
		mcp.WithBoolean("targets_only", mcp.Description("Return only the elements that can be acted on (default false)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
		view, err := ws.Mapper().Look(ctx, ws.Tab())
		if err != nil {
			return nil, err
		}
		els := view.Nodes
		if req.GetBool("targets_only", false) {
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
		return mcp.NewToolResultText(string(b)), nil
	})

	// browser_see
	s.AddTool(mcp.NewTool("browser_see",
		mcp.WithDescription("Capture the page as an image with every actionable element outlined and labelled with its handle. Visual grounding for what the text outline cannot carry: canvas, maps, charts, and the spatial relationship between things. Use it when the outline is thin, or when position matters."),
		mcp.WithBoolean("full_page", mcp.Description("Capture the whole page (default false)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		ws := p.wsFor(ctx)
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
		img, err := ws.Tab().See(ctx, marks, req.GetBool("full_page", false))
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultImage(
			fmt.Sprintf("annotated screenshot — each box is labelled with the handle to act on:\n%s", legend.String()),
			base64.StdEncoding.EncodeToString(img), "image/png"), nil
	})

	// browser_console
	s.AddTool(mcp.NewTool("browser_console",
		mcp.WithDescription("Return the console messages captured from the page since the last clear — the framework records them so you do not have to."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return mcp.NewToolResultText(contracts.FormatConsole(p.obsFor(ctx).Console())), nil
	})

	// browser_network
	s.AddTool(mcp.NewTool("browser_network",
		mcp.WithDescription("Return the network requests observed by the page since the last clear."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return mcp.NewToolResultText(contracts.FormatNetwork(p.obsFor(ctx).Network())), nil
	})

	// browser_dialogs
	s.AddTool(mcp.NewTool("browser_dialogs",
		mcp.WithDescription("Return the JavaScript dialogs seen on the page. Dialogs are auto-dismissed so they cannot stall a run."),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if p.obsFor(ctx) == nil {
			return nil, fmt.Errorf("observer not available")
		}
		return mcp.NewToolResultText(contracts.FormatDialogs(p.obsFor(ctx).Dialogs())), nil
	})

	// browser_find
	s.AddTool(mcp.NewTool("browser_find",
		mcp.WithDescription("Find elements by description and get their refs. by is text (default), regex or role. A locator: it reports what matches, and you choose."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Text to match, a regular expression, or a role name")),
		mcp.WithString("by", mcp.Description("text | regex | role (default text)")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		els, err := p.wsFor(ctx).Mapper().Find(ctx, p.wsFor(ctx).Tab(), req.GetString("query", ""), req.GetString("by", "text"))
		if err != nil {
			return nil, err
		}
		var sb strings.Builder
		for _, e := range els {
			fmt.Fprintf(&sb, "[%s] %s '%s'\n", e.Handle, e.Role, e.Name)
		}
		if sb.Len() == 0 {
			return mcp.NewToolResultText("no matches"), nil
		}
		return mcp.NewToolResultText(strings.TrimRight(sb.String(), "\n")), nil
	})

	// browser_emulate
	s.AddTool(mcp.NewTool("browser_emulate",
		mcp.WithDescription("Override device metrics, locale, geolocation, colour scheme or network state."),
		mcp.WithNumber("width", mcp.Description("Viewport width")),
		mcp.WithNumber("height", mcp.Description("Viewport height")),
		mcp.WithNumber("device_scale", mcp.Description("Device scale factor (default 1)")),
		mcp.WithBoolean("mobile", mcp.Description("Emulate a mobile device")),
		mcp.WithString("user_agent", mcp.Description("User agent override")),
		mcp.WithString("timezone", mcp.Description("IANA timezone, e.g. Asia/Kolkata")),
		mcp.WithString("locale", mcp.Description("Locale, e.g. en-IN")),
		mcp.WithNumber("latitude", mcp.Description("Geolocation latitude")),
		mcp.WithNumber("longitude", mcp.Description("Geolocation longitude")),
		mcp.WithBoolean("offline", mcp.Description("Go offline")),
		mcp.WithString("color_scheme", mcp.Description("light | dark")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		em := contracts.Emulation{
			Width:       req.GetInt("width", 0),
			Height:      req.GetInt("height", 0),
			DeviceScale: req.GetFloat("device_scale", 0),
			Mobile:      req.GetBool("mobile", false),
			UserAgent:   req.GetString("user_agent", ""),
			Timezone:    req.GetString("timezone", ""),
			Locale:      req.GetString("locale", ""),
			Latitude:    req.GetFloat("latitude", 0),
			Longitude:   req.GetFloat("longitude", 0),
			Offline:     req.GetBool("offline", false),
			ColorScheme: req.GetString("color_scheme", ""),
		}
		if err := p.wsFor(ctx).Tab().Emulate(ctx, em); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText("emulated"), nil
	})

	// browser_pdf
	s.AddTool(mcp.NewTool("browser_pdf",
		mcp.WithDescription("Render the page to PDF, returned as base64."),
		mcp.WithBoolean("landscape", mcp.Description("Landscape orientation")),
		mcp.WithBoolean("print_background", mcp.Description("Print background graphics")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		pdf, err := p.wsFor(ctx).Tab().PDF(ctx, contracts.PDFOptions{
			Landscape:       req.GetBool("landscape", false),
			PrintBackground: req.GetBool("print_background", false),
		})
		if err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(base64.StdEncoding.EncodeToString(pdf)), nil
	})

	// browser_block
	s.AddTool(mcp.NewTool("browser_block",
		mcp.WithDescription("Block requests whose URL matches the given patterns (comma-separated). Makes runs deterministic by dropping trackers, ads or heavy assets."),
		mcp.WithString("patterns", mcp.Required(), mcp.Description("Comma-separated URL patterns, e.g. *.png,*/ads/*")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var pats []string
		for _, s := range strings.Split(req.GetString("patterns", ""), ",") {
			if s = strings.TrimSpace(s); s != "" {
				pats = append(pats, s)
			}
		}
		if err := p.wsFor(ctx).Tab().BlockURLs(ctx, pats); err != nil {
			return nil, err
		}
		return mcp.NewToolResultText(fmt.Sprintf("blocked %d pattern(s)", len(pats))), nil
	})

	return s
}

func (p *MCPProtocol) Stop(ctx context.Context) error { return nil }

// metricsMiddleware times every tool call and publishes a tool.call event for
// the observability plugin. It also records the size of the returned text as a
// rough token count.
func (p *MCPProtocol) metricsMiddleware(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		name := req.Params.Name
		start := time.Now()
		res, err := next(ctx, req)
		status := "ok"
		if err != nil {
			status = "error"
		}
		tokens := 0
		if res != nil {
			for _, c := range res.Content {
				if tc, ok := c.(mcp.TextContent); ok {
					tokens += len(tc.Text)
				}
			}
		}
		// The client identity rides along, so an audit log can attribute a call
		// to a tenant without the transport knowing about auditing.
		p.publish("tool.call", map[string]any{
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
