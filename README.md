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

## Quick Install (Pre-built Binaries)

Install the pre-built binary for your platform in one command (no Go toolchain or compilers needed):

**macOS / Linux:**
```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
```

**Windows (PowerShell):**
```powershell
irm https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.ps1 | iex
```

*Pre-built binaries are published for Linux (amd64/arm64), macOS (Apple Silicon/Intel), and Windows (amd64).*

---

## Check setup with `doctor`

Run the local setup check to validate the OpenWebHands configuration and inspect supported agent clients:

```bash
openwebhands doctor
```

The doctor is read-only until it shows the exact local config files it would change and asks for a `y` or `n`. Answer `y` to add or refresh the OpenWebHands MCP entry; existing client configs are backed up before they are updated. For scripts, `openwebhands doctor --yes` explicitly approves those listed edits. Use `--client cursor` (or another supported client ID) to check one client, `--browser` to open and close a disposable `about:blank` tab, and `--print` to show a paste-ready MCP snippet without writing files. The former `openwebhands connect` command remains as a deprecated alias for `doctor`.

---

## Token Efficiency: Evidence over Claims

Unlike traditional browser wrappers that dump the full raw DOM or entire accessibility tree on every turn, OpenWebHands returns **deltas only** and pruned interactive accessibility trees.

End-to-end benchmark comparison (exact `cl100k_base` tokens across multi-step checkout, login, mutation, and multilingual forms):

| Metric | OpenWebHands | Playwright MCP (Full Tree) | Raw CDP (DOM outerHTML) | OpenWebHands Advantage |
| :--- | :---: | :---: | :---: | :---: |
| **Total Benchmark Tokens** | **482** | 1,226 | 4,081 | **60.7% cheaper** (PW) / **88.2% cheaper** (CDP) |
| **Multi-Step Checkout Form** | **86** | 376 | 1,792 | **77.1% cheaper** (PW) / **95.2% cheaper** (CDP) |
| **Mutation Step (Place Order)** | **1** | 72 | 450 | **98.6% cheaper** |
| **Dynamic Re-render (Shuffle)** | **1** | 85 | 292 | **98.8% cheaper** |

See full methodology and per-turn logs in [Token Efficiency Benchmark Report](docs/TOKEN_EFFICIENCY_BENCHMARK.md).

---

## Everyday Browser Integration (OpenCode Browse Inspired)

Instead of running an isolated sandbox where you must re-authenticate, OpenWebHands can attach directly to your daily browser (Chrome, Brave, Edge, Arc) to leverage your existing logins, cookies, and extensions:

```bash
# 1. Start Chrome with remote debugging enabled
chrome.exe --remote-debugging-port=9222

# 2. OpenWebHands attaches automatically via CDP
openwebhands
```

Sensitive operations (2FA, payments, CAPTCHA) safely yield control back to the human operator using `browser_ask` and `browser_pause` before resuming execution.

---

## Local development

These commands are for building from source. Go 1.25.5 is required.

```bash
go build -o ./openwebhands ./apps/cli
./openwebhands
python3 scripts/mcp-smoke.py ./openwebhands
python3 scripts/token_benchmark.py
```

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
