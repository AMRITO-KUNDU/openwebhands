package mcp

import (
	"context"
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"openwebhands/contracts"
)

func (p *MCPProtocol) addControlTools(addTool func(*mcpsdk.Tool, mcpsdk.ToolHandler)) {
	addTool(tool("browser_pause", "Pause new agent tool calls for this authenticated HTTP tenant so a person can take over the same workspace at /takeover for up to 15 minutes. The call refuses to pause while an operation is already in flight."), func(ctx context.Context, _ *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		tenant := contracts.ClientID(ctx)
		if tenant == "" {
			return nil, fmt.Errorf("browser_pause requires an authenticated HTTP tenant; stdio sessions do not have a tenant-bound remote takeover view")
		}
		if err := contracts.PauseBrowser(contracts.TenantWorkspaceKey(tenant)); err != nil {
			return nil, err
		}
		return textResult("paused for up to 15 minutes: new agent tool calls are blocked for this tenant. Open the authenticated /takeover page to operate the same browser workspace, then call browser_resume when finished."), nil
	})

	addTool(tool("browser_resume", "Release this authenticated HTTP tenant's human takeover pause. The caller remains responsible for checking the page and deciding what to do next."), func(ctx context.Context, _ *mcpsdk.CallToolRequest) (*mcpsdk.CallToolResult, error) {
		tenant := contracts.ClientID(ctx)
		if tenant == "" {
			return nil, fmt.Errorf("browser_resume requires an authenticated HTTP tenant")
		}
		if err := contracts.ResumeBrowser(contracts.TenantWorkspaceKey(tenant)); err != nil {
			return nil, err
		}
		return textResult("resumed: the pause is released on the same tenant browser workspace. Inspect the page before choosing the next action."), nil
	})
}
