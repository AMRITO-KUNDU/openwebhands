package contracts

import (
	"context"
	"time"
)

type Browser interface {
	Launch(ctx context.Context, cfg LaunchConfig) error
	Close(ctx context.Context) error

	// Tabs.
	NewTab(ctx context.Context) (Tab, error)
	OpenTab(ctx context.Context) (Tab, error)
	Tabs(ctx context.Context) ([]Tab, error)
	CurrentTab(ctx context.Context) (Tab, error)
	SwitchTab(ctx context.Context, id string) error
	CloseTab(ctx context.Context, id string) error

	SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)

	// Cookies back session persistence.
	GetCookies(ctx context.Context) ([]Cookie, error)
	SetCookies(ctx context.Context, cookies []Cookie) error
}

// Tab is the surface an agent drives. It covers navigation (including history),
// reading state, evaluating script, and waiting for conditions — the primitives a
// "browser for LLMs" needs to move across multiple pages, not just scrape one.
type Tab interface {
	ID() string
	Navigate(ctx context.Context, url string) error
	URL(ctx context.Context) (string, error)
	Close(ctx context.Context) error

	// History and reload.
	Back(ctx context.Context) error
	Forward(ctx context.Context) error
	Reload(ctx context.Context) error

	// Eval runs a JavaScript expression and returns its value as a string.
	Eval(ctx context.Context, js string) (string, error)

	// WaitFor blocks until the JavaScript expression `condition` evaluates to a
	// truthy value, or the timeout elapses. This is the primary resilience tool:
	// it replaces fixed sleeps with a real signal that the page is ready.
	WaitFor(ctx context.Context, condition string, timeout time.Duration) error
}

type LaunchConfig struct {
	Headless    bool
	UserDataDir string
	ExecPath    string
}
