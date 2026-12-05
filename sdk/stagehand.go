// Package stagehand is a browser for agents, in Stagehand's shape.
//
// The surface is Stagehand's on purpose — New, Init, Act, Observe, Extract,
// Agent, with Action and ActResult in the same fields — so a caller porting from
// the TypeScript library keeps its vocabulary. What differs is stated in one
// place: this package ships no model. Stagehand calls an LLM inside observe,
// extract and agent; here the caller already is one, and every method answers
// deterministically from the page unless a Model is injected with WithModel.
//
// Everything below the surface is a plugin behind a contracts interface: the
// snapshot strategy, the action runner, the transport. Swapping one is adding a
// module and registering it, not editing a switch.
package stagehand

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"openwebhands/contracts"
	"openwebhands/kernel"
	"openwebhands/plugins/actions"
	cdp "openwebhands/plugins/browser-cdp"
	dommapper "openwebhands/plugins/mapper-dom"
)

// Version is the product version. It is overridden at build time with
// -ldflags "-X openwebhands/sdk.Version=...".
var Version = "0.32.0"

// ErrNotInitialised is returned by every method before Init.
var ErrNotInitialised = errors.New("stagehand: call Init before using the browser")

// Stagehand is one browser, one tab, and the plugins that drive it.
//
// Every public method takes s.mu, because two calls must never drive one tab at
// once: the failure that produces is a click landing on whatever the other call
// navigated to a moment earlier, which reads as a flaky page rather than a bug in
// the caller.
type Stagehand struct {
	opts Options

	mu        sync.Mutex
	browser   contracts.Browser
	tab       contracts.Tab
	snapshot  contracts.Snapshotter
	runner    contracts.Runner
	registry  *kernel.Registry
	ready     bool
	closeOnce sync.Once
}

// New builds an instance. Nothing starts until Init.
func New(opts ...Option) *Stagehand {
	o := defaultOptions()
	for _, f := range opts {
		if f != nil {
			f(&o)
		}
	}
	return &Stagehand{opts: o}
}

// Init launches or attaches to the browser, opens a tab, and starts the plugin
// registry. It is safe to call twice.
func (s *Stagehand) Init(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ready {
		return nil
	}

	switch s.opts.Env {
	case "", Local:
	case Browserbase:
		return fmt.Errorf("env BROWSERBASE needs a Browserbase account and a provider client this build does not ship; use LOCAL")
	default:
		return fmt.Errorf("unknown env %q (use LOCAL)", s.opts.Env)
	}

	mode := s.opts.Mode
	if mode == "" {
		mode = "launch"
	}
	if mode != "launch" && mode != "attach" {
		return fmt.Errorf("invalid mode %q (use launch or attach)", mode)
	}

	browser := cdp.NewCDPBrowser(s.opts.CDPURL)
	if err := browser.Launch(ctx, contracts.LaunchConfig{
		Headless:    s.opts.Headless,
		UserDataDir: s.opts.UserDataDir,
		ExecPath:    s.opts.ExecPath,
		Mode:        mode,
		Proxy:       s.opts.Proxy,
		UserAgent:   s.opts.UserAgent,
		ExtraArgs:   s.opts.BrowserArgs,
		Extensions:  s.opts.Extensions,
	}); err != nil {
		return fmt.Errorf("launch browser: %w", err)
	}

	tab, err := browser.NewTab(ctx)
	if err != nil {
		_ = browser.Close(context.Background())
		return fmt.Errorf("open a tab: %w", err)
	}

	snapshotter := dommapper.New()
	runner := actions.New()
	registry := kernel.NewRegistry(snapshotter, runner)
	deps := kernel.Dependencies{
		Browser:     browser,
		Tab:         tab,
		Snapshotter: snapshotter,
		Runner:      runner,
		Bus:         kernel.NewBus(),
	}
	if err := registry.Start(ctx, deps); err != nil {
		_ = browser.Close(context.Background())
		return fmt.Errorf("start plugins: %w", err)
	}

	s.browser, s.tab, s.snapshot, s.runner, s.registry = browser, tab, snapshotter, runner, registry
	s.ready = true
	s.opts.Logger("stagehand %s ready — plugins: %v", Version, registry.Names())
	return nil
}

// Close stops the plugins and the browser. It is idempotent.
func (s *Stagehand) Close(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.ready {
		return nil
	}
	if s.registry != nil {
		s.registry.Stop(ctx)
	}
	err := s.browser.Close(ctx)
	s.ready = false
	return err
}

// Plugins lists the registered capabilities, in start order. It is what
// `openwebhands doctor` prints: a plugin that is not in this list is not running.
func (s *Stagehand) Plugins() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.registry == nil {
		return nil
	}
	return s.registry.Names()
}

// Page is the active tab, in Stagehand's wrapper shape.
func (s *Stagehand) Page() *Page { return &Page{s: s} }

// readyLocked reports whether the browser is up. The caller holds s.mu.
func (s *Stagehand) readyLocked() error {
	if !s.ready || s.tab == nil {
		return ErrNotInitialised
	}
	return nil
}

// deadline applies a call timeout, defaulting to the instance's.
func (s *Stagehand) deadline(ctx context.Context, timeoutMS int) (context.Context, context.CancelFunc) {
	d := s.opts.Timeout
	if timeoutMS > 0 {
		d = time.Duration(timeoutMS) * time.Millisecond
	}
	if d <= 0 {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, d)
}

// look takes one snapshot. The caller holds s.mu.
func (s *Stagehand) look(ctx context.Context, opts contracts.SnapshotOptions) (contracts.Snapshot, error) {
	if opts.Max <= 0 {
		opts.Max = s.opts.MaxElements
	}
	return s.snapshot.Snapshot(ctx, s.tab, opts)
}
