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
	mu      sync.Mutex
	counts  map[string]int64
	started time.Time
	srv     *http.Server
}

// New creates a metrics observer that listens on the given port.
func New(port int) *Observer {
	if port <= 0 {
		port = 9090
	}
	return &Observer{port: port, counts: map[string]int64{}, started: time.Now()}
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

func (o *Observer) handleMetrics(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	defer o.mu.Unlock()

	var sb strings.Builder
	sb.WriteString("# HELP agentbrowser_events_total Bus events observed, by topic.\n")
	sb.WriteString("# TYPE agentbrowser_events_total counter\n")
	keys := make([]string, 0, len(o.counts))
	for k := range o.counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&sb, "agentbrowser_events_total{topic=%q} %d\n", k, o.counts[k])
	}
	sb.WriteString("# HELP agentbrowser_uptime_seconds Process uptime.\n")
	sb.WriteString("# TYPE agentbrowser_uptime_seconds gauge\n")
	fmt.Fprintf(&sb, "agentbrowser_uptime_seconds %.0f\n", time.Since(o.started).Seconds())

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprint(w, sb.String())
}
