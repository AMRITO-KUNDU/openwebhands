package main

import (
	"testing"
	"time"

	browser "openwebhands/plugins/browser-cdp"
)

func newTestPool(max int) *workspacePool {
	// A CDP driver with no URL allocates tabs without connecting, which is all
	// this test needs: isolation is about allocation, not about a live browser.
	return newWorkspacePool(browser.NewCDPBrowser(""), max, nil, nil)
}

// TestWorkspacePoolIsolatesClients covers per-client isolation: the same client
// reuses its workspace, different clients never share a tab or mapper, and
// releasing frees it. No browser connection is needed — NewTab only allocates.
func TestWorkspacePoolIsolatesClients(t *testing.T) {
	pool := newTestPool(0)

	a1, err := pool.For("a")
	if err != nil {
		t.Fatal(err)
	}
	a2, err := pool.For("a")
	if err != nil {
		t.Fatal(err)
	}
	bb, err := pool.For("b")
	if err != nil {
		t.Fatal(err)
	}

	if a1 != a2 {
		t.Error("the same client should reuse its workspace")
	}
	if a1 == bb {
		t.Error("different clients must not share a workspace")
	}
	if a1.Tab() == bb.Tab() {
		t.Error("different clients must not share a tab")
	}
	if a1.Mapper() == bb.Mapper() {
		t.Error("different clients must not share a mapper")
	}

	pool.Release("a")
	if pool.Len() != 1 {
		t.Errorf("after release: %d workspaces, want 1", pool.Len())
	}
	a3, err := pool.For("a")
	if err != nil {
		t.Fatal(err)
	}
	if a3 == a1 {
		t.Error("a released client should get a fresh workspace")
	}
}

// TestWorkspaceCap bounds concurrency, so one daemon cannot be exhausted.
func TestWorkspaceCap(t *testing.T) {
	pool := newTestPool(1)

	if _, err := pool.For("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.For("b"); err == nil {
		t.Fatal("expected the second client to be refused at the cap")
	}
	// Freeing a slot lets the next client in.
	pool.Release("a")
	if _, err := pool.For("b"); err != nil {
		t.Fatalf("after freeing a slot: %v", err)
	}
}

// TestReapIdleWorkspaces covers the leak fix: a client that goes away without
// releasing must still be cleaned up.
func TestReapIdleWorkspaces(t *testing.T) {
	pool := newTestPool(0)

	if _, err := pool.For("gone"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.For("active"); err != nil {
		t.Fatal(err)
	}

	// Age one of them; the other stays fresh.
	pool.mu.Lock()
	pool.byClient["gone"].lastUsed = time.Now().Add(-2 * time.Hour)
	pool.mu.Unlock()

	if n := pool.Reap(time.Hour); n != 1 {
		t.Fatalf("reaped %d, want 1", n)
	}
	if pool.Len() != 1 {
		t.Errorf("after reap: %d workspaces, want 1", pool.Len())
	}
	if _, ok := pool.byClient["active"]; !ok {
		t.Error("the active workspace must survive the reap")
	}

	// A non-positive TTL disables reaping rather than wiping everything.
	if n := pool.Reap(0); n != 0 {
		t.Errorf("Reap(0) = %d, want 0", n)
	}
}
