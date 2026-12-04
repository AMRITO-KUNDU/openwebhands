# AGENTS.md

Instructions for AI coding agents (Codex, Cursor, Copilot, Claude Code, …) working
**on** this repository. If you are an agent that wants to *use* openwebhands to
browse the web, read the tool list it serves (`tools/list`)
instead.

## What this repository is

`openwebhands` is a **browser for AI agents** — a single, self-hostable Go binary
that gives an agent a real browser over MCP, a CLI + daemon, an HTTP transport and
an embeddable Go SDK. The framework carries the hard parts (page state, waits,
element resolution, stable refs, sessions, observation); the **control loop
belongs to the caller**.

## Read these first, in this order

1. `contracts/` — the interfaces. They are the product's shape; everything else is
   an implementation of one of them.
2. `plugins/mapper-zerodom/` — how a page becomes something an agent can act on.
   Start at `look.go`.
3. `plugins/protocol-mcp/tools_*.go` — the surface an agent actually sees.
4. `apps/cli/config.go` — the handful of things a person can change.

## The one rule you must not break

**Article XIII: a browser *for* agents, not an agent.** Do not add an `Agent`,
`Task`, `Result`, planner, goal-loop or autonomous task runner. A test
(`contracts/boundary_test.go`) fails the build if one appears. If a change needs
to decide the *next* action, it does not belong here.

Related, from Article VI: do not add bot-detection evasion or CAPTCHA defeating.
Resilience (waits, retries, re-resolution) is in scope; evasion is not.

## Build, test, vet

The workspace root is a `go.work` over 24 modules. Two things behave differently
from a normal single-module repo:

```bash
# Build everything (this works)
go build all

# `go build ./...` and `go vet all` FAIL at the workspace root. Vet per module:
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done

# Tests, per module (there is no root package):
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go test ./...); done

# Build the binary and smoke-test the MCP surface
go build -ldflags "-X main.Version=dev" -o openwebhands ./apps/cli
./openwebhands --version
python3 scripts/mcp-smoke.py ./openwebhands
```

`make help` lists the wrapped targets. `make check` runs the whole gate.

If the module proxy is unreachable, set:

```bash
export GOPROXY=direct GOSUMDB=off GOTOOLCHAIN=local
```

A browser is only needed for live end-to-end work; everything above runs without
one. For the live test:

```bash
go build -o openwebhands ./apps/cli
python3 scripts/mcp-smoke.py ./openwebhands  # stdio MCP smoke test
```

It found three bugs the compiler could not, so run it after touching the browser
plugin. Run `make task-success` for the manual version.

## Repository layout

```
contracts/     interfaces only — Browser, Tab, PageMapper, ActionDispatcher,
               Observer, SessionStore, EventBus, LLM, Workspace. No logic.
kernel/        the plugin interface, the dependency set, the event bus, the
               registry that runs every plugin's lifecycle.
plugins/       one directory per capability:
  browser-cdp/   the rod/CDP browser, events, frames, emulation
  mapper-zerodom/       page → elements with stable refs; snapshot, read, find
  action-*/             click, fill, form, navigate, auth
  dispatcher-default/   binds actions to a mapper; adds the delta
  observer-*/           events and network
  session-state/        cookies + storage
  protocol-mcp/         the tool surface (stdio MCP)
apps/cli/      the binary: config, wiring, and the four things it does
extension/     the Chromium extension that drives the open browser
fixtures/      a local test page per hard case
```

## Adding a capability

A capability is a module behind a `contracts` interface. The checklist:

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** New directory under `plugins/` with its own `go.mod`, plus
   a `replace` in `go.work` and in `apps/cli/go.mod`. Implement the interface.
3. **Wire it** in `apps/cli/main.go` (a lifecycle plugin goes into
   `kernel.NewRegistry(...)` or `reg.Add(...)`).
4. **Expose it** as a `browser_*` tool in `plugins/protocol-mcp`, in the group it
   belongs to.
5. **Document it** in the tool description the model reads — that is the whole
   documentation surface now.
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
the "Project status" section of [`README.md`](README.md) for the open gaps.
