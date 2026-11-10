# Contributing to openwebhands

Thanks for wanting to help. This project has a written
[constitution](docs/CONSTITUTION.md) that governs what it is and is not, so the
first thing to read is that — a change that violates it will be declined, however
good it looks.

If you are an AI coding agent, read [`AGENTS.md`](AGENTS.md) instead; it has the
commands and the layout you need.

## Before you start

- **Small fixes** (typos, docs, a clear bug): just open a pull request.
- **New capabilities**: open an issue first. A capability is admitted only if it
  (a) fits behind a `contracts` interface, (b) respects the Articles, and (c) can
  be measured. Getting agreement on the shape before you write it saves everyone
  time.
- **Anything that changes the Constitution**: propose the amendment explicitly, in
  the pull request, with the reasoning.

## The rule that defines this project

**It is a browser *for* agents, not an agent.** The framework owns the *how* —
page state, waits, element resolution, refs, sessions, observation. The caller
owns the *what* and the *why*. Do not add a goal loop, a planner, an `Agent` type,
or anything that decides the next action. A test fails the build if you do
(`contracts/boundary_test.go`).

Two more that are easy to get wrong:

- **Delta-only.** An action returns what *changed*, never the whole page again
  (Article V).
- **Respect access boundaries.** Do not mask browser fingerprints, automate CAPTCHA
  challenges, rotate proxies to evade restrictions, bypass bot protections, or
  continue after an explicit denial. When access control is detected, report it and
  stop; an operator may use only the site's ordinary authorized flow where permitted
  (Article VI).
- **Keep the public project focused.** Enterprise API-key management and proprietary
  commercial services belong in a separate private repository, not in this codebase.

## Setting up

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build all
go build -o openwebhands ./apps/cli
./openwebhands --version
```

The repo is a `go.work` workspace with multiple modules, so `go build ./...` and
`go vet all` behave differently from a single-module project. Use `make check`, or:

```bash
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go test ./...); done
```

You do **not** need a browser for any of that. Live browser work is manual — see
[`docs/RUNBOOK.md`](docs/RUNBOOK.md).

## Adding a capability

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** A new directory under `plugins/` with its own `go.mod`, a
   `replace` in `go.work` and in `apps/cli/go.mod`.
3. **Wire it** in `apps/cli/main.go` (a lifecycle plugin goes into the registry).
4. **Expose it** on every surface it belongs to: `protocol-mcp` (a tool),
   `protocol-socket` (an op), `apps/cli/client.go` (a verb), and `sdk/client.go`.
5. **Document it**: README, `docs/API.md`, the Constitution capability map, and
   `skills/openwebhands/SKILL.md` — a test fails if a command is missing there.
6. **Test it.** Prefer a test that runs without a browser.

## Code style

- Go 1.25.5. `gofmt -s`; lint config in [`.golangci.yml`](.golangci.yml).
- ASCII filenames only.
- Comments explain *why*, and cite the Article they serve where it is relevant.
- Keep a change focused. A pull request that does one thing is reviewed in
  minutes; one that does five sits for a week.

## Commit messages

Imperative subject, then what and why:

```
fix: bound rod's waits so a missing element cannot hang a run

rod waits forever by default, which turns a bug into a hung process. Every page
wait is now capped at 30s (Article VII).
```

Prefix with `feat:`, `fix:`, `docs:`, `test:` or `chore:`. Reference the Article
when the change exists to satisfy one.

## Pull requests

The [template](.github/PULL_REQUEST_TEMPLATE.md) is a checklist against the
Constitution. The most important part is **"How I verified it"** — be specific and
be honest. `go build all` is not verification of browser behaviour; say what you
ran, what you saw, and what you could not check. An honest "I could not test this
against a live page" is far more useful than an implied "it works".

The default build workflow runs the build, per-module vet and Go tests, Python SDK
unit tests, a binary version smoke test, and an MCP stdio initialize/tools-list
handshake; it does not launch a local browser. The separate [manual acceptance
workflow](.github/workflows/acceptance.yml) can drive a configured deployment.

## Reporting bugs

Use the [issue template](.github/ISSUE_TEMPLATE/bug_report.md). Include
`openwebhands version`, your OS, the browser and CDP endpoint, and how you drove it
(CLI / MCP / SDK). For a browser-behaviour problem, the page URL and the exact
commands are the most useful things you can give.

Security problems go through [`SECURITY.md`](SECURITY.md), never a public issue.
