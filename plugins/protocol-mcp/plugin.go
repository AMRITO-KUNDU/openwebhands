package mcp

import (
	"context"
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
			// Every tool call takes a short lease, so two calls cannot drive one tab
			// at the same time.
			release, err := contracts.BeginBrowserAction("")
			if err != nil {
				return nil, err
			}
			defer release()

			// Say the call started, and say when it took long enough that the caller
			// would otherwise wonder. Both are best-effort and cost nothing when the
			// client sent no progress token.
			started := time.Now()
			progress(ctx, req, t.Name+" started")
			res, herr := h(ctx, req)
			if d := time.Since(started); d >= time.Second {
				progress(ctx, req, fmt.Sprintf("%s returned in %s", t.Name, d.Round(100*time.Millisecond)))
			}
			return res, herr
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

	p.addRunRecordTool(addTool)

	p.addActionTools(addTool)
	p.addReadTools(addTool)
	p.addSessionTools(addTool)
	p.addInspectTools(addTool)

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
