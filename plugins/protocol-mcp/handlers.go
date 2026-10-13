package mcp

import (
	"context"
	"fmt"
	"strings"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"agentbrowser/contracts"
)

type Handlers struct {
	Mapper     contracts.PageMapper
	Dispatcher contracts.ActionDispatcher
	Tab        contracts.Tab
}

func (h *Handlers) BrowserMap(ctx context.Context, req *mcp.CallToolRequest, input MapInput) (*mcp.CallToolResult, MapOutput, error) {
	state, err := h.Mapper.Map(ctx, h.Tab)
	if err != nil {
		return nil, MapOutput{}, err
	}
	var sb strings.Builder
	for _, e := range state.Elements {
		sb.WriteString(fmt.Sprintf("[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return nil, MapOutput{Elements: sb.String()}, nil
}

func (h *Handlers) BrowserFill(ctx context.Context, req *mcp.CallToolRequest, input FillInput) (*mcp.CallToolResult, FillOutput, error) {
	result, err := h.Dispatcher.Fill(ctx, h.Tab, input.Handle, input.Value)
	if err != nil {
		return nil, FillOutput{}, err
	}
	return nil, FillOutput{Result: "ok", Delta: formatDelta(result.Delta)}, nil
}

func (h *Handlers) BrowserClick(ctx context.Context, req *mcp.CallToolRequest, input ClickInput) (*mcp.CallToolResult, ClickOutput, error) {
	result, err := h.Dispatcher.Click(ctx, h.Tab, input.Handle)
	if err != nil {
		return nil, ClickOutput{}, err
	}
	return nil, ClickOutput{Result: "ok", Delta: formatDelta(result.Delta)}, nil
}

func (h *Handlers) BrowserNavigate(ctx context.Context, req *mcp.CallToolRequest, input NavigateInput) (*mcp.CallToolResult, NavigateOutput, error) {
	result, err := h.Dispatcher.Navigate(ctx, h.Tab, input.URL)
	if err != nil {
		return nil, NavigateOutput{}, err
	}
	url, _ := h.Tab.URL(ctx)
	return nil, NavigateOutput{URL: url, Title: result.Message}, nil
}

func formatDelta(delta *contracts.PageDelta) string {
	if delta == nil { return "" }
	var sb strings.Builder
	for _, e := range delta.Added {
		sb.WriteString(fmt.Sprintf("+[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	for _, e := range delta.Removed {
		sb.WriteString(fmt.Sprintf("-[%s] %s '%s'\n", e.Handle, e.Role, e.Name))
	}
	return sb.String()
}
