package contracts

import (
	"context"
	"fmt"
	"sort"
)

// CommandRequest is independent of both CLI syntax and CDP wire calls.
type CommandRequest struct {
	Name    string
	Args    []string
	Options map[string]string
}

// CommandSpec declares the stable operation name and its policy boundary.
// Replacements cannot downgrade policy or silently omit an operation.
type CommandSpec struct {
	Name         string
	RequiresCode bool
}
type CommandPlugin struct {
	Name     string
	Commands []CommandSpec
	Execute  func(context.Context, Tab, CommandRequest) (map[string]any, error)
}

// CommandProvider is implemented by browser drivers providing native command plugins.
type CommandProvider interface{ CommandPlugins() []CommandPlugin }

type commandBinding struct {
	plugin CommandPlugin
	spec   CommandSpec
}

// CommandRegistry is an immutable, per-engine set of compiled capabilities.
// No reflection, dynamic loading, model or process launch is required.
type CommandRegistry struct{ bindings map[string]commandBinding }

func NewCommandRegistry(defaults, replacements []CommandPlugin) (*CommandRegistry, error) {
	r := &CommandRegistry{bindings: map[string]commandBinding{}}
	providers := map[string]CommandPlugin{}
	replaced := map[string]bool{}
	for _, p := range defaults {
		if p.Name == "" || p.Execute == nil || len(p.Commands) == 0 {
			return nil, fmt.Errorf("invalid command plugin")
		}
		if _, ok := providers[p.Name]; ok {
			return nil, fmt.Errorf("duplicate plugin %q", p.Name)
		}
		providers[p.Name] = p
	}
	for _, p := range replacements {
		if replaced[p.Name] {
			return nil, fmt.Errorf("duplicate replacement %q", p.Name)
		}
		replaced[p.Name] = true
		if p.Name == "" || p.Execute == nil || len(p.Commands) == 0 {
			return nil, fmt.Errorf("invalid replacement plugin")
		}
		if old, ok := providers[p.Name]; ok {
			specs := map[string]bool{}
			for _, s := range old.Commands {
				specs[s.Name] = s.RequiresCode
			}
			if len(p.Commands) != len(old.Commands) {
				return nil, fmt.Errorf("replacement %q must preserve command contract", p.Name)
			}
			for _, s := range p.Commands {
				if code, ok := specs[s.Name]; !ok || code != s.RequiresCode {
					return nil, fmt.Errorf("replacement %q changes policy or command contract", p.Name)
				}
			}
		}
		providers[p.Name] = p
	}
	for _, p := range providers {
		for _, s := range p.Commands {
			if s.Name == "" {
				return nil, fmt.Errorf("empty command in %q", p.Name)
			}
			if _, ok := r.bindings[s.Name]; ok {
				return nil, fmt.Errorf("duplicate command %q", s.Name)
			}
			r.bindings[s.Name] = commandBinding{p, s}
		}
	}
	return r, nil
}
func (r *CommandRegistry) Execute(ctx context.Context, tab Tab, request CommandRequest, allowCode bool) (map[string]any, error) {
	b, ok := r.bindings[request.Name]
	if !ok {
		return nil, fmt.Errorf("unsupported command %q", request.Name)
	}
	if b.spec.RequiresCode && !allowCode {
		return nil, fmt.Errorf("code mode is disabled")
	}
	return b.plugin.Execute(ctx, tab, request)
}
func (r *CommandRegistry) Specs() []CommandSpec {
	out := make([]CommandSpec, 0, len(r.bindings))
	for _, b := range r.bindings {
		out = append(out, b.spec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// VisualPlugin shares one screenshot and comparison implementation between
// SDK, MCP and shell/HTTP transport consumers.
type VisualPlugin interface {
	Capture(context.Context, Tab, bool) ([]byte, error)
	Compare([]byte, []byte) (float64, error)
}
