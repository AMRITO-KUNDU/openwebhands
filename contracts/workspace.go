package contracts

import (
	"context"
	"strings"
)

// Workspace is one client's isolated slice of the browser: its own tab, its own
// mapper (and therefore its own ref namespace), and its own dispatcher. Two
// clients sharing one daemon never see each other's page, refs or action state.
//
// Isolating only the tab is not enough — the mapper's ref map is shared mutable
// state, so two clients mapping different pages would overwrite each other's
// refs. The whole triple travels together.
type Workspace interface {
	Tab() Tab
	SetTab(Tab)
	Mapper() PageMapper
	Dispatcher() ActionDispatcher
}

// WorkspacePool hands each client its own Workspace, creating one on first use.
type WorkspacePool interface {
	For(clientID string) (Workspace, error)
	Release(clientID string)
}

const tenantWorkspacePrefix = "http-tenant:"

// TenantWorkspaceKey separates authenticated HTTP tenant workspaces from local
// MCP-session workspaces that use the same pool.
func TenantWorkspaceKey(tenantID string) string { return tenantWorkspacePrefix + tenantID }

// IsTenantWorkspaceKey reports whether key was produced for an HTTP tenant.
func IsTenantWorkspaceKey(key string) bool { return strings.HasPrefix(key, tenantWorkspacePrefix) }

// staticWorkspace is a fixed tab/mapper/dispatcher triple, used as the default
// when a client has no identity of its own.
type staticWorkspace struct {
	tab        Tab
	mapper     PageMapper
	dispatcher ActionDispatcher
}

// NewWorkspace bundles an existing tab, mapper and dispatcher as a Workspace.
func NewWorkspace(tab Tab, mapper PageMapper, dispatcher ActionDispatcher) Workspace {
	return &staticWorkspace{tab: tab, mapper: mapper, dispatcher: dispatcher}
}

func (w *staticWorkspace) Tab() Tab                     { return w.tab }
func (w *staticWorkspace) SetTab(t Tab)                 { w.tab = t }
func (w *staticWorkspace) Mapper() PageMapper           { return w.mapper }
func (w *staticWorkspace) Dispatcher() ActionDispatcher { return w.dispatcher }

type clientIDKey struct{}

// WithClientID tags a context with the calling client's identity, so a protocol
// can resolve that client's workspace.
func WithClientID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, clientIDKey{}, id)
}

// ClientID returns the client identity tagged on the context, if any.
func ClientID(ctx context.Context) string {
	id, _ := ctx.Value(clientIDKey{}).(string)
	return id
}
