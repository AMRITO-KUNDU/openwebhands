package contracts

import "context"

type LLM interface {
	Complete(ctx context.Context, messages []Message) (string, error)
}

type Message struct {
	Role    string
	Content string
}
