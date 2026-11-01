package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	mcp "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

// This file is the small amount of glue between our tools and the official MCP
// SDK. The SDK gives us a Tool with a JSON-schema input and a handler that takes
// the raw request; these helpers let a tool be declared and its arguments read in
// one line each, so a tool definition stays a description and a body.

// toolArg is one input parameter of a tool.
type toolArg struct {
	name     string
	desc     string
	typ      string
	required bool
}

func str(n, d string) toolArg     { return toolArg{n, d, "string", false} }
func req(n, d string) toolArg     { return toolArg{n, d, "string", true} }
func boolArg(n, d string) toolArg { return toolArg{n, d, "boolean", false} }
func boolReq(n, d string) toolArg { return toolArg{n, d, "boolean", true} }
func num(n, d string) toolArg     { return toolArg{n, d, "number", false} }
func numReq(n, d string) toolArg  { return toolArg{n, d, "number", true} }
func intArg(n, d string) toolArg  { return toolArg{n, d, "integer", false} }
func intReq(n, d string) toolArg  { return toolArg{n, d, "integer", true} }

// tool builds an MCP tool with a JSON-schema input. The schema is written out
// rather than inferred, so what a client is told is exactly what this file says.
func tool(name, desc string, args ...toolArg) *mcp.Tool {
	props := make(map[string]any, len(args))
	var required []string
	for _, a := range args {
		props[a.name] = map[string]any{"type": a.typ, "description": a.desc}
		if a.required {
			required = append(required, a.name)
		}
	}
	schema := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		schema["required"] = required
	}
	return &mcp.Tool{Name: name, Description: desc, InputSchema: schema}
}

// textResult is the common result: one block of text.
// videoNote says what happened to the video, in one clause.
func videoNote(sum contracts.RecordingSummary) string {
	if sum.Video != "" {
		return " — " + sum.Video
	}
	if sum.VideoErr != "" {
		return " (" + sum.VideoErr + ")"
	}
	return ""
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

// imageResult returns a labelled image — the caption first, then the PNG, so a
// caller that cannot see images still learns what the picture was.
func imageResult(caption string, image []byte, mime string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.TextContent{Text: caption},
		&mcp.ImageContent{Data: image, MIMEType: mime},
	}}
}

// argsOf decodes a request's arguments. The SDK hands them over as raw JSON, so
// they are unmarshalled here into the object the schema describes.
func argsOf(req *mcp.CallToolRequest) map[string]any {
	if len(req.Params.Arguments) == 0 {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal(req.Params.Arguments, &m); err != nil {
		return nil
	}
	return m
}

func argStr(req *mcp.CallToolRequest, k string) string {
	v, _ := argsOf(req)[k].(string)
	return v
}

func argStrDef(req *mcp.CallToolRequest, k, def string) string {
	if v := argStr(req, k); v != "" {
		return v
	}
	return def
}

func argBool(req *mcp.CallToolRequest, k string) bool {
	v, _ := argsOf(req)[k].(bool)
	return v
}

func argBoolDef(req *mcp.CallToolRequest, k string, def bool) bool {
	if v, ok := argsOf(req)[k].(bool); ok {
		return v
	}
	return def
}

func argInt(req *mcp.CallToolRequest, k string) int {
	switch v := argsOf(req)[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return 0
}

func argIntDef(req *mcp.CallToolRequest, k string, def int) int {
	if _, ok := argsOf(req)[k]; ok {
		return argInt(req, k)
	}
	return def
}

func argFloat(req *mcp.CallToolRequest, k string) float64 {
	switch v := argsOf(req)[k].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	}
	return 0
}

// stepsOf accepts the structured array exposed by the current MCP schema and
// the JSON-encoded string accepted by older clients.
func stepsOf(req *mcp.CallToolRequest) ([]contracts.Step, error) {
	raw, ok := argsOf(req)["steps"]
	if !ok || raw == nil {
		return nil, fmt.Errorf("steps are required")
	}
	return decodeSteps(raw)
}

func decodeSteps(raw any) ([]contracts.Step, error) {
	var data []byte
	if encoded, ok := raw.(string); ok {
		data = []byte(encoded)
	} else {
		var err error
		data, err = json.Marshal(raw)
		if err != nil {
			return nil, fmt.Errorf("steps must be an array of action objects: %w", err)
		}
	}
	var steps []contracts.Step
	if err := json.Unmarshal(data, &steps); err != nil {
		return nil, fmt.Errorf("steps must be an array of {action,target,value}: %w", err)
	}
	return steps, nil
}

// sessionCtxKey names the context value carrying the MCP session id.
type sessionCtxKey struct{}

type workspaceContextKey struct{}

func sessionID(ctx context.Context) string {
	if v, ok := ctx.Value(sessionCtxKey{}).(string); ok {
		return v
	}
	return ""
}

// contextMiddleware carries the MCP session id into the context. The official SDK
// hands the session to the handler on the request rather than in the context, so
// this puts it where the workspace resolver already looks — the same place the
// HTTP transport puts a tenant.
func (p *MCPProtocol) contextMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if req != nil {
			if s := req.GetSession(); s != nil {
				if id := s.ID(); id != "" {
					ctx = context.WithValue(ctx, sessionCtxKey{}, id)
				}
			}
		}
		if method == "tools/call" {
			tenant := contracts.ClientID(ctx)
			if tenant != "" && p.workspaces == nil {
				return nil, fmt.Errorf("workspace unavailable: tenant workspace pool is not configured")
			}
			if p.workspaces == nil {
				return next(ctx, method, req)
			}
			id := ""
			if tenant != "" {
				id = contracts.TenantWorkspaceKey(tenant)
			} else {
				id = sessionID(ctx)
			}
			if id != "" {
				workspace, err := p.workspaces.For(id)
				if err != nil {
					return nil, fmt.Errorf("workspace unavailable: %w", err)
				}
				if workspace == nil {
					return nil, fmt.Errorf("workspace unavailable: workspace pool returned nil")
				}
				ctx = context.WithValue(ctx, workspaceContextKey{}, workspace)
			}
		}
		return next(ctx, method, req)
	}
}
