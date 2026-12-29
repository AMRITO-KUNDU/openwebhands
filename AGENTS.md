# OpenWebHands contributor and agent instructions

OpenWebHands is a native browser harness. The calling agent is the model; this
process is the deterministic browser engine. It remains one Go binary with an
installed Chromium-family browser.

Read [architecture](docs/architecture.md), [CLI reference](docs/cli.md),
[security](SECURITY.md) and [contributing](CONTRIBUTING.md) before changing it.

## Source map

- `contracts/`: typed browser, tab, actions, perception, visual and capability registry.
- `sdk/engine_plugins.go`: composition root and replaceable engine components.
- `plugins/actions-native/`: one action provider shared by MCP, HTTP/CLI and SDK.
- `sdk/bound_action.go`: strict locator adapter to the provider.
- `plugins/browser-cdp/`: native Chromium driver, stable AX refs and registered providers.
- `plugins/mapper-dom/`: perception provider for legacy structured views and live agent tree.
- `plugins/visual/`: capture and comparison.
- `plugins/protocol-{http,mcp}/`: transport adapters, no duplicate action implementations.
- `apps/cli/`: native CLI and authenticated local persistent daemon.
- `fixtures/`, `benchmarks/ab-runtime/`, `scripts/`: real browser tests and benchmarks.

No model providers, API keys or paid services are needed. No detection evasion
or CAPTCHA bypass. No new transport-specific browser engines. Snapshot refs bind
to a live document, backend node and semantic context. Fail if stale. Legacy
explicit selectors remain supported where already part of the SDK contract.
Never claim an action succeeded without verifying the required state.

Keep the three MCP tools (snapshot, run, screenshot), with stable response wire
contracts. Command families are compiled providers: add a capability through
contracts plus one implementation, not a new action path per transport.

Use Go 1.25.5, `gofmt -s`, bounded timeouts and explicit errors. Test the actual CLI
and browser. Use the workspace's module list rather than root `go test ./...`:

```sh
go build all
make test-unit
make test-browser
make test-http
make smoke
make vet
```

The pinned agent-browser comparison uses a public standard GitHub Actions
runner and preserves raw command inputs/outputs. It is not a complete feature
inventory or universal speed leaderboard. Retain measured evidence and report
unverified functionality separately.
