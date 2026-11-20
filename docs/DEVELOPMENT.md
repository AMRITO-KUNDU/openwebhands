# Development Guide

This guide points contributors to the commands and references that match the current source tree. The detailed contribution rules live in [`CONTRIBUTING.md`](../CONTRIBUTING.md); read that before changing code.

## Requirements

- Go 1.25.5 or a compatible Go 1.25 release (the workspace declares 1.25.5).
- Git.
- Python 3.10+ only if you are working on the Python SDK or its tests.
- Chrome or Chromium is needed for live browser tasks, but not for the Go/Python unit tests or the MCP stdio smoke test.

## Set up and build

The public source release is not available yet. These steps assume you already have an authorized checkout; run them from its repository root.

```bash
go build all
go build -o openwebhands ./apps/cli
./openwebhands --version
./openwebhands doctor
./openwebhands doctor --browser
```

`doctor` is the supported setup and diagnostic command. It checks the local config and supported agent clients without writing files unless the user answers `y`; `--yes` is the explicit approval for non-interactive use.

This repository is a Go workspace with multiple modules. Run `go build all` or the Make targets from the repository root; do not use a single-module `go build ./...` command here.

## Test and verify

```bash
make check                         # Build all modules, vet each module, run Go tests
make test-python                   # Run Python SDK unit tests
python3 scripts/mcp-smoke.py ./openwebhands  # Check MCP stdio initialize/tools/list
./openwebhands doctor --browser              # Check browser startup and a disposable blank tab
make task-success                              # Run browser-backed fixture workflows (3 repeats by default)
TASK_ONLY="re-render" WORKFLOW_REPEATS=1 make task-success
WORKFLOW_RESULTS_JSON=/tmp/workflows.json make task-success
```

`task-success.py` uses a real browser against local fixture pages. It starts a new MCP process/tab for each repeat, reports verified completions over all attempts, and separately counts the stale-reference and explicit ambiguity-recovery workflows. The tasks share a tab within each repeat; this harness does not promise a fresh browser-profile cookie store. Set `WORKFLOW_RESULTS_JSON` to save per-attempt status, elapsed time, failure class, and recovery outcome as JSON. `scripts/live-test.py` also reports median and p95 successful CLI click round trips and checks that a simple local click returns within five seconds. These fixture measurements include CLI and local IPC overhead; they are regression checks, not live-site guarantees or a WebVoyager-style benchmark.

The CI workflow runs the Go/Python unit checks, MCP smoke test, a browser preflight, and one repeat of the deterministic local fixture suite on pushes and pull requests to `main`. It does not visit live sites or establish compatibility with a named external harness. Browser-dependent live acceptance and benchmark workflows are manually triggered; see [`.github/workflows/`](../.github/workflows/) and [`RUNBOOK.md`](RUNBOOK.md).

## Repository map

- [`contracts/`](../contracts/) defines the interfaces and shared data types.
- [`kernel/`](../kernel/) contains plugin registration and lifecycle infrastructure.
- [`plugins/`](../plugins/) contains browser, action, protocol, mapping, and observer implementations.
- [`apps/cli/`](../apps/cli/) contains the command-line application.
- [`sdk/`](../sdk/) contains the Go SDK and the Python client under `sdk/python/`.
- [`scripts/`](../scripts/) contains test, benchmark, and helper scripts; [`fixtures/`](../fixtures/) holds local test pages and data.
- [`.github/workflows/`](../.github/workflows/) contains CI, release, and manually triggered live checks.

## Further reading

- [Project principles](CONSTITUTION.md)
- [Plugin architecture and development](PLUGINS.md)
- [API reference](API.md)
- [Deployment guide](DEPLOYMENT.md)
- [Operations runbook](RUNBOOK.md)
- [Contribution and pull-request guidance](../CONTRIBUTING.md)
- [Security reporting](../SECURITY.md)
