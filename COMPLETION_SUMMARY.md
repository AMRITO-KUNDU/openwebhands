# agentbrowser — Project Status

## Overview

`agentbrowser` is an MCP-native browser automation framework for AI agents. It
exposes four MCP tools over stdio — `browser_map`, `browser_fill`,
`browser_click`, `browser_navigate` — and drives a browser through the Chrome
DevTools Protocol via go-rod. Its distinguishing idea is token efficiency: rather
than dumping the DOM or sending screenshots, `browser_map` returns a compact,
numbered list of only the interactive elements.

## Status

The Go workspace builds cleanly and all modules pass `go vet`. The Python SDK
imports and speaks MCP over stdio. What has **not** been verified in this
repository is end-to-end behaviour against a live browser: that requires a
running CDP endpoint (Lightpanda or Chrome) and has not been exercised here.

## Repository layout

```
agentbrowser/
├── apps/cli/                 # entry point + dispatcher
├── contracts/                # interfaces
├── kernel/                   # plugin interface + event bus
├── plugins/
│   ├── browser-lightpanda/   # browser backend (go-rod over CDP)
│   ├── mapper-zerodom/       # page mapper (PinchTab + rod fallback)
│   ├── action-fill|click|navigate|wait/
│   ├── observer-network/
│   ├── protocol-mcp/         # MCP server
│   └── protocol-stdio/
├── sdk/python/agentbrowser/  # BrowserClient
├── docs/                     # architecture, API, development, plugins, production
├── examples/, benchmarks/, scripts/
├── config.yaml               # example configuration
├── Dockerfile
├── Makefile
└── go.work
```

## What works

- `go build all` — all modules compile.
- `go vet ./...` — clean for every workspace module.
- `agentbrowser --version` — prints the version.
- `from agentbrowser import BrowserClient` — imports cleanly.
- `config.yaml` is read by the binary (flat keys; environment variables override).

## Known limitations

- **PinchTab integration** is implemented but optional: the mapper calls
  PinchTab's `/snapshot` endpoint and falls back to a go-rod DOM walk when
  PinchTab is not reachable.
- **Single tab.** The browser plugin tracks one tab; `Tabs()` returns it.
- **`SendCDP`** returns an explicit "not implemented" error rather than silently
  returning `nil`; use the high-level API.
- **No automated tests.** The Makefile defines test targets, but the repository
  does not yet contain Go or Python test files.
- **End-to-end browser runs are unverified** in this repository (no CDP endpoint
  available here).

## Configuration

See `config.yaml` and the environment-variable table in `README.md`. Precedence:
built-in defaults < config file < environment variables.

## License

MIT.
