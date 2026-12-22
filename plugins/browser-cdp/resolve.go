package browser

import (
	"context"
	"fmt"

	"github.com/AMRITO-KUNDU/openwebhands/contracts"
)

// ResolveSelector collapses any locator identifier into a plain CSS selector or
// absolute XPath, so a page script that knows only one selector can read it.
func (t *CDPTab) ResolveSelector(ctx context.Context, identifier string) (string, error) {
	if identifier == "" {
		return "", fmt.Errorf("empty locator")
	}
	if !isSpecialIdentifier(identifier) {
		return identifier, nil
	}
	el, err := t.resolveRod(ctx, identifier)
	if err != nil {
		return "", err
	}
	return t.xpathOf(ctx, el)
}

var _ contracts.SelectorResolver = (*CDPTab)(nil)
