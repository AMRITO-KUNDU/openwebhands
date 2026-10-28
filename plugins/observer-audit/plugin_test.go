package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// syncBuf is a buffer the bus's goroutines can write while the test reads.
type syncBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuf) lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return strings.Split(strings.TrimRight(b.buf.String(), "\n"), "\n")
}

func (b *syncBuf) waitForLines(t *testing.T, n int) []string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if ls := b.lines(); len(ls) >= n && ls[0] != "" {
			return ls
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %d audit line(s); got %q", n, b.buf.String())
	return nil
}

func newAudit(t *testing.T) (*Audit, *kernel.Bus, *syncBuf) {
	t.Helper()
	bus := kernel.NewBus()
	a := &Audit{}
	if err := a.Init(context.Background(), kernel.Dependencies{Bus: bus}); err != nil {
		t.Fatal(err)
	}
	out := &syncBuf{}
	a.out = out // capture instead of stderr
	if err := a.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.Stop(context.Background()) })
	return a, bus, out
}

// TestWritesOneJSONLinePerCall is the core contract: one parseable object per
// call, carrying who and what and whether it worked.
func TestWritesOneJSONLinePerCall(t *testing.T) {
	_, bus, out := newAudit(t)

	bus.Publish("tool.call", contracts.Event{Payload: map[string]any{
		"tool":        "browser_click",
		"client":      "team-a",
		"status":      "ok",
		"duration_ms": 12,
		"tokens":      34,
	}})

	lines := out.waitForLines(t, 1)
	var rec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &rec); err != nil {
		t.Fatalf("not JSON: %v (%q)", err, lines[0])
	}
	if rec["client"] != "team-a" {
		t.Errorf("client = %v, want team-a", rec["client"])
	}
	if rec["tool"] != "browser_click" {
		t.Errorf("tool = %v, want browser_click", rec["tool"])
	}
	if rec["kind"] != "tool.call" {
		t.Errorf("kind = %v", rec["kind"])
	}
	if _, ok := rec["time"]; !ok {
		t.Error("expected a timestamp")
	}
}

// TestArgumentsAreNeverLogged is a security property, not a style choice: an
// audit log that records `browser_fill` arguments records passwords.
func TestArgumentsAreNeverLogged(t *testing.T) {
	_, bus, out := newAudit(t)

	bus.Publish("tool.call", contracts.Event{Payload: map[string]any{
		"tool":   "browser_fill",
		"client": "team-a",
		"status": "ok",
		// The kind of thing that must not survive into the trail.
		"arguments": map[string]any{"value": "hunter2"},
		"args":      `{"value":"hunter2"}`,
	}})

	line := out.waitForLines(t, 1)[0]
	if strings.Contains(line, "hunter2") {
		t.Fatalf("the audit line leaked an argument: %s", line)
	}
	if strings.Contains(line, "arguments") || strings.Contains(line, "args") {
		t.Errorf("the audit line carries an arguments field: %s", line)
	}
}

// TestUnknownClientIsLocal: a stdio or CLI call has no tenant.
func TestUnknownClientIsLocal(t *testing.T) {
	_, bus, out := newAudit(t)

	bus.Publish("tool.call", contracts.Event{Payload: map[string]any{"tool": "browser_map"}})

	var rec map[string]any
	if err := json.Unmarshal([]byte(out.waitForLines(t, 1)[0]), &rec); err != nil {
		t.Fatal(err)
	}
	if rec["client"] != "local" {
		t.Errorf("client = %v, want local", rec["client"])
	}
}
