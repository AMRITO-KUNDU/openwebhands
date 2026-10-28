package kernel

import (
	"context"
	"fmt"
)

// Registry holds the lifecycle plugins for one process and runs them in order.
// The core never hard-codes a capability: a plugin is a module behind a
// contracts interface, registered here and started through the same path
// (Constitution, Article X).
//
// Start order is the order plugins are registered; Stop runs in reverse, so a
// plugin is torn down only after the ones that depend on it.
type Registry struct {
	plugins []Plugin
}

// NewRegistry creates a registry over the given plugins, in start order.
func NewRegistry(plugins ...Plugin) *Registry {
	return &Registry{plugins: plugins}
}

// Names returns the registered plugin names, in start order.
func (r *Registry) Names() []string {
	out := make([]string, 0, len(r.plugins))
	for _, p := range r.plugins {
		out = append(out, p.Name())
	}
	return out
}

// Start initialises and starts every plugin in order. If one fails, the ones
// already started are stopped, so a half-started process never lingers.
func (r *Registry) Start(ctx context.Context, deps Dependencies) error {
	for i, p := range r.plugins {
		if err := p.Init(ctx, deps); err != nil {
			r.stopFrom(ctx, i-1)
			return fmt.Errorf("%s: init: %w", p.Name(), err)
		}
		if err := p.Start(ctx); err != nil {
			r.stopFrom(ctx, i) // the failed plugin may have partially started
			return fmt.Errorf("%s: start: %w", p.Name(), err)
		}
	}
	return nil
}

// Add registers a plugin and starts it immediately. Use it for plugins known
// only after Start — such as the transport chosen at run time.
func (r *Registry) Add(ctx context.Context, p Plugin, deps Dependencies) error {
	if err := p.Init(ctx, deps); err != nil {
		return fmt.Errorf("%s: init: %w", p.Name(), err)
	}
	if err := p.Start(ctx); err != nil {
		_ = p.Stop(ctx)
		return fmt.Errorf("%s: start: %w", p.Name(), err)
	}
	r.plugins = append(r.plugins, p)
	return nil
}

// Stop shuts every registered plugin down, in reverse order.
func (r *Registry) Stop(ctx context.Context) { r.stopFrom(ctx, len(r.plugins)-1) }

func (r *Registry) stopFrom(ctx context.Context, i int) {
	for ; i >= 0; i-- {
		_ = r.plugins[i].Stop(ctx)
	}
}
