package agentbrowser

import (
	"context"
	"testing"
)

// TestNewIsLazy: New must not need a browser, and a page call with no browser
// reachable must fail cleanly rather than panic.
func TestNewIsLazy(t *testing.T) {
	c, err := New(context.Background(), Config{CDPURL: "ws://127.0.0.1:1"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	if _, err := c.Map(context.Background()); err == nil {
		t.Error("expected an error when no browser is reachable")
	}
}

// TestDefaults checks the client is fully wired from the zero config.
func TestDefaults(t *testing.T) {
	c, err := New(context.Background(), Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer c.Close()

	if c.tab == nil || c.mapper == nil || c.actions == nil {
		t.Fatal("client not fully wired")
	}
	if c.observer == nil {
		t.Error("expected an observer — the tab implements contracts.Observer")
	}
	if c.Tab() == nil {
		t.Error("Tab() returned nil")
	}
}

// TestTOTPNeedsNoBrowser: the SDK's pure helpers work offline.
func TestTOTPNeedsNoBrowser(t *testing.T) {
	c, err := New(context.Background(), Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	code, err := c.TOTP("JBSWY3DPEHPK3PXP")
	if err != nil {
		t.Fatalf("TOTP: %v", err)
	}
	if len(code) != 6 {
		t.Errorf("TOTP = %q, want 6 digits", code)
	}
}
