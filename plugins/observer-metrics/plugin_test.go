package metrics

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"openwebhands/contracts"
)

// TestExposition scrapes the live endpoint and checks that prometheus/client_golang
// emits what we recorded — the point of the swap is that the exposition is the
// library's job, so this asserts the library's output, not ours.
func TestExposition(t *testing.T) {
	o := New(19099)

	o.inc("action.after")
	o.observeToolCall(contracts.Event{Payload: map[string]any{
		"tool": "browser_click", "status": "ok", "duration_ms": 1500, "tokens": 400,
	}})

	if err := o.Start(context.Background()); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer func() { _ = o.Stop(context.Background()) }()
	time.Sleep(300 * time.Millisecond)

	resp, err := http.Get("http://127.0.0.1:19099/metrics")
	if err != nil {
		t.Fatalf("scrape: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	got := string(body)

	for _, want := range []string{
		`openwebhands_events_total{topic="action.after"} 1`,
		`openwebhands_tool_calls_total{status="ok",tool="browser_click"} 1`,
		`openwebhands_tool_duration_seconds_count{tool="browser_click"} 1`,
		`openwebhands_tool_duration_seconds_sum{tool="browser_click"} 1.5`,
		`openwebhands_tool_tokens_total{tool="browser_click"} 400`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q\n--- got ---\n%s", want, got)
		}
	}
}
