[Current plugin architecture and capability contribution rules](docs/architecture.md)

# Contributing to openwebhands

Thanks for wanting to help. This project has a written rule in
[AGENTS.md](AGENTS.md) that governs what it is and is not, so read that first — a
change that breaks it will be declined, however good it looks.

If you are an AI coding agent, read [`AGENTS.md`](AGENTS.md) instead; it has the
commands and the layout you need.

## Where to start

- **Small fixes** (a typo, a doc, a clear bug): open a pull request.
- **A new capability**: open an issue first. It is admitted only if it (a) fits
  behind a `contracts` interface, (b) can be measured, and (c) earns its place on a
  three-tool surface. Agreeing the shape before writing it saves everyone time.
- **A page that breaks it**: the most useful report there is. Give the URL, the
  command, and what the snapshot printed.

Security problems go through [`SECURITY.md`](SECURITY.md), never a public issue.

## How the repository fits together

```
contracts/            Action, Snapshot, Snapshotter, Runner, Browser, Tab
contracts/            the typed interfaces and capability registry
plugins/browser-cdp/  the Chrome driver: launch, tabs, input, frames
plugins/mapper-dom/   page → []Action in one script, absolute XPaths
sdk/bound_action.go   shared strict bound-action dispatcher
plugins/protocol-mcp/ the three tools, and the instructions they ship with
sdk/                  the product: the API a caller uses
apps/cli/             one binary: mcp, doctor, instructions, version
```

The repository is a `go.work` workspace with nine modules. `go build ./...` and
`go vet all` do not mean what they mean in a single-module project — use the
per-module loop in [Set up your environment](#set-up-your-environment).

## Set up your environment

```bash
git clone https://github.com/AMRITO-KUNDO/openwebhands.git
cd openwebhands
go build all
go build -o openwebhands ./apps/cli
./openwebhands version
./openwebhands doctor      # launches Chrome and reads a real page
```

Per module:

```bash
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go vet ./...); done
for m in $(go work edit -json | jq -r '.Use[].DiskPath'); do (cd "$m" && go test ./...); done
```

The unit tests need no browser. The tests in `sdk/browser_test.go` drive a real
Chrome and skip when there is none on `PATH`; run them after touching the mapper,
the actions or the driver. In a container, set
`OPENWEBHANDS_ARGS="no-sandbox disable-dev-shm-usage"`.

## Before you open a pull request

- `gofmt -s`, `go vet` per module, and the tests for the module you touched.
- **"How I verified it"** in the pull request body, and be specific. `go build all`
  is not verification of browser behaviour: say what you ran, what you saw, and
  what you could not check. "I could not test this against a live page" is far more
  useful than an implied "it works".
- One change, one reason. A pull request that does one thing is reviewed in
  minutes; one that does five sits for a week.

Commit messages are imperative, prefixed with `feat:`, `fix:`, `docs:`, `test:` or
`chore:`, and the body says what and why:

```
fix: read the URL from the document, not the target

Target.getTargetInfo reports nothing for a file:// page, so the tab said "" while
location.href said the real address. A caller uses the URL to decide where it is.
```

## Changing the surface

The surface is not ours to change. Method names, option structs, response fields
and the three tool names follow a published API so that a caller ported to this
package compiles and reads the same JSON. `sdk/models_test.go` compares the bytes;
if it fails, the output changed and that is a breaking change for every caller.

Adding is easier than renaming: a new method that no one else has is a decision,
a renamed field is someone's build breaking.

Three rules that are easy to get wrong:

- **No model in the process.** Nothing in `sdk/`, `plugins/` or `contracts/` may import
  a model provider, read an API key, or make a judgement only a model could make.
  `observe`, `act` and `extract` answer from the page or return `ErrNoMatch` with
  the reason.
- **An action is a value.** It carries its own absolute XPath, so it can be stored,
  logged, sent over a wire and replayed tomorrow. Do not reintroduce a handle
  legacy locator registry only this process can resolve. Agent snapshot IDs, however, are bound to a live document and must reject stale references.
- **Respect access boundaries.** Do not mask browser fingerprints, automate CAPTCHA
  challenges, rotate proxies to evade restrictions, or continue after an explicit
  denial. When access control is detected, report it and stop.

## Stacked pull requests

Not used here. A change lands as one commit on `main`, with the tests that prove
it in the same commit — a stack is a review convenience this project has not
needed, and splitting a change across branches hides which commit made it work.

## Versioning

Semantic versioning, one version for the whole workspace: `sdk.Version` and the
`Makefile` carry it, and a release tag is `v<version>`. A change to a response
field is breaking even when the Go type is unchanged, because the caller reads
JSON.

### Writing a good changelog entry

[CHANGELOG.md](CHANGELOG.md) is read by people deciding whether to upgrade, so
write the consequence, not the diff:

```markdown
### Fixed

- **A response body arrived empty mid-stream.** The body was read when the headers
  arrived; it is now read when `Network.loadingFinished` fires, which is the first
  moment it is complete.
```

Say what a caller will notice. "Refactored the waiter" is not an entry.

## Releases

A tag on `main` builds the binaries and the checksums. `install.sh` and
`install.ps1` fetch `openwebhands-<os>-<arch>` from the release, so the asset names
are part of the interface: do not rename them without changing both scripts.
