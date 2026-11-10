<div align="center">

<img src="assets/logo.png" alt="OpenWebHands branching mark in a square orange tile" width="76" height="76">

# OpenWebHands

**Coming soon — private pre-release development preview.**

A self-hosted browser I/O layer is being built for agent harnesses you already use. The public source release and verified setup guides are planned; no launch date has been announced.

[How it works](#how-it-works) · [Integration direction](#integration-direction) · [Local development](#local-development) · [Documentation](#documentation)

**Self-hosted by design · Apache-2.0 license file · not publicly released yet**

<img src="assets/demo.gif" alt="Animated summary of the six-step OpenWebHands CLI demo: open and observe a page, act by visible name, review the page delta, compare context cost, and inspect the local session" width="86%">

</div>

---

## What OpenWebHands is being built to do

OpenWebHands is intended to provide browser I/O between an external agent harness and Chrome or Chromium running in an environment you control. The harness keeps the model, policies, goal, and decision loop; OpenWebHands handles browser observation and the actions the harness requests.

The product is not a hosted browser service or an autonomous agent. The diagrams and examples in this repository describe a pre-release design and are not a supported public installation guide. Enterprise API-key management and proprietary commercial services are maintained separately in a private repository and are outside this project.

## How it works

1. **Observe.** Return a structured description of page controls, accessible names, roles, and states.
2. **Act.** Carry out an action the harness explicitly requests. Ambiguous targets are not guessed.
3. **Review.** Return page-state changes for the harness to evaluate before it chooses what to do next.

## Integration direction

The project is being designed around a small MCP-facing boundary, alongside source-level CLI, Go SDK, and Python client surfaces. That should let a compatible harness use the browser layer without adding its own model or decision loop.

OpenClaw and Claude Code are planned integration targets, not verified or supported releases. Their setup guides will be published after the connection paths are tested against a release. See [Integration architecture](docs/INTEGRATIONS.md) for the intended boundary and current status, and [Plugin boundaries](docs/PLUGINS.md) for the separate, compile-time Go extension model.

## Local development

These commands are for an authorized source checkout, not a published binary install. Go 1.25.5 is required.

```bash
go build -o ./openwebhands ./apps/cli
./openwebhands --version
./openwebhands doctor
./openwebhands doctor --browser
python3 scripts/mcp-smoke.py ./openwebhands
```

`doctor` validates the selected configuration. `doctor --browser` launches (or attaches to) the configured browser, opens and closes a disposable `about:blank` tab, and does not visit a live site. The MCP smoke test checks stdio initialization and tool listing; it does not require Chrome. `make check` runs the Go workspace build, vet, and tests. Browser-backed fixture testing uses local pages and requires Chromium:

```bash
make check
make task-success
```

Interfaces may change before the public release. Validate your own workflows; do not rely on this preview in production.

## Documentation

Project policies and developer/design references for the pre-release source, not public product setup instructions:

- [Governance](GOVERNANCE.md)
- [Accessibility and barrier reporting](ACCESSIBILITY.md)
- [Contributing](CONTRIBUTING.md)
- [Security reporting](SECURITY.md)
- [Integration architecture and target clients](docs/INTEGRATIONS.md)
- [Plugin boundaries and lifecycle](docs/PLUGINS.md)
- [Harness contract](docs/HARNESS.md)
- [API reference](docs/API.md)
- [Deployment design](docs/DEPLOYMENT.md)
- [Operations runbook](docs/RUNBOOK.md)
- [Development and testing](docs/DEVELOPMENT.md)

## Project status and license

The repository is not publicly released. The source release is planned, but timing and compatibility guarantees have not been announced. The repository contains an Apache-2.0 license file; public source availability will be announced separately.
