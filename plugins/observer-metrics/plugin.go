// Package metrics observes bus events and exposes them as Prometheus metrics over
// HTTP. The exposition is prometheus/client_golang's job — the text format, the
// label escaping and the histograms — so this plugin only records and registers.
package metrics

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"openwebhands/contracts"
	"openwebhands/kernel"
)

// Observer implements kernel.Plugin.
type Observer struct {
	bus     contracts.EventBus
	port    int
	started time.Time
	srv     *http.Server
	reg     *prometheus.Registry

	events     *prometheus.CounterVec
	toolCalls  *prometheus.CounterVec
	toolDur    *prometheus.HistogramVec
	toolTokens *prometheus.CounterVec
}

// New creates a metrics observer that listens on the given port.
func New(port int) *Observer {
	if port <= 0 {
		port = 9090
	}
	o := &Observer{port: port, started: time.Now(), reg: prometheus.NewRegistry()}

	o.events = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "openwebhands_events_total",
		Help: "Bus events observed, by topic.",
	}, []string{"topic"})

	o.toolCalls = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "openwebhands_tool_calls_total",
		Help: "MCP tool calls, by tool and status.",
	}, []string{"tool", "status"})

	o.toolDur = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "openwebhands_tool_duration_seconds",
		Help:    "Time spent in a tool call.",
		Buckets: prometheus.DefBuckets,
	}, []string{"tool"})

	o.toolTokens = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "openwebhands_tool_tokens_total",
		Help: "Approximate tokens returned, by tool.",
	}, []string{"tool"})

	o.reg.MustRegister(
		o.events,
		o.toolCalls,
		o.toolDur,
		o.toolTokens,
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "openwebhands_uptime_seconds",
			Help: "Process uptime.",
		}, func() float64 { return time.Since(o.started).Seconds() }),
	)
	return o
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
	mux.Handle("/metrics", promhttp.HandlerFor(o.reg, promhttp.HandlerOpts{}))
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
	o.events.WithLabelValues(topic).Inc()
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
	o.toolCalls.WithLabelValues(tool, status).Inc()
	o.toolDur.WithLabelValues(tool).Observe(float64(toInt64(e.Payload["duration_ms"])) / 1000.0)
	o.toolTokens.WithLabelValues(tool).Add(float64(toInt64(e.Payload["tokens"])))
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
