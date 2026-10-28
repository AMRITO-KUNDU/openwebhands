// Package audit writes an append-only audit trail of tool calls, one JSON
// object per line, so an operator can answer "who did what, when, and did it
// work".
//
// It subscribes to the event bus rather than wrapping the tool handlers, so
// auditing is a plugin like any other: the transport and the tools know nothing
// about it, and it can be dropped in without touching them.
//
// What it deliberately does NOT log: tool arguments. `browser_fill` carries
// passwords, `browser_upload` carries file paths, and an audit log that records
// credentials is a liability rather than a control. The tool name, the tenant,
// the outcome and the timing are recorded; the arguments are not.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
)

// Audit implements kernel.Plugin.
type Audit struct {
	bus    contracts.EventBus
	out    io.Writer
	closer io.Closer
	mu     sync.Mutex
}

func (a *Audit) Name() string { return "observer-audit" }

func (a *Audit) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "observer-audit",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"audit-log"},
		Requires: []string{"event-bus"},
	}
}

// Init wires the bus and the destination. Set OPENWEBHANDS_AUDIT_FILE to write
// to a file; otherwise the trail goes to stderr, where a container runtime or a
// log shipper already collects it.
func (a *Audit) Init(ctx context.Context, deps kernel.Dependencies) error {
	a.bus = deps.Bus
	a.out = os.Stderr

	if path := contracts.Env("AUDIT_FILE"); path != "" {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return fmt.Errorf("audit log: %w", err)
		}
		a.out = f
		a.closer = f
	}
	return nil
}

// Start subscribes to the events worth auditing.
func (a *Audit) Start(ctx context.Context) error {
	if a.bus == nil {
		return nil
	}
	a.bus.Subscribe("tool.call", func(e contracts.Event) {
		a.write(e.Payload)
	})
	return nil
}

// Stop closes the destination if we opened one.
func (a *Audit) Stop(ctx context.Context) error {
	if a.closer != nil {
		return a.closer.Close()
	}
	return nil
}

// write emits one JSON object per line. A single writer is serialised, so
// concurrent tool calls cannot interleave and produce an unparsable line.
func (a *Audit) write(payload map[string]any) {
	rec := map[string]any{
		"time": time.Now().UTC().Format(time.RFC3339Nano),
		"kind": "tool.call",
	}
	client := "local"
	if c, ok := payload["client"].(string); ok && c != "" {
		client = c
	}
	rec["client"] = client
	for _, k := range []string{"tool", "status", "duration_ms", "tokens"} {
		if v, ok := payload[k]; ok {
			rec[k] = v
		}
	}

	line, err := json.Marshal(rec)
	if err != nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	_, _ = a.out.Write(append(line, '\n'))
}
