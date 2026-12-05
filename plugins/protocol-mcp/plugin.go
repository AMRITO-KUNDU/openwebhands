// Package mcp exposes the SDK as MCP tools, and nothing else.
//
// It is a thin adapter on purpose: six tools, each one a direct call into the
// Stagehand surface, with no logic of its own beyond decoding arguments and
// encoding results. Anything that decides something belongs in the SDK, where a
// Go caller gets the same behaviour without a transport in the way.
//
//	act         → Stagehand.Act / ActAction
//	observe     → Stagehand.Observe
//	extract     → Stagehand.Extract
//	agent       → Stagehand.Agent().Execute
//	page        → Page.Goto / Back / Forward / Reload / URL / Title
//	screenshot  → Page.Screenshot
//
// Six is the whole surface because the caller is already an agent: it does not
// need thirty verbs to click a button, it needs to say what it wants and be told
// what happened.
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
	sh *stagehand.Stagehand
}

// New builds the adapter over an initialised SDK instance.
func New(sh *stagehand.Stagehand) *Server { return &Server{sh: sh} }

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

// Start serves MCP over stdio, which is how an agent runs this: it launches the
// binary, speaks JSON-RPC on the pipe, and closes the process when it is done.
func (s *Server) Start(ctx context.Context) error {
	return s.build().Run(ctx, &mcpsdk.StdioTransport{})
}

func (s *Server) Stop(ctx context.Context) error { return nil }

// Build returns the configured MCP server, so a test (or another transport) can
// serve exactly the same tools.
func (s *Server) Build() *mcpsdk.Server { return s.build() }

func (s *Server) build() *mcpsdk.Server {
	srv := mcpsdk.NewServer(&mcpsdk.Implementation{Name: contracts.ProductName, Version: stagehand.Version}, nil)

	srv.AddTool(actTool(), s.handleAct)
	srv.AddTool(observeTool(), s.handleObserve)
	srv.AddTool(extractTool(), s.handleExtract)
	srv.AddTool(agentTool(), s.handleAgent)
	srv.AddTool(pageTool(), s.handlePage)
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
		"description": "A deterministic action to run instead of an instruction: selector (XPath), description, method, arguments. Takes precedence over instruction.",
		"properties": map[string]any{
			"selector":    prop("string", "Absolute XPath to the element."),
			"description": prop("string", "What the element is, for the record."),
			"method":      prop("string", "click, fill, type, select, press, hover, drag, check, upload, scroll, goto or eval."),
			"arguments":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "The method's operands, in order."},
		},
		"required": []string{"selector", "method"},
	}
}

func variablesProp() map[string]any {
	return map[string]any{
		"type":                 "object",
		"description":          "Values for %name% placeholders in the instruction. Substituted in this process; never sent to a model.",
		"additionalProperties": true,
	}
}

func actTool() *mcpsdk.Tool {
	return tool("act",
		"Perform one action on the page. Give an instruction in plain language (\"click Sign in\", \"fill the email with a@b.com\") or a deterministic action from observe. Returns what was done, in Stagehand's ActResult shape: {success, message, actionDescription, actions}.",
		map[string]any{
			"instruction": prop("string", "What to do, in plain language."),
			"action":      actionProp(),
			"variables":   variablesProp(),
			"timeout":     prop("integer", "Milliseconds to allow. Default: the instance timeout."),
		})
}

func observeTool() *mcpsdk.Tool {
	return tool("observe",
		"List what can be done to the page, best match first, as Action[]: {selector, description, method, arguments}. With no instruction it returns every interactive element. Use the selector it returns as the target of a later act.",
		map[string]any{
			"instruction":     prop("string", "What you are looking for, in plain language. Omit for everything."),
			"selector":        prop("string", "Scope the look to one subtree, as an XPath."),
			"ignoreSelectors": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Subtrees to skip, as CSS selectors."},
			"limit":           prop("integer", "How many actions to return. Default 10."),
			"variables":       variablesProp(),
		})
}

func extractTool() *mcpsdk.Tool {
	return tool("extract",
		"Pull data off the page. Pass a schema (an object whose keys are the fields you want, or a list of field names) and get back {data, missing, material, url, title}. Fields the page does not answer come back in missing rather than invented; material is the page text, so your own model can finish the job.",
		map[string]any{
			"instruction": prop("string", "What to extract, in plain language."),
			"schema":      map[string]any{"type": "object", "description": "Field names to fill, as an object or an array of strings.", "additionalProperties": true},
			"selector":    prop("string", "Scope the look to one subtree, as an XPath."),
			"variables":   variablesProp(),
		}, "instruction")
}

func agentTool() *mcpsdk.Tool {
	return tool("agent",
		"Run a multi-step task. The task is split into steps and each one is attempted in order; it stops at the first step that fails. Returns {success, message, plan, actions, steps}. DOM mode only: coordinate modes need a vision model this build does not ship.",
		map[string]any{
			"task":      prop("string", "The whole task, in plain language. \"fill the email, then click submit\"."),
			"maxSteps":  prop("integer", "Stop after this many steps. Default 10."),
			"mode":      prop("string", "DOM (default). CUA and HYBRID are refused by name."),
			"variables": variablesProp(),
		}, "task")
}

func pageTool() *mcpsdk.Tool {
	return tool("page",
		"Read or move the page: goto, back, forward, reload, url, title. Call it with no action to get the current url and title.",
		map[string]any{
			"action": prop("string", "goto, back, forward, reload, url or title. Omit to read url and title."),
			"url":    prop("string", "The address for goto."),
			"wait":   prop("boolean", "For goto, wait for the document to finish loading. Default true."),
		})
}

func screenshotTool() *mcpsdk.Tool {
	return tool("screenshot",
		"Capture the page as a PNG, for what structure cannot carry: canvas, charts, maps, and the layout of things. The accessibility-free view is cheaper; use this only when the picture is the answer.",
		map[string]any{
			"fullPage": prop("boolean", "Capture the whole scrollable page instead of the viewport."),
		})
}

// ---- handlers --------------------------------------------------------------

// args decodes a tool call's arguments once.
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

func num(m map[string]any, k string) int {
	if v, ok := m[k].(float64); ok {
		return int(v)
	}
	return 0
}

func boolean(m map[string]any, k string, def bool) bool {
	if v, ok := m[k].(bool); ok {
		return v
	}
	return def
}

func variables(m map[string]any) map[string]stagehand.VariableValue {
	raw, ok := m["variables"].(map[string]any)
	if !ok || len(raw) == 0 {
		return nil
	}
	out := make(map[string]stagehand.VariableValue, len(raw))
	for k, v := range raw {
		out[k] = v
	}
	return out
}

func action(m map[string]any) (contracts.Action, bool) {
	raw, ok := m["action"].(map[string]any)
	if !ok || len(raw) == 0 {
		return contracts.Action{}, false
	}
	a := contracts.Action{
		Selector:    str(raw, "selector"),
		Description: str(raw, "description"),
		Method:      str(raw, "method"),
		Arguments:   []string{},
	}
	if list, ok := raw["arguments"].([]any); ok {
		for _, v := range list {
			a.Arguments = append(a.Arguments, fmt.Sprint(v))
		}
	}
	if a.Selector == "" && a.Method == "" {
		return contracts.Action{}, false
	}
	return a, true
}

func jsonResult(v any) (*mcpsdk.CallToolResult, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode result: %w", err)
	}
	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: string(b)}},
	}, nil
}

func (s *Server) handleAct(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	if a, ok := action(m); ok {
		res, err := s.sh.ActAction(ctx, a)
		if err != nil {
			return nil, err
		}
		return jsonResult(res)
	}
	instruction := str(m, "instruction")
	if instruction == "" {
		return nil, fmt.Errorf("act needs an instruction or an action")
	}
	res, err := s.sh.Act(ctx, instruction, stagehand.ActOptions{
		Variables: variables(m),
		TimeoutMS: num(m, "timeout"),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handleObserve(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	var ignore []string
	if list, ok := m["ignoreSelectors"].([]any); ok {
		for _, v := range list {
			if s := fmt.Sprint(v); s != "" {
				ignore = append(ignore, s)
			}
		}
	}
	out, err := s.sh.Observe(ctx, str(m, "instruction"), stagehand.ObserveOptions{
		Selector:        str(m, "selector"),
		IgnoreSelectors: ignore,
		Limit:           num(m, "limit"),
		Variables:       variables(m),
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		out = []contracts.Action{}
	}
	return jsonResult(out)
}

func (s *Server) handleExtract(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	res, err := s.sh.Extract(ctx, str(m, "instruction"), m["schema"], stagehand.ExtractOptions{
		Selector:  str(m, "selector"),
		Variables: variables(m),
	})
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handleAgent(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	task := str(m, "task")
	if task == "" {
		return nil, fmt.Errorf("agent needs a task")
	}
	agent := s.sh.Agent(stagehand.AgentConfig{
		Mode:      str(m, "mode"),
		MaxSteps:  num(m, "maxSteps"),
		Variables: variables(m),
	})
	res, err := agent.Execute(ctx, task)
	if err != nil {
		return nil, err
	}
	return jsonResult(res)
}

func (s *Server) handlePage(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	page := s.sh.Page()
	switch str(m, "action") {
	case "goto":
		url := str(m, "url")
		if url == "" {
			return nil, fmt.Errorf("goto needs a url")
		}
		if err := page.Goto(ctx, url); err != nil {
			return nil, err
		}
	case "back":
		if err := page.Back(ctx); err != nil {
			return nil, err
		}
	case "forward":
		if err := page.Forward(ctx); err != nil {
			return nil, err
		}
	case "reload":
		if err := page.Reload(ctx); err != nil {
			return nil, err
		}
	case "", "url", "title":
		// A read. Falls through to the report below.
	default:
		return nil, fmt.Errorf("unknown page action %q (goto, back, forward, reload, url, title)", str(m, "action"))
	}

	url, err := page.URL(ctx)
	if err != nil {
		return nil, err
	}
	title, err := page.Title(ctx)
	if err != nil {
		return nil, err
	}
	return jsonResult(map[string]any{"url": url, "title": title})
}

func (s *Server) handleScreenshot(ctx context.Context, req *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
	m := args(req)
	png, err := s.sh.Page().Screenshot(ctx, boolean(m, "fullPage", false))
	if err != nil {
		return nil, err
	}
	url, _ := s.sh.Page().URL(ctx)
	return &mcpsdk.CallToolResult{Content: []mcpsdk.Content{
		&mcpsdk.TextContent{Text: "screenshot of " + url},
		&mcpsdk.ImageContent{Data: png, MIMEType: "image/png"},
	}}, nil
}
