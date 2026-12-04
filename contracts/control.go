package contracts

import (
	"sync"
)

// One browser, one action.
//
// This used to be a per-tenant lease with pause, resume and expiry, because the
// product could host many customers against one browser and a person could take
// a workspace over. Both are gone: the browser belongs to the person running
// this, and there is exactly one of them.
//
// What still matters is that two tool calls cannot drive the same tab at once —
// an MCP client is free to send them in parallel, and interleaved clicks on a
// page that is mid-navigation is how an agent ends up reporting something that
// never happened. So: a mutex, held for the length of one browser action.
var actionMu sync.Mutex

// BeginBrowserAction takes the browser for one action and returns the release.
// The owner argument is kept for call sites that still have an identity to pass;
// it no longer changes the behaviour, because there is nobody to separate.
func BeginBrowserAction(owner string) (func(), error) {
	actionMu.Lock()
	var once sync.Once
	return func() { once.Do(actionMu.Unlock) }, nil
}
