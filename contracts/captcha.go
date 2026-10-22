package contracts

import "context"

// Captcha reads a human-verification challenge off a page and, when the caller
// has configured a solver account, answers it and injects the token.
//
// It is an integration, not a bypass: the caller brings their own solver
// credentials (the 2Captcha API shape), and the plugin does the round trip —
// find the sitekey, ask the solver, put the token where the page expects it. A
// session with no solver configured still works: the challenge is detected and
// reported, and browser_await_human hands it to a person instead.
type Captcha interface {
	// Kind reports the challenge on the page — "recaptcha", "hcaptcha",
	// "turnstile" or "cloudflare" — or "" when there is none.
	Kind(ctx context.Context, tab Tab) (string, error)
	// Solve answers the challenge on the page and injects the token, returning a
	// description of what it did. It is an error to call it when Configured is
	// false, or when the page has no challenge.
	Solve(ctx context.Context, tab Tab) (string, error)
	// Configured reports whether a solver account is available.
	Configured() bool
}
