# Contributing to openwebhands

Thanks for wanting to help. This project has a written
rule in [AGENTS.md](AGENTS.md) that governs what it is and is not, so the
first thing to read is that — a change that violates it will be declined, however
good it looks.

If you are an AI coding agent, read [`AGENTS.md`](AGENTS.md) instead; it has the
commands and the layout you need.

## Before you start

- **Small fixes** (typos, docs, a clear bug): just open a pull request.
- **New capabilities**: open an issue first. A capability is admitted only if it
  (a) fits behind a `contracts` interface, (b) can be measured, and (c) earns its
  place on a seven-tool surface. Getting agreement on the shape before you write it
  saves everyone time.

## The rule that defines this project

**No model in the process.** This is the hands; the caller is the brain. Nothing
in `sdk/`, `plugins/` or `kernel/` may import a model provider, read an API key,
or make a judgement only a model could make. Stagehand calls an LLM in `observe`,
`extract` and `agent`; here those answer deterministically from the page, or
return `success: false` with the reason. A caller who wants a model injects one
with `WithModel` — one door, and it stays a door.

Two more that are easy to get wrong:

- **An action is a value.** It carries its own absolute XPath, so it can be
  stored, logged, sent over a wire and replayed tomorrow. Do not reintroduce a
  handle registry that only this process can resolve.
- **The response shapes are Stagehand's.** `{data, metadata}`, `action_description`,
  `input_tokens`, snake_case throughout. `sdk/models_test.go` compares the bytes;
  if it fails, the output changed and that is a breaking change for every caller.
- **Respect access boundaries.** Do not mask browser fingerprints, automate CAPTCHA
  challenges, rotate proxies to evade restrictions, bypass bot protections, or
  continue after an explicit denial. When access control is detected, report it and
  stop; an operator may use only the site's ordinary authorized flow where permitted.
- **Keep the public project focused.** Enterprise API-key management and proprietary
  commercial services belong in a separate private repository, not in this codebase.

## Setting up

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build all
go build -o openwebhands ./apps/cli
./openwebhands --version
./openwebhands doctor      # launches Chrome and reads a real page
```

The repo is a `go.work` workspace with multiple modules, so `go build ./...` and
`go vet all` behave differently from a single-module project. Use `make check`, or:

```bash
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go test ./...); done
```

The unit tests need no browser. The tests in `sdk/browser_test.go` drive a real
Chrome and skip when there is none on PATH; run them with `make test-browser`
after touching the mapper, the actions or the driver.

## Adding a capability

1. **Contract first.** Add or extend the interface in `contracts/`. Keep it small.
2. **A plugin module.** A new directory under `plugins/` with its own `go.mod`, a
   `replace` in `go.work` and in `sdk/go.mod`. Implement `kernel.Plugin`.
3. **Wire it** in `sdk/browser.go`, where the registry is built.
4. **Expose it** as an MCP tool only if it belongs on the agent surface — seven
   tools is the budget, and every one is prompt the caller pays for.
5. **Test it.** Prefer a test that runs without a browser.

## Code style

- Go 1.25.5. `gofmt -s`; lint config in [`.golangci.yml`](.golangci.yml).
- ASCII filenames only.
- Comments explain *why*. No model goes in the process — see `AGENTS.md`.
- Keep a change focused. A pull request that does one thing is reviewed in
  minutes; one that does five sits for a week.

## Commit messages

Imperative subject, then what and why:

```
fix: read the URL from the document, not the target

Target.getTargetInfo reports nothing for a file:// page, so the tab said "" while
location.href said the real address. A caller uses the URL to decide where it is.
```

Prefix with `feat:`, `fix:`, `docs:`, `test:` or `chore:`.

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
