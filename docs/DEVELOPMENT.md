# Development Guide

This guide points contributors to the commands and references that match the current source tree. The detailed contribution rules live in [`CONTRIBUTING.md`](../CONTRIBUTING.md); read that before changing code.

## Requirements

- Go 1.25.5 or a compatible Go 1.25 release (the workspace declares 1.25.5).
- Git.
- Python 3.10+ only if you are working on the Python SDK or its tests.
- Chrome or Chromium is needed for live browser tasks, but not for the Go/Python unit tests or the MCP stdio smoke test.

## Set up and build

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build all
go build -o openwebhands ./apps/cli
./openwebhands --version
```

This repository is a Go workspace with multiple modules. Run `go build all` or the Make targets from the repository root; do not use a single-module `go build ./...` command here.

## Test and verify

```bash
make check                         # Build all modules, vet each module, run Go tests
make test-python                   # Run Python SDK unit tests
python3 scripts/mcp-smoke.py ./openwebhands  # Check MCP stdio initialize/tools/list
```

The CI workflow runs these checks on pushes and pull requests to `master`. They do not launch Chrome or visit live sites. Browser-dependent acceptance and benchmark workflows are manually triggered; see [`.github/workflows/`](../.github/workflows/) and [`RUNBOOK.md`](RUNBOOK.md).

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
