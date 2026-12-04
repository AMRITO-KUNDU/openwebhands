package contracts

import (
	"sync"
	"testing"
	"time"
)

// TestBeginBrowserActionSerialises is the whole contract now: one action at a
// time, and releasing lets the next one in.
func TestBeginBrowserActionSerialises(t *testing.T) {
	release, err := BeginBrowserAction("")
	if err != nil {
		t.Fatalf("first action: %v", err)
	}

	got := make(chan struct{})
	go func() {
		second, err := BeginBrowserAction("")
		if err != nil {
			t.Errorf("second action: %v", err)
			close(got)
			return
		}
		second()
		close(got)
	}()

	select {
	case <-got:
		t.Fatal("a second action ran while the first held the browser")
	case <-time.After(50 * time.Millisecond):
	}

	release()
	select {
	case <-got:
	case <-time.After(time.Second):
		t.Fatal("the second action never ran after release")
	}
}

// TestReleaseIsIdempotent: a double release must not unlock someone else's work.
func TestReleaseIsIdempotent(t *testing.T) {
	release, _ := BeginBrowserAction("")
	release()
	release()

	var wg sync.WaitGroup
	done := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		r, _ := BeginBrowserAction("")
		defer r()
		close(done)
	}()
	wg.Wait()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("a double release left the browser locked")
	}
}
