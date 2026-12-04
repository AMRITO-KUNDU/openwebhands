package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// progress reports that a long call is still moving. It is best-effort: a client
// that sent no progress token gets nothing, and a failed notification never fails
// the tool.
//
// This exists because silence is the thing that makes a browser tool feel broken.
// A click that has to wait for a control spends its time in the driver, and
// without a notification the caller sees one call that returns in eight seconds
// with no idea whether the page was slow or the tool was stuck.
func progress(ctx context.Context, req *mcpsdk.CallToolRequest, message string) {
	if req == nil || req.Session == nil || req.Params == nil {
		return
	}
	token := req.Params.GetProgressToken()
	if token == nil {
		return
	}
	_ = req.Session.NotifyProgress(ctx, &mcpsdk.ProgressNotificationParams{
		ProgressToken: token,
		Progress:      1,
		Message:       message,
	})
}
