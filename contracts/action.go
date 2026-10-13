package contracts

import "context"

type ActionDispatcher interface {
	Fill(ctx context.Context, tab Tab, handle string, value string) (ActionResult, error)
	Click(ctx context.Context, tab Tab, handle string) (ActionResult, error)
	Navigate(ctx context.Context, tab Tab, url string) (ActionResult, error)
}

type ActionResult struct {
	OK      bool
	Message string
	Delta   *PageDelta
}
