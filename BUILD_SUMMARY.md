# agentbrowser — Build Summary

This document describes how the project is built and what each module does. It
reflects the state of the code in this repository, not an aspirational target.

## Modules

`agentbrowser` is a Go workspace (`go.work`) of small modules:

| Module | Purpose |
|--------|---------|
| `apps/cli` | Entry point: loads config, wires plugins, serves MCP over stdio |
| `contracts` | Pure interfaces (`Browser`, `Tab`, `PageMapper`, `ActionDispatcher`, `LLM`, `Agent`, `EventBus`, `Manifest`) |
| `kernel` | Plugin interface (`Plugin`, `Dependencies`) and the in-process event bus |
| `plugins/browser-lightpanda` | Browser backend: go-rod talking to a CDP endpoint (Lightpanda by default) |
| `plugins/mapper-zerodom` | Page mapper: PinchTab `/snapshot` with a go-rod DOM fallback; ZeroDOM interactive filtering |
| `plugins/action-fill`, `action-click`, `action-navigate`, `action-wait` | Action implementations |
| `plugins/protocol-mcp` | MCP server (mark3labs/mcp-go), exposes 4 tools |
| `plugins/protocol-stdio` | stdio protocol fallback |
| `plugins/observer-network` | Subscribes to bus events and records activity |

## Build

Requires Go 1.25.5 or newer (the `mark3labs/mcp-go` dependency requires it).

```bash
# from the repository root
go build all                      # build every module
go build -o agentbrowser ./apps/cli
./agentbrowser --version
```

`go build ./...` from the workspace root does not work because the root is not
itself a module; use `go build all`, `go build ./apps/cli`, or build inside a
module directory.

## Dependencies

- `github.com/go-rod/rod` — Chrome DevTools Protocol driver
- `github.com/mark3labs/mcp-go` — MCP server implementation

The browser backend connects to a CDP endpoint (default `ws://127.0.0.1:9222`).
Run `scripts/setup-lightpanda.sh` once to fetch and start Lightpanda, or point
`CDP_URL` at any Chrome/Chromium instance.

## MCP tools

`browser_map`, `browser_fill`, `browser_click`, `browser_navigate`.

## Python SDK

`sdk/python/agentbrowser` provides a dependency-free `BrowserClient` that drives
the binary over MCP stdio. Install with `pip install -e ./sdk/python`.

## Verification performed

- `go build all` succeeds.
- `go vet ./...` passes for every workspace module.
- `./agentbrowser --version` prints the version.
- `from agentbrowser import BrowserClient` imports cleanly.
