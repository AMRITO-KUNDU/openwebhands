package contracts

import "context"

type Browser interface {
	Launch(ctx context.Context, cfg LaunchConfig) error
	Close(ctx context.Context) error
	NewTab(ctx context.Context) (Tab, error)
	Tabs(ctx context.Context) ([]Tab, error)
	SendCDP(ctx context.Context, tab Tab, method string, params any) (any, error)
}

type Tab interface {
	ID() string
	Navigate(ctx context.Context, url string) error
	URL(ctx context.Context) (string, error)
	Close(ctx context.Context) error
}

type LaunchConfig struct {
	Headless    bool
	UserDataDir string
	ExecPath    string
}
