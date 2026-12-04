package dispatcher

import (
	"context"
	"testing"
	"time"

	"openwebhands/contracts"
)

func TestClickContextUsesOneBoundedOperationDeadline(t *testing.T) {
	ctx, cancel := clickContext(context.Background())
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("click context has no deadline")
	}
	remaining := time.Until(deadline)
	if remaining <= clickOperationTimeout-500*time.Millisecond || remaining > clickOperationTimeout {
		t.Fatalf("click budget = %s, want about %s", remaining, clickOperationTimeout)
	}

	parent, cancelParent := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancelParent()
	bounded, cancelBounded := clickContext(parent)
	defer cancelBounded()
	parentDeadline, _ := parent.Deadline()
	clickDeadline, ok := bounded.Deadline()
	if !ok || !clickDeadline.Equal(parentDeadline) {
		t.Fatalf("click deadline = %v, want caller deadline %v", clickDeadline, parentDeadline)
	}
}

// TestLooksStale decides when a failure is worth re-finding the element for. Get
// this wrong in one direction and a dead handle is never healed; wrong in the
// other and every real failure — an occluded button, a disabled control — gets a
// pointless second attempt that finds the same problem.
func TestLooksStale(t *testing.T) {
	stale := []string{
		"handle not found",
		"after 3 attempts: deep element not found",
		"no element with role=\"button\" name=\"Save\"",
		"no matches",
		"the element is no longer attached",
	}
	for _, m := range stale {
		if !looksStale(m) {
			t.Errorf("expected %q to be treated as a dead handle", m)
		}
	}
	real := []string{
		"not clicked: div \"Overlay\" covers it at the click point",
		"element is not enabled",
		"\"Submit\" matches 2 elements, so I have not acted",
		"timed out waiting for the element to be visible",
	}
	for _, m := range real {
		if looksStale(m) {
			t.Errorf("expected %q NOT to be treated as a dead handle", m)
		}
	}
}

type healTestMapper struct {
	contracts.PageMapper
	handle string
	found  bool
	calls  int
}

func (m *healTestMapper) Heal(_ context.Context, _ contracts.Tab, _ string) (string, bool) {
	m.calls++
	return m.handle, m.found
}

func TestWithHealRetriesARefreshedSameHandle(t *testing.T) {
	mapper := &healTestMapper{handle: "stable-ref-7", found: true}
	d := &Dispatcher{Mapper: mapper}
	runs := 0
	res, err := d.withHeal(context.Background(), nil, "stable-ref-7", func(handle string) (contracts.ActionResult, error) {
		runs++
		if handle != "stable-ref-7" {
			t.Fatalf("retry handle = %q, want same stable ref", handle)
		}
		if runs == 1 {
			return contracts.ActionResult{OK: false, Message: `no element with role="link" name="Continue"`}, nil
		}
		return contracts.ActionResult{OK: true, Message: "clicked"}, nil
	})
	if err != nil || !res.OK || runs != 2 || mapper.calls != 1 {
		t.Fatalf("withHeal() = (%+v, %v), runs=%d heals=%d; want one refreshed retry", res, err, runs, mapper.calls)
	}
	if res.Message != "clicked (re-found after the page changed)" {
		t.Fatalf("message = %q, want recovery note", res.Message)
	}
}

func TestWithHealDoesNotRetryAmbiguousTarget(t *testing.T) {
	mapper := &healTestMapper{handle: "", found: false}
	d := &Dispatcher{Mapper: mapper}
	runs := 0
	_, _ = d.withHeal(context.Background(), nil, "old-ref", func(string) (contracts.ActionResult, error) {
		runs++
		return contracts.ActionResult{OK: false, Message: "handle not found"}, nil
	})
	if runs != 1 {
		t.Fatalf("action ran %d times, want one attempt when re-find is ambiguous", runs)
	}
}
