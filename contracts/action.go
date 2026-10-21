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

	// Scripting and verification.
	Eval(ctx context.Context, tab Tab, script string) (string, error)
	Extract(ctx context.Context, tab Tab, fieldsJSON string) (string, error)
	Assert(ctx context.Context, tab Tab, condition string) (ActionResult, error)

	// Auth: generate a TOTP code from a base32 secret (2FA).
	TOTP(secret string) (string, error)

	// Act runs several actions in one call.
	//
	// This is the difference between one round trip and six. An agent filling a
	// form otherwise pays the transport cost per field; here it pays it once. The
	// sequence stops at the first step that fails and says which one, because
	// carrying on past a failure acts on a page that is no longer the one the
	// caller was describing.
	Act(ctx context.Context, tab Tab, steps []Step) ([]StepResult, error)
}

// Step is one action in a batch, in the same vocabulary as the single-action
// tools — so a caller that can do one already knows how to do several.
type Step struct {
	Action string `json:"action"`           // click, fill, select, check, navigate, submit, upload, eval
	Target string `json:"target,omitempty"` // a handle from look or browser_objects
	Value  string `json:"value,omitempty"`  // what to type, which option, or where to go
}

// StepResult is what one step did.
type StepResult struct {
	Index  int    `json:"index"`
	Action string `json:"action"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail,omitempty"`
}

type ActionResult struct {
	OK      bool
	Message string
	// Delta is what changed as a result of the action, so the caller does not
	// have to re-read the whole page.
	Delta *PageDelta
}
