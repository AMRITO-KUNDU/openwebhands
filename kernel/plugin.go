package kernel

import (
	"context"

	"openwebhands/contracts"
)

// Plugin is one capability of the browser, in the only shape the registry knows:
// a name, a manifest, and a lifecycle.
//
// Everything the product does is a plugin behind a contracts interface — the
// page snapshot, the action runner, the MCP transport — so adding a capability
// means adding a module and registering it, never editing a switch.
type Plugin interface {
	Name() string
	Manifest() contracts.Manifest
	Init(ctx context.Context, deps Dependencies) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Dependencies is a shared wiring container for trusted in-process plugins.
// It is not a sandbox or per-plugin permission boundary; expose only the
// narrow contracts needed by each implementation.
type Dependencies struct {
	Browser     contracts.Browser
	Tab         contracts.Tab
	Snapshotter contracts.Snapshotter
	Runner      contracts.Runner
	Bus         contracts.EventBus
}
