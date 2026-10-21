// Package events is the watchdog plugin. It surfaces what the page did —
// console output, network activity and dialogs — so an agent never has to notice
// them itself, and so a blocking dialog cannot stall a run. The capture itself
// lives in the browser plugin (next to go-rod); this plugin binds it to the
// contracts.Observer surface other plugins and protocols consume.
package events

import (
	"context"
	"fmt"

	"agentbrowser/contracts"
	"agentbrowser/kernel"
)

// Observer implements kernel.Plugin and contracts.Observer.
type Observer struct {
	src contracts.Observer
}

func (o *Observer) Name() string { return "observer-events" }

func (o *Observer) Manifest() contracts.Manifest {
	return contracts.Manifest{
		Name:     "observer-events",
		Version:  "0.1.0",
		Language: "go",
		Entry:    ".",
		Provides: []string{"observation"},
	}
}

// Init binds to whatever implements contracts.Observer — normally the browser tab.
func (o *Observer) Init(ctx context.Context, deps kernel.Dependencies) error {
	// Prefer the tab: it is the real source. deps.Observer may be this very
	// plugin — the registry hands the same dependencies to everyone — and
	// delegating to ourselves would recurse.
	if obs, ok := deps.Tab.(contracts.Observer); ok {
		o.src = obs
		return nil
	}
	if deps.Observer != nil && deps.Observer != o {
		o.src = deps.Observer
		return nil
	}
	return fmt.Errorf("observer-events: no contracts.Observer available")
}

func (o *Observer) Start(ctx context.Context) error { return nil }
func (o *Observer) Stop(ctx context.Context) error  { return nil }

func (o *Observer) Console() []contracts.ConsoleMessage {
	if o.src == nil {
		return nil
	}
	return o.src.Console()
}

func (o *Observer) Network() []contracts.NetworkEvent {
	if o.src == nil {
		return nil
	}
	return o.src.Network()
}

func (o *Observer) Dialogs() []contracts.Dialog {
	if o.src == nil {
		return nil
	}
	return o.src.Dialogs()
}

func (o *Observer) ClearEvents() {
	if o.src != nil {
		o.src.ClearEvents()
	}
}
