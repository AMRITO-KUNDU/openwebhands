package contracts

import (
	"context"
	"testing"
)

// TestClientIDContext covers the client-identity plumbing that lets a protocol
// resolve the right workspace.
func TestClientIDContext(t *testing.T) {
	ctx := context.Background()
	if ClientID(ctx) != "" {
		t.Error("a plain context should carry no client id")
	}
	ctx = WithClientID(ctx, "conn-7")
	if got := ClientID(ctx); got != "conn-7" {
		t.Errorf("ClientID = %q, want conn-7", got)
	}
}

// TestNewWorkspaceBundles covers the default workspace adapter.
func TestNewWorkspaceBundles(t *testing.T) {
	w := NewWorkspace(nil, nil, nil)
	if w == nil {
		t.Fatal("NewWorkspace returned nil")
	}
	if w.Tab() != nil || w.Mapper() != nil || w.Dispatcher() != nil {
		t.Error("expected the bundled values back")
	}
}

func TestTenantWorkspaceKeyIsNamespaced(t *testing.T) {
	key := TenantWorkspaceKey("team-a")
	if key == "team-a" || !IsTenantWorkspaceKey(key) {
		t.Fatalf("tenant workspace key %q is not namespaced", key)
	}
	if IsTenantWorkspaceKey("local-session-1") {
		t.Fatal("local MCP session was misclassified as an HTTP tenant")
	}
}
