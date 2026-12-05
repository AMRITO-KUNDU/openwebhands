package stagehand

import (
	"context"

	"openwebhands/contracts"
)

// Model is the brain seam, and the one place this package refuses to make a
// choice for you.
//
// Stagehand calls an LLM inside observe, extract and agent. This product does
// not ship one: the caller is an agent already — Claude Code, opencode, a Go
// service with its own client — and the browser is its hands. So the same
// methods exist with the same signatures, and when no Model is injected they
// answer deterministically from the page instead of guessing.
//
// Inject one with WithModel and every method routes through it, which is how a
// caller that does want an in-process model gets Stagehand's behaviour exactly.
type Model interface {
	// Observe chooses which of the page's actions match an instruction, best
	// first. The snapshot is the full list; the model narrows it.
	Observe(ctx context.Context, instruction string, snap contracts.Snapshot) ([]contracts.Action, error)

	// Act picks the single action an instruction describes.
	Act(ctx context.Context, instruction string, snap contracts.Snapshot) (contracts.Action, error)

	// Extract fills a schema from a page.
	Extract(ctx context.Context, instruction string, schema any, snap contracts.Snapshot) (map[string]any, error)

	// Plan splits a task into steps a deterministic runner can attempt.
	Plan(ctx context.Context, task string, snap contracts.Snapshot) ([]string, error)
}
