package openwebhands

import (
	"context"
	"errors"
)

// BatchContext is what an ExperimentalBatch callback receives: the client, the
// page the batch works on, and the input the caller passed.
type BatchContext struct {
	*Client
	Page  *Page
	Input any
}

// ExperimentalBatch runs a callback with a page and the input it was given.
//
// Client's version exists to run the callback inside its extension service
// worker, so a batch of commands does not pay an SDK-to-browser round trip each.
// This build has no such round trip to avoid: the client and the driver are in one
// process, so the callback simply runs. The signature is kept so ported code
// compiles, and this note is here so nobody expects a worker that is not there.
func (s *Client) ExperimentalBatch(ctx context.Context, input any, fn func(ctx context.Context, batch *BatchContext) (any, error)) (any, error) {
	if fn == nil {
		return nil, errors.New("experimental batch: a callback is required")
	}
	page, err := s.target(ctx, nil)
	if err != nil {
		return nil, err
	}
	return fn(ctx, &BatchContext{Client: s, Page: page, Input: input})
}
