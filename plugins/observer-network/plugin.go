package observer

import (
	"context"
	"agentbrowser/contracts"
)

type NetworkObserver struct {
	bus contracts.EventBus
}

func (o *NetworkObserver) Start(ctx context.Context) error {
	o.bus.Subscribe("action.after", func(e contracts.Event) {
		// capture network activity after each action
	})
	o.bus.Subscribe("navigate.after", func(e contracts.Event) {
		// capture network activity after navigation
	})
	return nil
}

func (o *NetworkObserver) Stop(ctx context.Context) error { return nil }
