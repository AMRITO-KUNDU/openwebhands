# Product map for agents

Instructions for AI coding agents (Codex, Cursor, Copilot, Claude Code, …) working
**on** this repository. If you are an agent that wants to *use* openwebhands to
browse the web, read the tool list it serves (`tools/list`) instead.

## What this repository is

`openwebhands` is a browser for agents, with **Stagehand's surface and Stagehand's
responses**, written in Go. The API is the one in
`browserbase/stagehand/packages/sdk-go`: `LaunchLocalBrowser`, `Create`,
`Browser.Context().Pages()`, `Page.Goto`, `Page.Locator`, `Act`, `Observe`,
`Extract`, `Close`, with the same structs and the same JSON. It is a Go library
(`sdk/`) and an MCP server (`plugins/protocol-mcp/`), from one static binary.

## Using a coding agent?

If you want your agent to browse rather than to change this code, you want the MCP
server, not the repository:

```bash
claude mcp add openwebhands -- openwebhands mcp
openwebhands instructions      # the same text the server sends in the handshake
```

Configs for Claude Code, Codex and Cursor are in [integrations/](integrations/),
and [skills/browse/SKILL.md](skills/browse/SKILL.md) is the skill that says when to
reach for a browser at all. That skill and the handshake text are the two places
to change when the tool surface changes.

## Key resources

Read these first, in this order:

1. `contracts/surface.go` — `Action`, `Snapshot`, `Snapshotter`, `Runner`. This is
   the product's shape; everything else implements one of them.
2. `sdk/models.go` — the response structs. Their field order and JSON tags are
   Stagehand's generated models, and `models_test.go` compares the bytes.
3. `sdk/stagehand.go` — `Create`, `Act`, `Observe`, `Extract` and how a call
   becomes a snapshot, a match and a result.
4. `sdk/match.go` and `sdk/engine.go` — how an instruction becomes an element, and
   how its value is taken from the sentence, without a model.
5. `plugins/mapper-dom/mapper.go` — how a page becomes a list of actions.
6. `plugins/protocol-mcp/` — the three tools an agent actually sees (`plugin.go`),
   the tree and the id-based `run` (`snapshot.go`), and the instructions the server
   ships in the MCP handshake (`instructions.go`).

# Contributor rules

## The one rule you must not break

**No model in the process.** This product is the hands; the calling agent is the
brain. Nothing under `sdk/`, `plugins/` or `kernel/` may import a model provider,
read an API key, or make a judgement call that only a model could make. Where
Stagehand calls an LLM, this answers deterministically from the page, or returns
`ErrNoMatch` with a reason. `ModelConfig` exists in the option structs for
compatibility and is never read — it stays inert, and it must not quietly start
being used.

Related: **the response shapes are not ours to change.** `ActResult`,
`ObserveResult`, `ExtractResult`, `Action` and the metadata structs are Stagehand's
generated models. A field renamed here is a caller's code broken there. If a shape
must change, change it because theirs did.

And: **the agent surface is three tools** — `snapshot`, `run`, `screenshot`, which
is Stagehand's facade exactly. A fourth needs to be argued for, not added: every tool
is prompt the caller pays for on every turn, and `run` already covers both the small
surface and the escape hatch.

`run` has two modes: `actions` by snapshot id (always allowed) and `code`, a
script behind the `allow_code` policy. Code mode runs inside the page — DOM events,
no navigation — so it is an escape hatch, not a second driver.

`snapshot` and `run` are Stagehand's own agent surface, and their output is
asserted as text (`sdk/snapshot_tree_test.go`): the tree lines, the indentation,
the bracketed ids, and the error strings an agent recovers from. Do not reformat
that output.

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
only proof that the surface works: a snapshot that produces XPaths, a `Locator`
that clicks the element those XPaths name, and a result whose JSON is Stagehand's.
Run them after touching the mapper, the actions or the driver.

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
plugins/protocol-mcp/ the three tools, and the instructions they ship with.
sdk/                  the product: Stagehand's surface, in Go.
apps/cli/             the binary: mcp, doctor, instructions, version.
apps/demo/            go run ./apps/demo, the two-minute demo.
integrations/         configs for Claude Code, Codex, Cursor.
fixtures/             one local page per hard case, driven by the tests.
```

## Adding a capability

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** New directory under `plugins/` with its own `go.mod`, a
   `replace` in `go.work` and in `sdk/go.mod`. Implement `kernel.Plugin`:
   `Name`, `Manifest`, `Init`, `Start`, `Stop`.
3. **Wire it** in `sdk/browser.go`, where the registry is built.
4. **Expose it** as an MCP tool only if it belongs on the agent surface — see the
   six-tool rule above.
5. **Test it.** Prefer a test that runs without a browser; use `fixtures/` when
   the behaviour is the page's.

## Conventions

- Go 1.25.5. Format with `gofmt -s`. Lint config: `.golangci.yml` (v2).
- ASCII filenames only.
- An `Action` carries its own XPath; there is no handle registry, and there must
  not be one — a value a caller can store and replay is the whole point.
- JSON is snake_case on the wire, as Stagehand's is (`action_description`,
  `input_tokens`, `wait_until`). Do not "fix" it to camelCase.
- Waits are bounded; never add an unbounded `Wait`.
- Comments explain *why*, in plain sentences. The one-line restatement of the
  code above it is noise.
- Commit messages: imperative subject, then what and why. See
  [`CONTRIBUTING.md`](CONTRIBUTING.md).

## Honest state of the project

See the "Status" section of [`README.md`](README.md). The snapshot does not walk
into iframes or shadow roots; the cloud factories, batches, WebMCP and the
extension transport do not exist, and unsupported launch options are refused by
name rather than ignored. Treat "it builds" as weaker evidence than usual: the
browser tests are the evidence.
