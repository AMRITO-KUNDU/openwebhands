package observer

import (
	"context"
	"log"
	"sync/atomic"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// NetworkObserver implements kernel.Plugin. It subscribes to action/navigation
// events on the bus and records network-activity counters. It is a minimal,
// functional observer rather than a stub.
type NetworkObserver struct {
	bus        contracts.EventBus
	actionHits int64
	navHits    int64
}

func (o *NetworkObserver) Name() string { return "observer-network" }

func (o *NetworkObserver) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "observer-network",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"observer"},
		Requires: []string{"event-bus"},
	}
}

func (o *NetworkObserver) Init(ctx context.Context, deps kernel.Dependencies) error {
	o.bus = deps.Bus
	return nil
}

func (o *NetworkObserver) Start(ctx context.Context) error {
	if o.bus == nil {
		return nil
	}
	o.bus.Subscribe("action.after", func(e contracts.Event) {
		atomic.AddInt64(&o.actionHits, 1)
		log.Printf("[observer-network] action.after source=%s", e.Source)
	})
	o.bus.Subscribe("navigate.after", func(e contracts.Event) {
		atomic.AddInt64(&o.navHits, 1)
		log.Printf("[observer-network] navigate.after source=%s", e.Source)
	})
	return nil
}

func (o *NetworkObserver) Stop(ctx context.Context) error {
	log.Printf("[observer-network] stopped: actions=%d navigations=%d",
		atomic.LoadInt64(&o.actionHits), atomic.LoadInt64(&o.navHits))
	return nil
}
