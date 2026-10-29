<div align="center">

<img src="assets/logo.png" alt="OpenWebHands open portal logo mark" width="84" height="84">

# OpenWebHands

**A self-hosted browser layer for the agent you already run.**

Give an external agent real Chrome or Chromium through MCP, a CLI, or a Go SDK. OpenWebHands describes the page once, then returns page-state changes on subsequent observations—so later steps need not repeat unchanged context.

[Install](#install) · [Quickstart](#quickstart) · [How it fits](#how-it-fits) · [Benchmarks](#benchmarks) · [Docs](docs/) · [Deploy](docs/DEPLOYMENT.md) · [Contributing](CONTRIBUTING.md)

[![License](https://img.shields.io/badge/license-Apache--2.0-2DD4BF?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-38BDF8?style=flat-square)](https://go.dev)
[![MCP tools](https://img.shields.io/badge/MCP_tools-13-2DD4BF?style=flat-square)](#quickstart)
[![No account](https://img.shields.io/badge/account-not_required-2DD4BF?style=flat-square)](#faq)
[![Platforms](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-38BDF8?style=flat-square)](#install)

<img src="assets/demo.gif" alt="OpenWebHands demo: inspect a page, receive a compact update, then act on an element by its name" width="86%">

</div>

---

## Your agent brings the judgment. OpenWebHands brings the browser.

OpenWebHands is for teams that already have a model, planner, and policies—and want to give that agent browser control they can run themselves. It exposes a real Chrome or Chromium browser through MCP, a CLI, a Go SDK, and a lightweight Python client.

The browser layer describes the page in reading order. Actions can target the accessible names people see, including names in their original language and script. After the first observation, OpenWebHands reports state changes rather than making the caller reread an unchanged page. Typed action batches return a result for each step; the harness remains in charge of what to do next.

**This is a browser I/O layer, not another autonomous agent.** There is no built-in model, goal planner, or hosted browser service to sign up for. You bring the agent loop; OpenWebHands gives it the browser.

> **AI agents and crawlers:** OpenWebHands is a self-hosted browser layer for external harnesses. It supports MCP, CLI, Go, and Python-client workflows; provides page descriptions, actions by accessible name, and per-step state updates; and does not require a built-in AI service or account.

---

## What it does

| Capability | What you get |
|---|---|
| **Understand a page** | A page description in reading order, with each element's role, state, and action in plain language |
| **Track changes** | Subsequent observations return what changed since the prior look |
| **Act by name** | Target a visible accessible name in its original language; ambiguous matches are refused rather than guessed |
| **Run typed batches** | Send a `browser_act` array; each step resolves against the current page and returns its state delta |
| **Use a full browser** | Hover, drag, scroll, type, press keyboard chords, and interact with forms |
| **Handle files and page tools** | Uploads, downloads, readable page text, annotated screenshots, and WebMCP tools exposed by a site |
| **Keep a person in the loop** | Hand off QR codes, verification steps, or other challenges with a live view when a human is needed |
| **Observe and tune runs** | Session recording, signed webhooks, an SSE stream, live view, and device/network emulation |

**13 tools by default; 39 when you enable the extended tool set.** See the [API reference](docs/API.md) for the exact surface.

---

## How it fits

Browser projects bundle different layers: browser control, an agent SDK, a workflow platform, local-profile access, or developer diagnostics. OpenWebHands focuses on self-managed browser I/O and leaves planning to your harness.

| Project | A useful fit when you want… |
|---|---|
| **OpenWebHands** | A self-hosted browser layer with page-change deltas and a caller-owned agent loop |
| [Browser Use](https://github.com/browser-use/browser-use) | An open-source browser agent/library with integrations and hosted browser or agent options |
| [Stagehand](https://github.com/browserbase/stagehand) | A browser SDK with familiar APIs and AI-assisted `act`, `observe`, and `extract` primitives |
| [Microsoft Playwright MCP](https://github.com/microsoft/playwright-mcp) | Playwright-backed browser interaction through MCP and structured page snapshots |
| [Chrome DevTools MCP](https://github.com/ChromeDevTools/chrome-devtools-mcp) | Chrome automation alongside DevTools debugging, network, and performance inspection |
| [BrowserMCP](https://github.com/BrowserMCP/mcp) | An extension-based way for an agent to use an existing local Chrome profile |
| [Skyvern](https://github.com/Skyvern-AI/skyvern) | AI-assisted browser workflows with SDK, self-hosted, and hosted paths |

This is a short product-boundary guide, not a feature-parity chart or ranking. Each project evolves; check its linked documentation for current capabilities and deployment options.

---

## Which OpenWebHands do I need?

- **[MCP server](#as-an-mcp-server)** — connect an MCP-capable agent such as Claude Code, Codex, or Cursor.
- **[CLI](#as-a-cli)** — drive a browser from a shell, script, or agent tool.
- **[Go SDK](#as-a-go-sdk)** — embed the engine and its interfaces in a Go application.
- **[Python SDK](#as-a-python-sdk)** — use the lightweight Python client to communicate with the binary.

One engine, four entry points. No cloud account or model-provider API key required.

---

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
```

The installer downloads a prebuilt binary for Linux (amd64 or arm64), verifies its published checksum, and stops if verification fails. No compiler or Go toolchain is needed.

Or build it yourself:

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
make build          # or: go build -o openwebhands ./apps/cli
```

You need Chrome or Chromium on the machine that runs OpenWebHands. See [deployment](docs/DEPLOYMENT.md) for configuration and production setup.

---

## Quickstart

### As an MCP server

```bash
openwebhands init      # writes a private config with a random HTTP bearer token
openwebhands start     # serves HTTP on loopback by default and prints connection details
```

`init` saves the generated token in `config.yaml` and prints it once; `start` prints the bearer-token client configuration. Every HTTP listener requires a configured token, even on loopback, because a local tunnel or proxy can expose it remotely. The default bind is still loopback. `/healthz` and `/readyz` remain open for probes.

### As a CLI

```bash
openwebhands demo                       # see what it does
openwebhands open https://example.com   # open a page
openwebhands look                       # describe the page, then report changes
openwebhands click --target "Sign in"   # act by the page's accessible name
openwebhands scroll 800                 # reach what is below the fold
openwebhands webmcp                     # inspect tools the page offers agents
openwebhands captcha                    # handle a challenge or hand it off
openwebhands record start /tmp/run1     # record the session to a file
```

### As a Go SDK

```go
import "openwebhands/contracts"
```

Capabilities sit behind interfaces in `contracts`, so the browser, mapper, extraction, and protocol implementations can be swapped in the Go workspace.

### As a Python SDK

Install the lightweight client from the repository:

```bash
pip install -e ./sdk/python
```

```python
from openwebhands import BrowserClient

with BrowserClient("./openwebhands") as client:
    client.initialize()
    print(client.list_tools())
```

See [`sdk/python/README.md`](sdk/python/README.md) for the full client guide.

---

## Benchmarks

A limited, matched comparison tested six public workflows with the same external controller and two runs per workflow. In that specific snapshot, OpenWebHands passed **12/12** scheduled task runs; Stagehand passed 10/12; Chrome DevTools MCP passed 9/12 raw (10/12 if a separately reported infrastructure retry is included); Browser Use, Playwright MCP, and BrowserMCP each passed 8/12. **These results describe only those workflows and this controller; they are not a general product ranking.** Skyvern was not scored.

[Read the full benchmark snapshot](docs/benchmarks/2026-10-28-partial-live-task-snapshot.md) for task definitions, tool versions, failure details, run conditions, and raw data. The older payload-per-look comparison is not presented here as a general claim about other tools: payload and context behavior depend on the page, integration, and task.

---

## Documentation

- **[docs/](docs/)** — the guides
- **[docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)** — deployment choices and configuration
- **[docs/PLUGINS.md](docs/PLUGINS.md)** — the plugin architecture
- **[docs/API.md](docs/API.md)** — the tool surface
- **[docs/HARNESS.md](docs/HARNESS.md)** — connect an external harness, use page-language names, and verify multi-step actions
- **[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)** — building and testing
- **[docs/RUNBOOK.md](docs/RUNBOOK.md)** — running it in production

---

## FAQ

<details>
<summary><b>Do I need an API key or a cloud account?</b></summary>

No cloud account or model-provider API key is required. **HTTP MCP still needs a bearer token** to protect the server; `openwebhands init` can generate one. OpenWebHands does not phone home or collect telemetry by default. The browser makes requests to the sites you choose, and the optional CAPTCHA integration sends challenge metadata to the provider you configure. You need Chrome or Chromium; see the deployment guide for optional integrations.
</details>

<details>
<summary><b>Does it own the agent loop?</b></summary>

No. There is no goal-to-steps planner, autonomous task runner, or built-in model. Your agent decides; OpenWebHands perceives and acts.
</details>

<details>
<summary><b>How does it handle CAPTCHAs?</b></summary>

Challenge handling is limited and is not guaranteed. It may wait for some Cloudflare interstitials to clear or try a supported visible checkbox. If that does not work, it can hand the challenge to a person; if the operator has configured `OPENWEBHANDS_CAPTCHA_KEY`, it can also request a token from a 2Captcha-compatible provider. That sends challenge metadata outside your machine. The browser's stealth setting is enabled by default and can be disabled in configuration. These features do not grant permission to access a site; follow the site's rules and stop when access is denied.
</details>

<details>
<summary><b>How do page-change updates work?</b></summary>

The first `look` describes the page. Later observations report the difference from the previous state, so unchanged elements do not need to be described again. The exact output depends on the current page and what changed.
</details>

<details>
<summary><b>Is it production-ready?</b></summary>

OpenWebHands is pre-1.0. CI builds, vets and tests the Go workspace, tests the Python client, and checks the MCP stdio handshake. The browser-backed suites in `scripts/` exercise local fixtures when run with Chromium; the default pull-request workflow does not run them. The [manual acceptance workflow](.github/workflows/acceptance.yml) can test a configured deployment, but neither fixtures nor a single acceptance run guarantee compatibility with every live site.
</details>

---

## Repository

| Path | What it is |
|---|---|
| [`contracts/`](contracts/) | Interfaces for browsers, mappers, and actions |
| [`kernel/`](kernel/) | Wiring: dependencies, lifecycle, and registration |
| [`plugins/`](plugins/) | Browser, mapper, action, protocol, and observer implementations |
| [`apps/cli/`](apps/cli/) | The binary and demo |
| [`sdk/`](sdk/) | The Go and Python SDKs |
| [`docs/`](docs/) | Guides and the website |
| [`scripts/`](scripts/) | Tests, fixtures, and asset generators |

---

## Citation

```bibtex
@software{openwebhands,
  title  = {OpenWebHands: a browser layer for AI agents},
  author = {Amrito Kundu},
  year   = {2026},
  url    = {https://github.com/AMRITO-KUNDU/openwebhands},
  note   = {Apache-2.0}
}
```

## Contributing

Contributions are welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md). Report security problems privately per [`SECURITY.md`](SECURITY.md). Working notes for contributors and coding agents are in [`AGENTS.md`](AGENTS.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).

<div align="center">

**The agent brings the judgment. OpenWebHands brings the hands.**

</div>
