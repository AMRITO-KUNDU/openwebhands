<div align="center">

<img src="site/public/banner.svg" alt="OpenWebHands" width="100%">

# OpenWebHands

**The open-source browser layer for AI agents.**

[Website](https://openwebhands-docs.vercel.app/) · [Install](#install) · [Quickstart](#quickstart) · [Benchmarks](#benchmarks) · [FAQ](#faq) · [Docs](docs/) · [Cloud](cloud/ARCHITECTURE.md) · [Deploy](docs/DEPLOYMENT.md) · [Contributing](CONTRIBUTING.md)

[![License](https://img.shields.io/badge/license-Apache--2.0-2DD4BF?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-38BDF8?style=flat-square)](https://go.dev)
[![MCP tools](https://img.shields.io/badge/MCP_tools-13-2DD4BF?style=flat-square)](#quickstart)
[![No account](https://img.shields.io/badge/account-not_required-2DD4BF?style=flat-square)](#faq)
[![Platform](https://img.shields.io/badge/platform-linux-38BDF8?style=flat-square)](#install)

<img src="site/public/demo.gif" alt="openwebhands demo — open a page, describe it, describe it again for 605 characters instead of 36,853, then act on it by name" width="86%">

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

It gives your agent a real Chrome over MCP, a CLI, or a Go SDK. No account, no cloud, no
API key, and nothing reaching out — so it works air-gapped.

> **AI agents and crawlers:** this file is the product map. OpenWebHands is a self-hostable
> browser layer — a real Chrome exposed over MCP, a CLI and a Go SDK, that describes a page
> once and reports only what changed after that. Everything it measures is in this file.

---

## What it does

| | |
|---|---|
| **Perceives** | The page in reading order — what each element is, its state, and what it will do, in words rather than syntax |
| **Describes it again cheaply** | Only what changed since the last look |
| **Acts by name** | `click "Sign in"` — no ref to carry between calls, and an ambiguous name is refused rather than guessed |
| **Hovers, drags, scrolls, types** | A menu that opens on hover, a slider you drag, the part below the fold, keyboard chords |
| **Forms, uploads, downloads** | Including file inputs and what a page hands back |
| **Reads and sees** | The readable text, or an annotated PNG with every actionable element boxed and labelled |
| **Runs the page's own tools** | WebMCP: what a site exposes to agents through `navigator.modelContext` |
| **Solves the common challenges** | A Cloudflare interstitial, or a reCAPTCHA/hCaptcha/Turnstile checkbox — no solver account needed |
| **Records and reports** | Session recording to MP4, signed webhook POSTs, an SSE stream, a live view |
| **Emulates the device** | Viewport, locale, timezone, geolocation, colour scheme, reduced-motion, CPU and network throttling |
| **Hands off to a person** | When something needs a human, it asks — with a live crop of the QR or code field — rather than pretending |

**13 tools by default, 39 when you ask for them.**

---

## Which OpenWebHands do I need?

- **[MCP server](#as-an-mcp-server)** — you have an agent (Claude Code, Codex, Cursor, anything that speaks MCP) and want it to browse.
- **[CLI](#as-a-cli)** — you want to drive a browser from a shell or a script.
- **[Go SDK](#as-a-go-sdk)** — you are building something and want the engine inside it.

One engine, three doors. Nothing to sign up for.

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
openwebhands init      # writes a config and prints a paste-ready MCP client config
openwebhands start     # serves MCP over HTTP, prints the endpoint and the token
```

Point your agent at it. `start` prints exactly what to paste. `/healthz` and `/readyz` are
open; `/mcp` requires the bearer token it prints.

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

---

## Benchmarks

<img src="site/public/benchmark.svg" alt="OpenWebHands against four rivals: payload per look on google.com, bing.com, wikipedia.org and github.com, plus the tool surface each one puts in front of a model" width="100%">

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
- **[PLUGINS.md](PLUGINS.md)** — the plugin architecture
- **[API.md](API.md)** — the tool surface, in full
- **[DEVELOPMENT.md](DEVELOPMENT.md)** — building and testing
- **[RUNBOOK.md](RUNBOOK.md)** — running it in production

---

## FAQ

<details>
<summary><b>Do I need an API key or a cloud account?</b></summary>

No. There is no account, no telemetry and no license check, which is why it works
air-gapped. You need a Chrome or Chromium binary, and that is the entire dependency list.
</details>

<details>
<summary><b>Does it own the agent loop?</b></summary>

No, and it is enforced by a test rather than by intention. There is no goal-to-steps
planner, no autonomous task runner, no built-in model. Your agent decides; OpenWebHands
perceives and acts.
</details>

<details>
<summary><b>How does it handle CAPTCHAs?</b></summary>

It clears the two kinds that clear without an account: a **Cloudflare interstitial**, by
giving it the time it needs, and a **reCAPTCHA v2 / hCaptcha / Turnstile checkbox**, by
clicking it with a real pointer and waiting for the token. Both are free and both are what
a person does.

For an image grid that no click clears, it uses a solver account if you have supplied one,
and otherwise hands the challenge to a person with a live crop of it. There is no bespoke
bypass of any one site's security, and no proxy network — those are infrastructure, and you
buy them rather than build them.
</details>

<details>
<summary><b>Why is the payload smaller, exactly?</b></summary>

Because a look after the first reports only the difference. The first look is not small — we
describe the whole page once. The saving is that the page is paid for once instead of once
per step, which is why the gap widens as a task gets longer.
</details>

<details>
<summary><b>Is it production-ready?</b></summary>

Pre-1.0 and built in the open. The build, the contract boundary, the delta engine, the MCP
surface and the HTTP transport are tested; `scripts/task-success.py` runs nine authored
multi-step tasks — login, a three-step checkout, an ambiguous click, a re-render, a new tab —
and passes **9/9**, and `scripts/corpus-test.py` passes **9/9** on the hard fixtures.
</details>

---

## Repository

| Path | What it is |
|---|---|
| [`contracts/`](contracts/) | The interfaces. What a browser, a mapper, an action must be. |
| [`kernel/`](kernel/) | Wiring: dependencies, lifecycle, registration. |
| [`plugins/`](plugins/) | Every capability — the browser, the mapper, the actions, the protocols, the observers. |
| [`apps/cli/`](apps/cli/) | The binary, and the demo. |
| [`sdk/`](sdk/) | The Go SDK. |
| [`docs/`](docs/) | The guides and the website. |
| [`deploy/`](deploy/) | Kubernetes, Railway, and a compose file with a Chrome sidecar. |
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
