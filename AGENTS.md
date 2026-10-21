# AGENTS.md

Instructions for AI coding agents (Codex, Cursor, Copilot, Claude Code, …) working
**on** this repository. If you are an agent that wants to *use* agentbrowser to
browse the web, read [`skills/agentbrowser/SKILL.md`](skills/agentbrowser/SKILL.md)
instead.

## What this repository is

`agentbrowser` is a **browser for AI agents** — a single, self-hostable Go binary
that gives an agent a real browser over MCP, a CLI + daemon, an HTTP transport and
an embeddable Go SDK. The framework carries the hard parts (page state, waits,
element resolution, stable refs, sessions, observation); the **control loop
belongs to the caller**.

## Read these first, in this order

1. [`docs/CONSTITUTION.md`](docs/CONSTITUTION.md) — the standing law. Features are
   judged against it.
2. [`docs/DESIGN.md`](docs/DESIGN.md) — the design and the token model.
3. [`docs/PRINCIPLES-AUDIT.md`](docs/PRINCIPLES-AUDIT.md) — how the code currently
   measures against the principles, including the gaps.
4. [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) and
   [`docs/PLUGINS.md`](docs/PLUGINS.md) — the module map.

## The one rule you must not break

**Article XIII: a browser *for* agents, not an agent.** Do not add an `Agent`,
`Task`, `Result`, planner, goal-loop or autonomous task runner. A test
(`contracts/boundary_test.go`) fails the build if one appears. If a change needs
to decide the *next* action, it does not belong here.

Related, from Article VI: do not add bot-detection evasion or CAPTCHA defeating.
Resilience (waits, retries, re-resolution) is in scope; evasion is not.

## Build, test, vet

The workspace root is a `go.work` over ~17 modules. Two things behave differently
from a normal single-module repo:

```bash
# Build everything (this works)
go build all

# `go build ./...` and `go vet all` FAIL at the workspace root. Vet per module:
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done

# Tests, per module (there is no root package):
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go test ./...); done

# Build the binary and smoke-test the MCP surface
go build -ldflags "-X main.Version=dev" -o agentbrowser ./apps/cli
./agentbrowser --version
printf '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}\n{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}\n' | ./agentbrowser
```

`make help` lists the wrapped targets. `make check` runs the whole gate.

If the module proxy is unreachable, set:

```bash
export GOPROXY=direct GOSUMDB=off GOTOOLCHAIN=local
```

A browser is only needed for live end-to-end work; everything above runs without
one. For the live test:

```bash
go build -o agentbrowser ./apps/cli
python3 scripts/live-test.py          # brings up Chrome + the daemon, 17 checks
```

It found three bugs the compiler could not, so run it after touching the browser
plugin. See [`docs/RUNBOOK.md`](docs/RUNBOOK.md) for the manual version.

## Repository layout

```
contracts/     interfaces only — Browser, Tab, PageMapper, ActionDispatcher,
               Observer, SessionStore, EventBus, LLM, Workspace. No logic.
kernel/        the plugin interface, the dependency set, the event bus, the
               registry that runs every plugin's lifecycle.
plugins/       one directory per capability:
  browser-lightpanda/   the rod/CDP browser, events, frames, emulation
  mapper-zerodom/       page → elements with stable refs; snapshot, read, find
  action-*/             click, fill, form, navigate, wait, auth
  dispatcher-default/   binds actions to a mapper; adds the delta
  observer-*/           events, metrics, network
  session-state/        cookies + storage
  protocol-*/           mcp (stdio), http (Streamable), socket (CLI daemon), stdio
apps/cli/      the binary: config, wiring, CLI verbs, recipes
sdk/           the embeddable Go library (package agentbrowser)
docs/          the constitution, design, API, runbook, audits
skills/        the agent-facing skill
recipes/       replayable workflows; fixtures/ a local test page
```

## Adding a capability

A capability is a module behind a `contracts` interface. The checklist:

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** New directory under `plugins/` with its own `go.mod`, plus
   a `replace` in `go.work` and in `apps/cli/go.mod`. Implement the interface.
3. **Wire it** in `apps/cli/main.go` (a lifecycle plugin goes into
   `kernel.NewRegistry(...)` or `reg.Add(...)`).
4. **Expose it on every surface**: `plugins/protocol-mcp` (a `browser_*` tool),
   `plugins/protocol-socket` (an op), `apps/cli/client.go` (a verb), and the SDK
   in `sdk/client.go` if it is user-facing.
5. **Document it**: README tool list, `docs/API.md`, the Constitution capability
   map, and **`skills/agentbrowser/SKILL.md`** (a test fails if a command is
   missing there).
6. **Test it.** Prefer a test that runs without a browser.

## Conventions

- Go 1.25.5. Format with `gofmt -s`. Lint config: `.golangci.yml`.
- ASCII filenames only.
- `go.work` comments use `//`, not `#`.
- Actions return a **delta** (what changed), never the whole page again.
- Waits are bounded; never add an unbounded `Wait`.
- Comments explain *why*, and cite the Article they serve where it is relevant.
- Commit messages: imperative subject, then what and why. See
  [`CONTRIBUTING.md`](CONTRIBUTING.md).

## Honest state of the project

The browser-level work (deep locators, the event layer, frame targeting,
emulation) is compile-verified and unit-tested but has **not** been run against a
live page recently. Treat "it builds" as weaker evidence than usual here, and see
[`docs/PRINCIPLES-AUDIT.md`](docs/PRINCIPLES-AUDIT.md) for the open gaps.
