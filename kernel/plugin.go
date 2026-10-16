package kernel

import (
	"context"
	"agentbrowser/contracts"
)

type Plugin interface {
	Name() string
	Manifest() contracts.Manifest
	Init(ctx context.Context, deps Dependencies) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Dependencies is the dependency-injection surface handed to every plugin at
// Init. Add a capability here and any plugin can consume it.
type Dependencies struct {
	Browser    contracts.Browser
	Mapper     contracts.PageMapper
	Dispatcher contracts.ActionDispatcher
	LLM        contracts.LLM
	Bus        contracts.EventBus
	Tab        contracts.Tab
	Session    contracts.SessionStore
	Observer   contracts.Observer
	// Workspaces hands each client its own isolated tab/mapper/dispatcher.
	Workspaces contracts.WorkspacePool
}
