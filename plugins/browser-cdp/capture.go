package browser

import (
	"context"
)

// Screenshot captures the page.
//
// The labelled overlay that used to live here went with the handle mapper: the
// snapshot text is what an agent reads now, and a picture with boxes drawn on it
// was a second vocabulary for the same page.
func (t *CDPTab) Screenshot(ctx context.Context, fullPage bool) ([]byte, error) {
	if err := t.Ensure(ctx); err != nil {
		return nil, err
	}
	return t.Page.Context(ctx).Screenshot(fullPage, nil)
}
