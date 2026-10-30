package contracts

import (
	"errors"
	"testing"
	"time"
)

func TestBrowserControlIsOwnerScoped(t *testing.T) {
	ownerA := "test-control-a"
	ownerB := "test-control-b"
	t.Cleanup(func() {
		_ = ResumeBrowser(ownerA)
		_ = ResumeBrowser(ownerB)
	})

	if err := PauseBrowser(ownerA); err != nil {
		t.Fatal(err)
	}
	if !BrowserPaused(ownerA) || BrowserPaused(ownerB) {
		t.Fatal("pause state was not isolated to its owner")
	}
	if _, err := BeginBrowserAction(ownerA); !errors.Is(err, ErrBrowserPaused) {
		t.Fatalf("automated action error = %v, want ErrBrowserPaused", err)
	}
	end, err := BeginBrowserAction(ownerB)
	if err != nil {
		t.Fatalf("other owner's action was blocked: %v", err)
	}
	end()
}

func TestPauseAndResumeDoNotRaceActions(t *testing.T) {
	owner := "test-control-active"
	t.Cleanup(func() { _ = ResumeBrowser(owner) })

	end, err := BeginBrowserAction(owner)
	if err != nil {
		t.Fatal(err)
	}
	if err := PauseBrowser(owner); !errors.Is(err, ErrBrowserActionInFlight) {
		t.Fatalf("pause error = %v, want ErrBrowserActionInFlight", err)
	}
	if BrowserPaused(owner) {
		t.Fatal("failed pause left the session paused")
	}
	end()

	if err := PauseBrowser(owner); err != nil {
		t.Fatal(err)
	}
	humanEnd, err := BeginTakeoverAction(owner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := BeginTakeoverAction(owner); !errors.Is(err, ErrBrowserActionInFlight) {
		t.Fatalf("second human action error = %v, want ErrBrowserActionInFlight", err)
	}
	if err := ResumeBrowser(owner); !errors.Is(err, ErrBrowserActionInFlight) {
		t.Fatalf("resume during human action error = %v, want ErrBrowserActionInFlight", err)
	}
	humanEnd()
	if err := ResumeBrowser(owner); err != nil {
		t.Fatal(err)
	}
	if BrowserPaused(owner) {
		t.Fatal("resume did not clear pause state")
	}
	end, err = BeginBrowserAction(owner)
	if err != nil {
		t.Fatalf("automated action remained blocked after resume: %v", err)
	}
	end()
}

func TestBrowserControlRequiresOwner(t *testing.T) {
	if err := PauseBrowser(""); !errors.Is(err, ErrControlOwnerRequired) {
		t.Fatalf("empty-owner pause error = %v", err)
	}
	if _, err := BeginTakeoverAction(""); !errors.Is(err, ErrControlOwnerRequired) {
		t.Fatalf("empty-owner takeover error = %v", err)
	}
	if err := ResumeBrowser(""); !errors.Is(err, ErrControlOwnerRequired) {
		t.Fatalf("empty-owner resume error = %v", err)
	}
}

func TestBrowserPauseExpiresLazily(t *testing.T) {
	owner := "test-control-expiry"
	t.Cleanup(func() { _ = ResumeBrowser(owner) })
	if err := PauseBrowser(owner); err != nil {
		t.Fatal(err)
	}
	browserControls.Lock()
	browserControls.byOwner[owner].expiresAt = time.Now().Add(-time.Second)
	browserControls.Unlock()
	if BrowserPaused(owner) {
		t.Fatal("expired pause still blocks automation")
	}
	end, err := BeginBrowserAction(owner)
	if err != nil {
		t.Fatalf("automation remained blocked after expiry: %v", err)
	}
	end()
}
