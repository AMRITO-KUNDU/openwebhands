package contracts

import "context"

type ActionDispatcher interface {
	// Navigation and the basic interactions.
	Fill(ctx context.Context, tab Tab, handle string, value string) (ActionResult, error)
	Click(ctx context.Context, tab Tab, handle string) (ActionResult, error)
	Navigate(ctx context.Context, tab Tab, url string) (ActionResult, error)

	// Form controls.
	Select(ctx context.Context, tab Tab, handle string, value string) (ActionResult, error)
	Check(ctx context.Context, tab Tab, handle string, checked bool) (ActionResult, error)
	Upload(ctx context.Context, tab Tab, handle string, path string) (ActionResult, error)
	Submit(ctx context.Context, tab Tab, handle string) (ActionResult, error)
}

type ActionResult struct {
	OK      bool
	Message string
	// Delta is what changed as a result of the action, so the caller does not
	// have to re-read the whole page.
	Delta *PageDelta
}
