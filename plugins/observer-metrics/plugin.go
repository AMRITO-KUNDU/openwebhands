// Package metrics observes bus events and exposes them in Prometheus text
// format over HTTP. It is deliberately dependency-free; swapping in the
// OpenTelemetry SDK later means replacing this one plugin, not the core.
package metrics

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// Observer implements kernel.Plugin.
type Observer struct {
	bus     contracts.EventBus
	port    int
	started time.Time
	srv     *http.Server

	mu       sync.Mutex
	counts   map[string]int64 // topic -> count
	calls    map[string]int64 // "tool|status" -> count
	durSum   map[string]float64
	durCount map[string]int64
	tokens   map[string]int64 // tool -> tokens
}

// New creates a metrics observer that listens on the given port.
func New(port int) *Observer {
	if port <= 0 {
		port = 9090
	}
	return &Observer{
		port:     port,
		started:  time.Now(),
		counts:   map[string]int64{},
		calls:    map[string]int64{},
		durSum:   map[string]float64{},
		durCount: map[string]int64{},
		tokens:   map[string]int64{},
	}
}

func (o *Observer) Name() string { return "observer-metrics" }

func (o *Observer) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "observer-metrics",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"metrics"},
		Requires: []string{"event-bus"},
	}
}

func (o *Observer) Init(ctx context.Context, deps kernel.Dependencies) error {
	o.bus = deps.Bus
	return nil
}

func (o *Observer) Start(ctx context.Context) error {
	if o.bus != nil {
		for _, topic := range []string{"action.after", "navigate.after", "session.saved"} {
			t := topic
			o.bus.Subscribe(t, func(e contracts.Event) { o.inc(t) })
		}
		o.bus.Subscribe("tool.call", o.observeToolCall)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", o.handleMetrics)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	})
	o.srv = &http.Server{Addr: fmt.Sprintf(":%d", o.port), Handler: mux}
	go func() {
		_ = o.srv.ListenAndServe()
	}()
	return nil
}

func (o *Observer) Stop(ctx context.Context) error {
	if o.srv == nil {
		return nil
	}
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return o.srv.Shutdown(sctx)
}

func (o *Observer) inc(topic string) {
	o.mu.Lock()
	o.counts[topic]++
	o.mu.Unlock()
}

// observeToolCall records latency, status and tokens for a single tool call.
func (o *Observer) observeToolCall(e contracts.Event) {
	tool := toStr(e.Payload["tool"])
	if tool == "" {
		return
	}
	status := toStr(e.Payload["status"])
	if status == "" {
		status = "ok"
	}
	durMs := float64(toInt64(e.Payload["duration_ms"]))
	toks := toInt64(e.Payload["tokens"])

	o.mu.Lock()
	o.calls[tool+"|"+status]++
	o.durSum[tool] += durMs
	o.durCount[tool]++
	o.tokens[tool] += toks
	o.mu.Unlock()
}

func (o *Observer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	defer o.mu.Unlock()

	var sb strings.Builder

	sb.WriteString("# HELP agentbrowser_events_total Bus events observed, by topic.\n")
	sb.WriteString("# TYPE agentbrowser_events_total counter\n")
	for _, k := range sortedKeys(o.counts) {
		fmt.Fprintf(&sb, "agentbrowser_events_total{topic=%q} %d\n", k, o.counts[k])
	}

	sb.WriteString("# HELP agentbrowser_tool_calls_total MCP tool calls, by tool and status.\n")
	sb.WriteString("# TYPE agentbrowser_tool_calls_total counter\n")
	for _, k := range sortedKeys(o.calls) {
		parts := strings.SplitN(k, "|", 2)
		fmt.Fprintf(&sb, "agentbrowser_tool_calls_total{tool=%q,status=%q} %d\n", parts[0], parts[1], o.calls[k])
	}

	sb.WriteString("# HELP agentbrowser_tool_duration_seconds_sum Total time spent in a tool.\n")
	sb.WriteString("# TYPE agentbrowser_tool_duration_seconds_sum counter\n")
	for _, tool := range sortedKeys(o.durSum) {
		fmt.Fprintf(&sb, "agentbrowser_tool_duration_seconds_sum{tool=%q} %.3f\n", tool, o.durSum[tool]/1000.0)
	}

	sb.WriteString("# HELP agentbrowser_tool_duration_seconds_count Number of timed tool calls.\n")
	sb.WriteString("# TYPE agentbrowser_tool_duration_seconds_count counter\n")
	for _, tool := range sortedKeys(o.durCount) {
		fmt.Fprintf(&sb, "agentbrowser_tool_duration_seconds_count{tool=%q} %d\n", tool, o.durCount[tool])
	}

	sb.WriteString("# HELP agentbrowser_tool_tokens_total Approximate tokens returned, by tool.\n")
	sb.WriteString("# TYPE agentbrowser_tool_tokens_total counter\n")
	for _, tool := range sortedKeys(o.tokens) {
		fmt.Fprintf(&sb, "agentbrowser_tool_tokens_total{tool=%q} %d\n", tool, o.tokens[tool])
	}

	sb.WriteString("# HELP agentbrowser_uptime_seconds Process uptime.\n")
	sb.WriteString("# TYPE agentbrowser_uptime_seconds gauge\n")
	fmt.Fprintf(&sb, "agentbrowser_uptime_seconds %.0f\n", time.Since(o.started).Seconds())

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprint(w, sb.String())
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int:
		return int64(n)
	case int64:
		return n
	case float64:
		return int64(n)
	}
	return 0
}

func toStr(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
