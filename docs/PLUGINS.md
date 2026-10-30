# Plugin and extension boundaries

> **Pre-release:** the `plugins/` directory is a set of Go packages compiled into the OpenWebHands binary. It is not a runtime plugin marketplace, dynamic loader, or sandbox. The public plugin API is not yet stable.

## Two different kinds of integration

An external agent harness uses a supported interface such as MCP; it does **not** need to be compiled into OpenWebHands. See [Integration architecture](INTEGRATIONS.md).

The Go packages under `plugins/` are internal implementation modules. They implement contracts from `contracts/` or participate in the lifecycle managed by `kernel/`. They run in the same process and with the same operating-system permissions as the binary.

## Current extension points

| Concern | Contract or boundary | Current composition |
|---|---|---|
| Browser | `contracts.Browser` and related tab interfaces | `plugins/browser-cdp` is wired into the CLI and Go SDK. |
| Page mapping | `contracts.PageMapper` | `plugins/mapper-zerodom` is composed with the browser. |
| Actions | `contracts.ActionDispatcher` | `plugins/dispatcher-default` imports the current `action-*` packages directly. These packages are not independently discovered or loaded by `kernel.Registry`. |
| Process lifecycle | `kernel.Plugin` | Observers, session state, and transports are registered in `apps/cli/main.go`. |
| Harness connection | MCP, CLI, Go SDK, Python client | External clients connect through these surfaces; they are separate from the internal Go plugin lifecycle. |

Adding a module does not make it available automatically. A maintainer must compile it into the application and wire it into the appropriate composition point.

## Lifecycle plugins

A lifecycle plugin implements `kernel.Plugin`:

```go
type Plugin interface {
    Name() string
    Manifest() contracts.Manifest
    Init(ctx context.Context, deps kernel.Dependencies) error
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
}
```

`kernel.Registry` validates each plugin's non-empty name, matching manifest name, non-empty manifest version, and unique registration before starting any plugin. `Start` runs in registration order; `Stop` runs in reverse order. A plugin selected later from already-compiled code can be added with `Registry.Add`; this does not load source files or binaries dynamically. The manifest's other fields are descriptive today; the runtime does not resolve `Requires` or load packages from a manifest.

Implement `Init` for dependency wiring and validation, `Start` for resources that need a running process, and `Stop` for cleanup. Keep `Stop` safe to call after partial startup, and return errors with enough context to identify the plugin without exposing secrets.

## Adding or replacing an internal module

1. Identify the narrow interface in `contracts/` that the module should implement. Avoid importing another concrete plugin package unless the dependency is intentional.
2. Add a Go package under `plugins/` with its own `go.mod` if it needs a module boundary.
3. Add the module to `go.work`. If the CLI imports it, add a `require` and local `replace` in `apps/cli/go.mod`.
4. Wire the implementation at the relevant composition point in `apps/cli/main.go`, `sdk/`, or a protocol adapter. For an action package, account for the current direct imports in `plugins/dispatcher-default`.
5. Keep the manifest name identical to `Name()` and provide a version. Declare capabilities in `Provides`/`Requires` for documentation; these fields do not currently trigger automatic loading or dependency injection.
6. Add module-level tests and a representative offline test for the public behavior. Update the relevant protocol/SDK and docs if a caller can observe the change.

The workspace has no root Go package. From the repository root, run:

```bash
go build all
```

For tests or vet, run each workspace module separately, or use the repository's `make check` target.

## Security and compatibility

A compiled Go plugin is trusted application code: it can access the process's browser session, filesystem, network, and credentials available to the process. There is no plugin sandbox or per-plugin privilege boundary. Do not load untrusted code as a plugin.

For third-party harnesses, prefer the external MCP boundary instead of adding client-specific logic to the browser core. Before publishing a stable plugin SDK, define supported interfaces, compatibility policy, a clean local test path, and a small tested integration matrix. Until then, assume interfaces can change and label unverified clients as planned rather than supported.
