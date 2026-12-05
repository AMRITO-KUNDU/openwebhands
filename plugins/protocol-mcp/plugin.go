// Package mcp exposes the Stagehand client as MCP tools.
//
// Stagehand itself has no MCP server, so this adapter is ours — but it adds no
// vocabulary of its own. Every tool is a direct call into the SDK, and every
// result is the SDK's result struct marshalled as-is, so a caller that reads
// `{data, metadata}` over MCP gets the same JSON it would get from Go:
//
//	act        → Stagehand.Act          → ActResult
//	observe    → Stagehand.Observe      → ObserveResult
//	extract    → Stagehand.Extract      → ExtractResult
//	goto       → Page.Goto              → {url, status, status_text}
//	locator    → PageLocator.*          → {ok, result}
//	screenshot → Page.Screenshot        → image
//	page       → BrowserContext/Page    → {url, title, pages}
package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
	"openwebhands/kernel"
	stagehand "openwebhands/sdk"
)

// Server is the MCP transport plugin.
type Server struct {
	client *stagehand.Stagehand
}

// New builds the adapter over a created client.
func New(client *stagehand.Stagehand) *Server { return &Server{client: client} }

func (s *Server) Name() string { return "protocol-mcp" }

func (s *Server) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "protocol-mcp",
		Version:  "1.0.0",
		Language: "go",
		Entry:    "stdio",
		Provides: []string{"mcp"},
		Requires: []string{"snapshot", "xpath"},
	}
}

func (s *Server) Init(ctx context.Context, deps kernel.Dependencies) error { return nil }

// Start serves MCP over stdio, which is how an agent runs this.
func (s *Server) Start(ctx context.Context) error {
	return s.build().Run(ctx, &mcpsdk.StdioTransport{})
}

func (s *Server) Stop(ctx context.Context) error { return nil }

// Build returns the configured server, so a test or another transport can serve
// exactly the same tools.
func (s *Server) Build() *mcpsdk.Server { return s.build() }

func (s *Server) build() *mcpsdk.Server {
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{Name: contracts.ProductName, Version: stagehand.Version}, nil)
	srv.AddTool(actTool(), s.handleAct)
	srv.AddTool(observeTool(), s.handleObserve)
	srv.AddTool(extractTool(), s.handleExtract)
	srv.AddTool(gotoTool(), s.handleGoto)
	srv.AddTool(locatorTool(), s.handleLocator)
	srv.AddTool(screenshotTool(), s.handleScreenshot)
	srv.AddTool(pageTool(), s.handlePage)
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

func actTool() *mcpsdk.Tool {
	return tool("act",
		"Perform one action on the page, from a natural-language instruction or an action returned by observe. Returns Stagehand's ActResult: {data: {success, message, action_description, actions}, metadata}.",
		map[string]any{
			"instruction": prop("string", "What to do, in plain language."),
			"action":      actionProp(),
			"variables":   variablesProp(),
			"timeout":     prop("number", "Timeout in ms for the action."),
		})
}

func observeTool() *mcpsdk.Tool {
	return tool("observe",
		"List what can be done to the page, best match first. Returns Stagehand's ObserveResult: {data: [{selector, description, method, arguments}], metadata}. Use a selector it returns as the target of locator or act.",
		map[string]any{
			"instruction": prop("string", "What you are looking for, in plain language. Omit for every interactive element."),
			"selector":    prop("string", "Locator that scopes the observation to one element."),
			"variables":   variablesProp(),
		})
}

func extractTool() *mcpsdk.Tool {
	return tool("extract",
		"Pull data off the page. Pass a schema (an object whose keys are the fields you want) and get Stagehand's ExtractResult: {data: {...}, metadata}. Fields the page does not answer are omitted, never invented.",
		map[string]any{
			"instruction": prop("string", "What to extract, in plain language."),
			"schema":      map[string]any{"type": "object", "description": "Field names to fill.", "additionalProperties": true},
			"selector":    prop("string", "Locator that scopes the extraction to one element."),
		}, "instruction")
}

func gotoTool() *mcpsdk.Tool {
	return tool("goto",
		"Navigate the active page and wait for the document. Returns {url, status, status_text}; status is 0 when the page reported no response.",
		map[string]any{
			"url":        prop("string", "The address to open."),
			"wait_until": prop("string", "load (default), domcontentloaded or networkidle."),
			"timeout":    prop("integer", "Timeout in ms."),
		}, "url")
}

func locatorTool() *mcpsdk.Tool {
	return tool("locator",
		"Act on one element deterministically, by CSS selector or absolute XPath: click, fill, type, press, text, value, visible, count, check, uncheck, select, hover, wait. This is the path that needs no model and no guess — observe gives you the selector.",
		map[string]any{
			"selector":  prop("string", "CSS selector or absolute XPath."),
			"method":    prop("string", "click, fill, type, press, text, value, visible, count, check, uncheck, select, hover or wait."),
			"arguments": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Arguments for the method: the text to fill, the key to press, the options to select."},
			"timeout":   prop("number", "Timeout in ms."),
		}, "selector", "method")
}

func screenshotTool() *mcpsdk.Tool {
	return tool("screenshot",
		"Capture the active page as a PNG, for what structure cannot carry: canvas, charts, maps, layout.",
		map[string]any{
			"full_page": prop("boolean", "Capture the whole scrollable page instead of the viewport."),
		})
}

func pageTool() *mcpsdk.Tool {
	return tool("page",
		"Read or move the page: back, forward, reload, url, title, pages, new_page, active_page, close. With no action it returns the current url and title.",
		map[string]any{
			"action": prop("string", "back, forward, reload, url, title, pages, new_page, active_page or close."),
			"index":  prop("integer", "For active_page or close: which page in the list."),
		})
}

// ---- handlers --------------------------------------------------------------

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

func variables(m map[string]any) stagehand.Variables {
	raw, ok := m["variables"].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make(stagehand.Variables, len(raw))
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

func action(m map[string]any) (stagehand.Action, bool) {
	raw, ok := m["action"].(map[string]any)
	if !ok || len(raw) == 0 {
		return stagehand.Action{}, false
	}
	a := stagehand.Action{
		Selector:    str(raw, "selector"),
		Description: str(raw, "description"),
		Method:      str(raw, "method"),
		Arguments:   strings_(raw, "arguments"),
	}
	if a.Selector == "" {
		return stagehand.Action{}, false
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

func (s *Server) handleAct(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	opts := &stagehand.StagehandClientActOptions{
		Variables: variables(m),
		Timeout:   optionalFloat(m, "timeout"),
	}
	if a, ok := action(m); ok {
		res, err := s.client.Act(ctx, stagehand.ObservedAction(a), opts)
		if err != nil {
			return nil, err
		}
		return jsonResult(res)
	}
	instruction := str(m, "instruction")
	if instruction == "" {
		return nil, fmt.Errorf("act needs an instruction or an action")
	}
	res, err := s.client.Act(ctx, stagehand.ActInstruction(instruction), opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handleObserve(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	opts := &stagehand.StagehandClientObserveOptions{Variables: variables(m)}
	if sel := str(m, "selector"); sel != "" {
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		opts.Locator = page.Locator(sel)
	}
	res, err := s.client.Observe(ctx, optionalString(m, "instruction"), opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handleExtract(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	instruction := str(m, "instruction")
	if instruction == "" {
		return nil, fmt.Errorf("extract needs an instruction")
	}
	opts := &stagehand.StagehandClientExtractOptions{}
	if sel := str(m, "selector"); sel != "" {
		page, err := s.activePage(ctx)
		if err != nil {
			return nil, err
		}
		opts.Locator = page.Locator(sel)
	}
	res, err := s.client.Extract(ctx, instruction, m["schema"], opts)
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handleGoto(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	url := str(m, "url")
	if url == "" {
		return nil, fmt.Errorf("goto needs a url")
	}
	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	nav := &stagehand.PageNavigationOptions{}
	if state := str(m, "wait_until"); state != "" {
		ls := stagehand.LoadState(state)
		nav.WaitUntil = &ls
	}
	if ms := integer(m, "timeout"); ms > 0 {
		nav.Timeout = &ms
	}
	res, err := page.Goto(ctx, url, nav)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"url": url, "status": 0, "status_text": ""}
	if res != nil {
		out["url"] = res.URL()
		out["status"] = res.Status()
		out["status_text"] = res.StatusText()
	}
	return jsonResult(out)
}

func (s *Server) handleLocator(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	selector := str(m, "selector")
	method := str(m, "method")
	if selector == "" || method == "" {
		return nil, fmt.Errorf("locator needs a selector and a method")
	}
	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	loc := page.Locator(selector)
	argv := strings_(m, "arguments")
	arg := func(i int) string {
		if i < len(argv) {
			return argv[i]
		}
		return ""
	}
	timeout := optionalFloat(m, "timeout")

	switch method {
	case "click":
		if err := loc.Click(ctx, &stagehand.LocatorClickOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "fill":
		if err := loc.Fill(ctx, arg(0), &stagehand.LocatorFillOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "type":
		if err := loc.Type(ctx, arg(0), &stagehand.LocatorPressOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "press":
		if err := loc.Press(ctx, arg(0), &stagehand.LocatorPressOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "check":
		if err := loc.Check(ctx, &stagehand.LocatorClickOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "uncheck":
		if err := loc.Uncheck(ctx, &stagehand.LocatorClickOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "select":
		if err := loc.SelectOption(ctx, argv, &stagehand.LocatorSelectOptionOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "hover":
		if err := loc.Hover(ctx, &stagehand.LocatorClickOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "wait":
		if err := loc.WaitFor(ctx, &stagehand.LocatorWaitForOptions{Timeout: timeout}); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "text":
		v, err := loc.Text(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true, "result": v})
	case "value":
		v, err := loc.InputValue(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true, "result": v})
	case "visible":
		v, err := loc.IsVisible(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true, "result": v})
	case "count":
		v, err := loc.Count(ctx)
		if err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true, "result": v})
	}
	return nil, fmt.Errorf("unknown locator method %q (try click, fill, type, press, check, uncheck, select, hover, wait, text, value, visible, count)", method)
}

func (s *Server) handleScreenshot(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	page, err := s.activePage(ctx)
	if err != nil {
		return nil, err
	}
	full := boolean(m, "full_page", false)
	png, err := page.Screenshot(ctx, &stagehand.ScreenshotOptions{FullPage: &full})
	if err != nil {
		return nil, err
	}
	url, _ := page.URL(ctx)
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{
		&mcpsdk.TextContent{Text: "screenshot of " + url},
		&mcpsdk.ImageContent{Data: png, MIMEType: "image/png"},
	}}, nil
}

func (s *Server) handlePage(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	browser := s.client.Browser()
	bctx, err := browser.Context()
	if err != nil {
		return nil, err
	}
	page, err := bctx.ActivePage(ctx)
	if err != nil {
		return nil, err
	}

	switch str(m, "action") {
	case "back":
		if _, err := page.GoBack(ctx, nil); err != nil {
			return nil, err
		}
	case "forward":
		if _, err := page.GoForward(ctx, nil); err != nil {
			return nil, err
		}
	case "reload":
		if _, err := page.Reload(ctx, nil); err != nil {
			return nil, err
		}
	case "new_page":
		p, err := bctx.NewPage(ctx)
		if err != nil {
			return nil, err
		}
		return s.pageReport(ctx, p)
	case "active_page":
		pages, err := bctx.Pages(ctx)
		if err != nil {
			return nil, err
		}
		idx := integer(m, "index")
		if idx < 0 || idx >= len(pages) {
			return nil, fmt.Errorf("no page at index %d (%d open)", idx, len(pages))
		}
		if err := bctx.SetActivePage(ctx, pages[idx]); err != nil {
			return nil, err
		}
		return s.pageReport(ctx, pages[idx])
	case "close":
		pages, err := bctx.Pages(ctx)
		if err != nil {
			return nil, err
		}
		idx := integer(m, "index")
		if idx < 0 || idx >= len(pages) {
			return nil, fmt.Errorf("no page at index %d (%d open)", idx, len(pages))
		}
		if err := pages[idx].Close(ctx); err != nil {
			return nil, err
		}
		return jsonResult(map[string]any{"ok": true})
	case "pages":
		pages, err := bctx.Pages(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]map[string]any, 0, len(pages))
		for i, p := range pages {
			url, _ := p.URL(ctx)
			title, _ := p.Title(ctx)
			out = append(out, map[string]any{"index": i, "page_id": p.PageID(), "url": url, "title": title})
		}
		return jsonResult(out)
	case "", "url", "title":
	default:
		return nil, fmt.Errorf("unknown page action %q", str(m, "action"))
	}
	return s.pageReport(ctx, page)
}

func (s *Server) pageReport(ctx context.Context, page *stagehand.Page) (*mcpsdk.CallToolResult, error) {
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

func (s *Server) activePage(ctx context.Context) (*stagehand.Page, error) {
	bctx, err := s.client.Browser().Context()
	if err != nil {
		return nil, err
	}
	return bctx.ActivePage(ctx)
}
