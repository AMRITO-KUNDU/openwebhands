// Package mcp exposes the Client client as MCP tools.
//
// Client itself has no MCP server, so this adapter is ours — but it adds no
// vocabulary of its own. Every tool is a direct call into the SDK, and every
// result is the SDK's result struct marshalled as-is, so a caller that reads
// `{data, metadata}` over MCP gets the same JSON it would get from Go:
//
//	act        → Client.Act          → ActResult
//	observe    → Client.Observe      → ObserveResult
//	extract    → Client.Extract      → ExtractResult
//	goto       → Page.Goto              → {url, status, status_text}
//	locator    → PageLocator.*          → {ok, result}
//	screenshot → Page.Screenshot        → image
//	page       → BrowserContext/Page    → {url, title, pages}
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/AMRITO-KUNDU/openwebhands/sdk"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server is the MCP transport plugin.
type Server struct {
	client    *openwebhands.Client
	snapshots *snapshots
	// allowCode is the policy for the one capability that can do more than the
	// page offers: running a script. The simple actions are always allowed; this
	// is the switch for everything else.
	allowCode      bool
	observeDefault bool
}

// Option configures the server.
type Option func(*Server)

// WithAllowCode decides whether the run tool may execute a script. The default is
// false, so a caller that says nothing gets the small surface.
func WithAllowCode(allow bool) Option { return func(s *Server) { s.allowCode = allow } }

// WithObserveDefault lets an agent opt into action+observation as the default.
func WithObserveDefault(enabled bool) Option { return func(s *Server) { s.observeDefault = enabled } }

// New builds the adapter over a created client.
func New(client *openwebhands.Client, options ...Option) *Server {
	s := &Server{client: client, snapshots: newSnapshots()}
	for _, option := range options {
		if option != nil {
			option(s)
		}
	}
	return s
}

func (s *Server) Name() string { return "protocol-mcp" }

// Start serves MCP over stdio, which is how an agent runs this.
func (s *Server) Start(ctx context.Context) error {
	return s.build().Run(ctx, &mcpsdk.StdioTransport{})
}

func (s *Server) Stop(ctx context.Context) error { return nil }

// Build returns the configured server, so a test or another transport can serve
// exactly the same tools.
func (s *Server) Build() *mcpsdk.Server { return s.build() }

func (s *Server) build() *mcpsdk.Server {
	instructions := AgentInstructions
	if s.observeDefault {
		instructions += "\nAgent mode: run automatically returns the updated tree/diff. Use observe:false only when a new observation is unnecessary. Verify stated conditions with expect; use op:verify to check without taking an action."
	}
	srv := mcpsdk.NewServer(
		&mcpsdk.Implementation{Name: contracts.ProductName, Version: openwebhands.Version},
		// The instructions travel in the handshake, so a local agent knows the
		// order to call the three tools in without anyone pasting a prompt.
		&mcpsdk.ServerOptions{Instructions: instructions},
	)
	srv.AddTool(snapshotTool(), s.handleSnapshot)
	srv.AddTool(runTool(), s.handleRun)
	srv.AddTool(screenshotTool(), s.handleScreenshot)
	return srv
}

// ---- tools -----------------------------------------------------------------

func tool(name, description string, props map[string]any, required ...string) *mcpsdk.Tool {
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return &mcpsdk.Tool{Name: name, Description: description, InputSchema: schema}
}

func prop(typ, desc string) map[string]any {
	return map[string]any{"type": typ, "description": desc}
}

func actionProp() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "An action returned by observe, to run instead of an instruction.",
		"properties": map[string]any{
			"selector":    prop("string", "CSS selector or XPath for the element."),
			"description": prop("string", "Human-readable description of the action."),
			"method":      prop("string", "The method to execute (click, fill, etc.)."),
			"arguments":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Arguments to pass to the method."},
		},
		"required": []string{"selector", "description"},
	}
}

func variablesProp() map[string]any {
	return map[string]any{
		"type":                 "object",
		"description":          "Values for %name% placeholders in the instruction. Substituted in this process and never sent anywhere.",
		"additionalProperties": true,
	}
}

func screenshotTool() *mcpsdk.Tool {
	return tool("screenshot",
		"Capture the active page as a PNG, for what structure cannot carry: canvas, charts, maps, layout.",
		map[string]any{
			"full_page": prop("boolean", "Capture the whole scrollable page instead of the viewport."),
		})
}

func args(req *mcpsdk.CallToolRequest) map[string]any {
	if req == nil || len(req.Params.Arguments) == 0 {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(req.Params.Arguments, &m); err != nil {
		return nil
	}
	return m
}

func str(m map[string]any, k string) string {
	v, _ := m[k].(string)
	return v
}

func num(m map[string]any, k string) float64 {
	if v, ok := m[k].(float64); ok {
		return v
	}
	return 0
}

func integer(m map[string]any, k string) int {
	return int(num(m, k))
}

func boolean(m map[string]any, k string, def bool) bool {
	if v, ok := m[k].(bool); ok {
		return v
	}
	return def
}

func strings_(m map[string]any, k string) []string {
	list, ok := m[k].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, v := range list {
		out = append(out, fmt.Sprint(v))
	}
	return out
}

func variables(m map[string]any) openwebhands.Variables {
	raw, ok := m["variables"].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make(openwebhands.Variables, len(raw))
	for k, v := range raw {
		out[k] = v
	}
	return out
}

func optionalString(m map[string]any, k string) *string {
	if v, ok := m[k].(string); ok && v != "" {
		return &v
	}
	return nil
}

func optionalFloat(m map[string]any, k string) *float64 {
	if v, ok := m[k].(float64); ok && v > 0 {
		return &v
	}
	return nil
}

func action(m map[string]any) (openwebhands.Action, bool) {
	raw, ok := m["action"].(map[string]any)
	if !ok || len(raw) == 0 {
		return openwebhands.Action{}, false
	}
	a := openwebhands.Action{
		Selector:    str(raw, "selector"),
		Description: str(raw, "description"),
		Method:      str(raw, "method"),
		Arguments:   strings_(raw, "arguments"),
	}
	if a.Selector == "" {
		return openwebhands.Action{}, false
	}
	return a, true
}

func jsonResult(v any) (*mcpsdk.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: string(b)}}}, nil
}

func (s *Server) handleScreenshot(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	full := boolean(m, "full_page", false)
	png, err := page.Screenshot(ctx, &openwebhands.ScreenshotOptions{FullPage: &full})
	if err != nil {
		return nil, err
	}
	url, _ := page.URL(ctx)
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{
		&mcpsdk.TextContent{Text: "screenshot of " + url},
		&mcpsdk.ImageContent{Data: png, MIMEType: "image/png"},
	}}, nil
}

func (s *Server) pageReport(ctx context.Context, page *openwebhands.Page) (*mcpsdk.CallToolResult, error) {
	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	title, err := page.Title(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(map[string]any{"url": url, "title": title, "page_id": page.PageID()})
}

func (s *Server) activePage(ctx context.Context) (*openwebhands.Page, error) {
	bctx, err := s.client.Browser().Context()
	if err != nil {
		return nil, err
	}
	return bctx.ActivePage(ctx)
}
