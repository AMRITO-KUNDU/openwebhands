# AGENTS.md

Instructions for AI coding agents (Codex, Cursor, Copilot, Claude Code, …) working
**on** this repository. If you are an agent that wants to *use* openwebhands to
browse the web, read the tool list it serves (`tools/list`) instead.

## What this repository is

`openwebhands` is a browser for agents, in **Stagehand's shape**, written in Go.
`init`, `act`, `observe`, `extract` and `agent`, with `Action` and `ActResult` in
the same fields Stagehand uses, over absolute XPath selectors. It is a Go library
(`sdk/`) and an MCP server (`plugins/protocol-mcp/`), from one static binary.

## Read these first, in this order

1. `contracts/surface.go` — `Action`, `Snapshot`, `Snapshotter`, `Runner`. This is
   the product's shape; everything else implements one of them.
2. `sdk/stagehand.go` — the five methods and how the plugins are wired.
3. `sdk/match.go` — how an instruction becomes an element without a model.
4. `plugins/mapper-dom/mapper.go` — how a page becomes a list of actions.
5. `plugins/protocol-mcp/plugin.go` — the six tools an agent actually sees.

## The one rule you must not break

**No model in the process.** This product is the hands; the calling agent is the
brain. Nothing under `sdk/`, `plugins/` or `kernel/` may import a model provider,
read an API key, or make a judgement call that only a model could make. Where
Stagehand calls an LLM, this answers deterministically from the page, or returns
`success: false` with a reason. A caller who wants a model injects one with
`WithModel` — that is the only door, and it stays a door, not a wall.

Related: **the agent surface is six tools**. `act`, `observe`, `extract`, `agent`,
`page`, `screenshot`. A seventh tool needs to be argued for, not added — every
tool is prompt the caller pays for on every turn.

And: do not add bot-detection evasion or CAPTCHA defeating. Waits, retries and
re-resolution are in scope; evasion is not.

## Build, test, vet

The workspace root is a `go.work` over eight modules, and the root has no
package. `go build all` works; `go build ./...` and `go vet ./...` find nothing
there.

```bash
go build all                                   # every module
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done
make test                                      # per-module tests
make check                                     # fmt-check + vet + lint + test
make smoke                                     # the MCP loop against fixtures/
```

The browser tests in `sdk/browser_test.go` drive a real Chrome and skip when
none is on PATH, so `make test` is green on a laptop without one. They are the
only proof that the surface works: a snapshot that produces XPaths, and a click
that lands on the element those XPaths name. Run them after touching the mapper,
the actions or the driver.

If the module proxy is unreachable:

```bash
export GOPROXY=direct GOSUMDB=off GOTOOLCHAIN=local
```

## Repository layout

```
contracts/            interfaces and the Action/Snapshot vocabulary. No logic.
kernel/               the plugin interface, the registry, the event bus.
plugins/browser-cdp/  the Chrome driver: launch, attach, tabs, input, frames.
plugins/mapper-dom/   page → []Action, one script, absolute XPaths.
plugins/actions/      one Action → done.
plugins/protocol-mcp/ the six tools, over stdio.
sdk/                  the product: New, Init, Act, Observe, Extract, Agent.
apps/cli/             the binary: config, doctor, init, mcp.
fixtures/             one local page per hard case, driven by the tests.
```

## Adding a capability

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** New directory under `plugins/` with its own `go.mod`, a
   `replace` in `go.work` and in `sdk/go.mod`. Implement `kernel.Plugin`:
   `Name`, `Manifest`, `Init`, `Start`, `Stop`.
3. **Wire it** in `sdk/stagehand.go`, where the registry is built.
4. **Expose it** as an MCP tool only if it belongs on the agent surface — see the
   six-tool rule above.
5. **Test it.** Prefer a test that runs without a browser; use `fixtures/` when
   the behaviour is the page's.

## Conventions

- Go 1.25.5. Format with `gofmt -s`. Lint config: `.golangci.yml` (v2).
- ASCII filenames only.
- An `Action` carries its own XPath; there is no handle registry, and there must
  not be one — a value a caller can store and replay is the whole point.
- Waits are bounded; never add an unbounded `Wait`.
- Comments explain *why*, in plain sentences. The one-line restatement of the
  code above it is noise.
- Commit messages: imperative subject, then what and why. See
  [`CONTRIBUTING.md`](CONTRIBUTING.md).

## Honest state of the project

See the "Status" section of [`README.md`](README.md). The snapshot does not walk
into iframes or shadow roots; `BROWSERBASE` and the CUA/HYBRID agent modes are
refused by name rather than half-implemented. Treat "it builds" as weaker
evidence than usual: the browser tests are the evidence.
