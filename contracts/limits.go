package contracts

// Limits bounds what one tenant may consume.
//
// It is enforced where the tenant is already resolved — one place, rather than a
// check scattered through every handler. Without it one customer can consume the
// whole deployment, and per-tenant billing has nothing to bill against.
//
// The interface exists rather than a hard-coded counter because the honest default
// is in-memory, and an in-memory count is per process: behind more than one replica
// each replica enforces its own share of the limit. That is the same shape of
// problem the session store has, and it wants the same answer.
type Limits interface {
	// Allow records a request for a tenant and reports whether it may proceed.
	// The error says why not, in words the caller can act on.
	Allow(tenant string) error

	// Release is called when a request finishes, so a limit on work in flight can
	// be released. It is safe to call for a tenant Allow refused.
	Release(tenant string)
}
