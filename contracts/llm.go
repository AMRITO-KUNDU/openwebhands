package contracts

import "context"

// LLM is a completion function — a capability the framework may call for
// extraction or classification. It is deliberately not an agent: it answers one
// question about the page and returns. It never decides what to do next; the
// control loop belongs to the caller (Article XIII).
type LLM interface {
	Complete(ctx context.Context, messages []Message) (string, error)
}

type Message struct {
	Role    string
	Content string
}
