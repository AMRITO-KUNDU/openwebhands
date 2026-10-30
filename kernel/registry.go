package kernel

import (
	"context"
	"fmt"
	"strings"
)

// Registry runs the lifecycle plugins selected by application composition.
// It knows only the lifecycle interface; concrete implementations are chosen
// and compiled into the application at build time (Constitution, Article X).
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

func validatePlugin(p Plugin) error {
	if p == nil {
		return fmt.Errorf("plugin: nil registration")
	}
	name := p.Name()
	if strings.TrimSpace(name) == "" || strings.TrimSpace(name) != name {
		return fmt.Errorf("plugin %q: name must be non-empty and have no surrounding whitespace", name)
	}
	manifest := p.Manifest()
	if manifest.Name != name {
		return fmt.Errorf("plugin %q: manifest name %q does not match", name, manifest.Name)
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return fmt.Errorf("plugin %q: manifest version is required", name)
	}
	return nil
}

func (r *Registry) validate() error {
	seen := make(map[string]struct{}, len(r.plugins))
	for _, p := range r.plugins {
		if err := validatePlugin(p); err != nil {
			return err
		}
		name := p.Name()
		if _, exists := seen[name]; exists {
			return fmt.Errorf("plugin %q: duplicate registration", name)
		}
		seen[name] = struct{}{}
	}
	return nil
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
	if err := r.validate(); err != nil {
		return err
	}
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
	if err := r.validate(); err != nil {
		return err
	}
	if err := validatePlugin(p); err != nil {
		return err
	}
	for _, existing := range r.plugins {
		if existing.Name() == p.Name() {
			return fmt.Errorf("plugin %q: duplicate registration", p.Name())
		}
	}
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
