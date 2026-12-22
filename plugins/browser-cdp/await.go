package browser

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// EvalAwait evaluates an expression and waits for it if it returns a promise.
func (t *CDPTab) EvalAwait(ctx context.Context, js string) (string, error) {
	if err := t.Ensure(ctx); err != nil {
		return "", err
	}
	res, err := t.Page.Context(ctx).Evaluate(rod.Eval(asJSFunc(js)).ByPromise())
	if err != nil {
		return "", err
	}
	if res == nil {
		return "", nil
	}
	return res.Value.Str(), nil
}

var _ contracts.PromiseEvaluator = (*CDPTab)(nil)

// GrantClipboard lets the page read and write the clipboard.
//
// Chrome gates the async clipboard behind a permission even on a loopback origin;
// without this, readText() rejects and the failure looks like a broken page.
func (t *CDPTab) GrantClipboard(ctx context.Context) error {
	if err := t.Ensure(ctx); err != nil {
		return err
	}
	call := proto.BrowserGrantPermissions{
		Permissions: []proto.BrowserPermissionType{
			proto.BrowserPermissionTypeClipboardReadWrite,
			proto.BrowserPermissionTypeClipboardSanitizedWrite,
		},
	}
	// The Browser domain is the browser's, not a page's: calling it on a page
	// session fails the same way Network.clearBrowserCookies did in reverse.
	if err := call.Call(t.browser.client); err != nil {
		return fmt.Errorf("grant clipboard: %w", err)
	}
	return nil
}
