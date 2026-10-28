<div align="center">

<img src="assets/logo.png" alt="OpenWebHands browser-control logo" width="84" height="84">

# OpenWebHands

**The open-source browser layer for AI agents.**

[Install](#install) · [Quickstart](#quickstart) · [Benchmarks](#benchmarks) · [FAQ](#faq) · [Docs](docs/) · [Deploy](docs/DEPLOYMENT.md) · [Contributing](CONTRIBUTING.md)

[![License](https://img.shields.io/badge/license-Apache--2.0-2DD4BF?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-38BDF8?style=flat-square)](https://go.dev)
[![MCP tools](https://img.shields.io/badge/MCP_tools-13-2DD4BF?style=flat-square)](#quickstart)
[![No account](https://img.shields.io/badge/account-not_required-2DD4BF?style=flat-square)](#faq)
[![Platforms](https://img.shields.io/badge/platform-Linux%20%7C%20macOS%20%7C%20Windows-38BDF8?style=flat-square)](#install)

<img src="assets/demo.gif" alt="openwebhands demo — open a page, describe it, describe it again for 605 characters instead of 36,853, then act on it by name" width="86%">

</div>

---

## Describe a page once. Then only what changed.

Every browser tool in this field takes a photograph of the page and sends it again on
every step. The agent's context grows with the square of its steps, and the model spends
its attention re-reading navigation it has already read.

**OpenWebHands describes a page once.** Every look after that reports only what changed,
because after an action that is the only part the caller does not already know.

On `github.com/torvalds/linux`:

```
first look    36,853 characters
second look      605 characters     61x smaller, because nothing had changed
```

It gives your agent a real Chrome over MCP, a CLI, or a Go SDK. No account or built-in AI
service is required, and the project does not phone home. The browser makes requests to the
pages you ask it to visit; the optional CAPTCHA integration contacts its configured provider.

> **AI agents and crawlers:** this file is the product map. OpenWebHands is a self-hostable
> browser layer — a real Chrome exposed over MCP, a CLI and a Go SDK, that describes a page
> once and reports only what changed after that. Everything it measures is in this file.

---

## What it does

| | |
|---|---|
| **Perceives** | The page in reading order — what each element is, its state, and what it will do, in words rather than syntax |
| **Describes it again cheaply** | Only what changed since the last look |
| **Acts by name** | Use the accessible name shown on the page, in its original language and script; an ambiguous name is refused rather than guessed |
| **Batches caller-chosen steps** | Send a typed `browser_act` array; each step resolves against the current page and returns a state delta, while your harness chooses what happens next |
| **Hovers, drags, scrolls, types** | A menu that opens on hover, a slider you drag, the part below the fold, keyboard chords |
| **Forms, uploads, downloads** | Including file inputs and what a page hands back |
| **Reads and sees** | The readable text, or an annotated PNG with every actionable element boxed and labelled |
| **Runs the page's own tools** | WebMCP: what a site exposes to agents through `navigator.modelContext` |
| **Handles common challenge paths** | Waits for some interstitials, tries supported visible checkboxes, or hands off to a person; an external solver is optional |
| **Records and reports** | Session recording to MP4, signed webhook POSTs, an SSE stream, a live view |
| **Emulates the device** | Viewport, locale, timezone, geolocation, colour scheme, reduced-motion, CPU and network throttling |
| **Hands off to a person** | When something needs a human, it asks — with a live crop of the QR or code field — rather than pretending |

**13 tools by default, 39 when you ask for them.**

---

## Which OpenWebHands do I need?

- **[MCP server](#as-an-mcp-server)** — you have an agent (Claude Code, Codex, Cursor, anything that speaks MCP) and want it to browse.
- **[CLI](#as-a-cli)** — you want to drive a browser from a shell or a script.
- **[Go SDK](#as-a-go-sdk)** — you are building something and want the engine inside it.
- **[Python SDK](#as-a-python-sdk)** — you want a thin Python client for the server.

One engine, four doors. Nothing to sign up for.

---

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/master/install.sh | sh
```

Downloads the prebuilt binary for Linux (amd64 or arm64), verifies the published
checksum, and stops if it does not match. No compiler, no Go toolchain, no clone.

Or build it yourself:

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
make build          # or: go build -o openwebhands ./apps/cli
```

It needs Chrome or Chromium on the machine. That is the whole dependency list.

---

## Quickstart

### As an MCP server

```bash
openwebhands init      # writes a private config with a random HTTP bearer token
openwebhands start     # serves HTTP on loopback by default and prints connection details
```

`init` saves the generated token in `config.yaml` and prints it once; `start` prints the
bearer-token client configuration. Every HTTP listener requires a configured token, even
on loopback, because a local tunnel or proxy can expose it remotely. The default bind is
still loopback. `/healthz` and `/readyz` remain open for probes.

### As a CLI

```bash
openwebhands demo                       # what this is, in one command
openwebhands open https://example.com   # open a page
openwebhands look                       # describe it — then again, and pay only for the change
openwebhands click --target "Sign in"   # act on it by name, no ref to remember
openwebhands scroll 800                 # reach what is below the fold
openwebhands webmcp                     # the tools this page offers agents
openwebhands captcha                    # clear a challenge, or say what is in the way
openwebhands record start /tmp/run1     # record the session to a file
```

### As a Go SDK

```go
import "openwebhands/contracts"
```

Every capability sits behind an interface in `contracts`, so the browser, the mapper, the
extraction and the protocol are swappable in `go.work` — not a refactor.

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

<img src="assets/benchmark.svg" alt="OpenWebHands against four rivals: payload per look on google.com, bing.com, wikipedia.org and github.com, plus the tool surface each one puts in front of a model" width="100%">

> **Partial live-task snapshot (28 Oct 2026):** [Read the selected workflow results](docs/benchmarks/2026-10-28-partial-live-task-snapshot.md). This limited snapshot is not a completed or comprehensive multi-system benchmark and is separate from the payload-size comparison below.

Five rivals, four sites, one Chrome, same viewport. Each tool was driven over its own
protocol and **none of them needed an LLM** — a page description is made by the browser
layer, and that is the layer under test.

**Payload per look, in characters. Lower is better.**

| site | OpenWebHands | browser-use | public-browser | Chrome DevTools MCP | Playwright MCP |
|---|---:|---:|---:|---:|---:|
| google.com | 1,849 | 1,140 | 2,832 | 3,390 | 4,095 |
| bing.com | 1,701 | 2,648 | 1,940 | 2,434 | 5,745 |
| wikipedia.org | 2,987 | 9,762 | 6,912 | 108,548 | 137,095 |
| github.com | 4,769 | 3,586 | 6,982 | 22,280 | 48,045 |

**Smallest on the two pages that carry the most, and the denser the page the wider the
gap** — everyone else re-sends the whole thing and we do not. On Wikipedia that is
**45.9× smaller than Playwright MCP** and **36.3× smaller than Chrome DevTools MCP**.
Over a ten-step task it is **7.9× and 15.3×**. The tool surface is **13 tools and 5,022
characters** by default: **17% smaller than browser-use's and 4–6× smaller than the rest.**

**And one finding worth more than the numbers.** On a page holding an email, a password
and a card number, browser-use's payload contains **the card number in full**, in the
attribute string. Ours contains no secret at all — the same class of leak we found and
fixed in our own mapper.

---

## Documentation

- **[docs/](docs/)** — the guides
- **[docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)** — the deployment shapes, and the order to do them in
- **[docs/PLUGINS.md](docs/PLUGINS.md)** — the plugin architecture
- **[docs/API.md](docs/API.md)** — the tool surface, in full
- **[docs/HARNESS.md](docs/HARNESS.md)** — connect an external AI harness, use page-language names and verify multi-step actions
- **[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)** — building and testing
- **[docs/RUNBOOK.md](docs/RUNBOOK.md)** — running it in production

---

## FAQ

<details>
<summary><b>Do I need an API key or a cloud account?</b></summary>

No account or built-in model API key is required. OpenWebHands has no telemetry or license
check. The browser still makes requests to the sites you choose, and the optional CAPTCHA
integration sends challenge metadata to the provider you configure. You need Chrome or
Chromium; see the deployment guide for optional integrations.
</details>

<details>
<summary><b>Does it own the agent loop?</b></summary>

No, and it is enforced by a test rather than by intention. There is no goal-to-steps
planner, no autonomous task runner, no built-in model. Your agent decides; OpenWebHands
perceives and acts.
</details>

<details>
<summary><b>How does it handle CAPTCHAs?</b></summary>

Challenge handling is limited and is not guaranteed. It may wait for some Cloudflare
interstitials to clear or try a supported visible checkbox. If that does not work, it can
hand the challenge to a person; if the operator has configured `OPENWEBHANDS_CAPTCHA_KEY`,
it can also request a token from a 2Captcha-compatible provider. That sends challenge
metadata outside your machine. The browser's stealth setting is enabled by default and can
be disabled in configuration. These features do not grant permission to access a site;
follow the site's rules and stop when access is denied.
</details>

<details>
<summary><b>Why is the payload smaller, exactly?</b></summary>

Because a look after the first reports only the difference. The first look is not small — we
describe the whole page once. The saving is that the page is paid for once instead of once
per step, which is why the gap widens as a task gets longer.
</details>

<details>
<summary><b>Is it production-ready?</b></summary>

Pre-1.0 and built in the open. CI builds, vets and tests the Go workspace, tests the Python
client, and checks the MCP stdio handshake. The browser-backed suites in `scripts/` exercise
local fixtures when run with Chromium; the default pull-request workflow does not run them.
The [manual acceptance workflow](.github/workflows/acceptance.yml) can test a configured
deployment, but neither fixtures nor a single acceptance run guarantee compatibility with
every live site.
</details>

---

## Repository

| Path | What it is |
|---|---|
| [`contracts/`](contracts/) | The interfaces. What a browser, a mapper, an action must be. |
| [`kernel/`](kernel/) | Wiring: dependencies, lifecycle, registration. |
| [`plugins/`](plugins/) | Every capability — the browser, the mapper, the actions, the protocols, the observers. |
| [`apps/cli/`](apps/cli/) | The binary, and the demo. |
| [`sdk/`](sdk/) | The Go and Python SDKs. |
| [`docs/`](docs/) | The guides and the website. |
| [`scripts/`](scripts/) | The tests, the corpus, and the generators for the artwork. |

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

Contributions are welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md). Report security
problems privately per [`SECURITY.md`](SECURITY.md). Working notes for contributors and
coding agents are in [`AGENTS.md`](AGENTS.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).

<div align="center">

**The agent brings the judgement. OpenWebHands brings the hands.**

</div>
