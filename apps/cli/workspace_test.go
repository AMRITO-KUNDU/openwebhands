package main

import (
	"testing"

	browser "agentbrowser/plugins/browser-lightpanda"
)

// TestWorkspacePoolIsolatesClients covers the per-client isolation: the same
// client reuses its workspace, different clients never share a tab or mapper,
// and releasing frees it. No browser connection is needed — NewTab only
// allocates.
func TestWorkspacePoolIsolatesClients(t *testing.T) {
	b := browser.NewLightpandaBrowser("ws://127.0.0.1:9222")
	pool := newWorkspacePool(b, "http://127.0.0.1:8080")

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
	a3, err := pool.For("a")
	if err != nil {
		t.Fatal(err)
	}
	if a3 == a1 {
		t.Error("a released client should get a fresh workspace")
	}
}
