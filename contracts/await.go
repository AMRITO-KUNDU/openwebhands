package contracts

import "context"

// PromiseEvaluator is implemented by a driver that can wait for a page promise.
//
// navigator.clipboard.readText() and anything else that answers later needs the
// promise awaited; a plain evaluation returns the promise object, whose string
// form is nothing useful.
type PromiseEvaluator interface {
	EvalAwait(ctx context.Context, js string) (string, error)
}
