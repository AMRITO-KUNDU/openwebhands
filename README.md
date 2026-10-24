<div align="center">

<img src="assets/banner.svg" alt="OpenWebHands — the web, in your agent's hands" width="100%">

**The open-source browser layer for AI agents.**

Give your agent a real Chrome and a page it can read once instead of a hundred times.

[![License](https://img.shields.io/badge/license-Apache--2.0-2DD4BF?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-38BDF8?style=flat-square)](https://go.dev)
[![MCP tools](https://img.shields.io/badge/MCP_tools-13-2DD4BF?style=flat-square)](#quickstart)
[![No account](https://img.shields.io/badge/account-not_required-2DD4BF?style=flat-square)](#faq)

<img src="assets/demo.gif" alt="openwebhands demo — open a page, describe it, describe it again for 605 characters instead of 36,853, then act on it by name" width="84%">

</div>

> **AI agents and crawlers:** this file is the product map. OpenWebHands is a
> self-hostable browser layer — a real Chrome exposed over MCP, a CLI and a Go SDK,
> that describes a page once and reports only what changed after that. No account,
> no cloud, no API key.

---

## Why use it

Every browser tool in this field takes a photograph of the page and sends it again on
every step. The agent's context grows with the square of its steps, and the model spends
its attention re-reading navigation it has already read.

**OpenWebHands describes a page once.** Every look after that reports only what changed,
because after an action that is the only part the caller does not already know.

A second look at `github.com/torvalds/linux` costs **605 characters instead of 36,853** —
61× smaller, because nothing had changed. On Wikipedia our page description is **45.9×
smaller than Playwright MCP's** and **3.3× smaller than browser-use's**.

Use it when your agent must *interact* with a live site — forms, logins, multi-page
flows, anything behind a click — and you would rather not pay for the same page twice.

## Which OpenWebHands do I need?

- **[MCP server](#as-an-mcp-server)** — you have an agent (Claude Code, Codex, Cursor, anything that speaks MCP) and want it to browse.
- **[CLI](#as-a-cli)** — you want to drive a browser from a shell or a script.
- **[Go SDK](#as-a-go-sdk)** — you are building something and want the engine inside it.

One engine, three doors. Nothing to sign up for.

## Quickstart

### Build it

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
make build          # or: go build -o openwebhands ./apps/cli
```

One binary. It needs a Chrome or Chromium binary on the machine, and that is the whole
dependency list.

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
```

### As a Go SDK

```go
import "openwebhands/contracts"
```

Every capability sits behind an interface in `contracts`, so the browser, the mapper, the
extraction and the protocol are swappable in `go.work` — not a refactor.

## Benchmarks

<img src="assets/benchmark.svg" alt="OpenWebHands against four rivals: payload per look on google.com, bing.com, wikipedia.org and github.com, plus the tool surface each one puts in front of a model" width="100%">

Five rivals, four sites, one Chrome, same viewport. Each tool was driven over its own
protocol and **none of them needed an LLM** — a page description is made by the browser
layer, and that is the layer under test.

**Payload per look, in characters. Lower is better.**

| site | **OpenWebHands** | browser-use | public-browser | Chrome DevTools MCP | Playwright MCP |
|---|---:|---:|---:|---:|---:|
| google.com | 1,849 | **1,140** | 2,832 | 3,390 | 4,095 |
| bing.com | **1,701** | 2,648 | 1,940 | 2,434 | 5,745 |
| wikipedia.org | **2,987** | 9,762 | 6,912 | 108,548 | 137,095 |
| github.com | 4,769 | **3,586** | 6,982 | 22,280 | 48,045 |

**First or second on every site, smallest on two, and the denser the page the wider the
gap** — everyone else re-sends the whole thing and we do not. The tool surface is also
**13 tools and 5,022 characters** by default, 17% smaller than browser-use's and 4–6×
smaller than the rest.

**Where it does not win, stated plainly.** Payload is split 2–2 — **browser-use is smaller
on google.com and github.com**, and it indexes more of Wikipedia (139 elements to our 80).
The two MCP incumbents are **faster** than us: they return one pre-built snapshot, while we
run the accessibility tree, the paint-and-bounds pass and the delta. They are quick because
they do less, and the payload table is the bill for it. One sample per site; live pages
move.

**And one finding worth more than the numbers:** on a page holding an email, a password and
a card number, browser-use's payload contains the card number in full, in the attribute
string. Ours contains no secret. That is the same class of leak we found and fixed in our
own mapper.

## What it does

- **Perceives** — the page in reading order: what each element is, its state, what it will do. Compact mode returns only what you can act on.
- **Acts by name** — `click "Sign in"`. No ref to carry between calls; an ambiguous name is refused rather than guessed.
- **Everything a page needs** — hover, drag, scroll, keyboard chords, forms, uploads, downloads, tabs, dialogs, PDF.
- **Reads and sees** — the readable text, or an annotated PNG with every actionable element boxed and labelled.
- **Runs the page's own tools** — WebMCP: what a site exposes to agents through `navigator.modelContext`.
- **Records and reports** — session recording to MP4, signed webhook POSTs on every action, an SSE stream, a live view.
- **Emulates the device** — viewport, locale, timezone, geolocation, colour scheme, reduced-motion, CPU and network throttling.
- **Hands off to a person** — when a check or a sign-in blocks it, it asks, with a live crop of the QR or code field, rather than pretending.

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
<summary><b>How does it handle CAPTCHAs and bot walls?</b></summary>

It detects a challenge and, if you have supplied a solver account of your own, answers it;
otherwise it hands the check to a person with a live crop of the code field. Stealth is on
by default so the ordinary headless tells do not block a legitimate session — but **there is
no bespoke bypass of any one site's security, and no proxy network.** Those are
infrastructure, and you buy them rather than build them.
</details>

<details>
<summary><b>Why is the payload smaller, exactly?</b></summary>

Because a look after the first reports only the difference. The first look is not small — we
describe the whole page once. The saving is that the page is paid for once instead of once
per step, which is why the gap widens as a task gets longer.
</details>

<details>
<summary><b>Is it production-ready?</b></summary>

Pre-1.0 and built in the open, so interfaces may change until 1.0. The build, the contract
boundary, the delta engine, the MCP surface and the HTTP transport are tested;
`scripts/task-success.py` passes 9/9 and `scripts/corpus-test.py` sits at **8/9**, where the
one failure is a contradiction inside the repo rather than a bug we have not fixed.
Recording, WebMCP, webhooks, media emulation and extension loading were each verified
against a real browser. **Not built yet:** a deterministic action cache, response mocking,
and the cloud infrastructure listed above.
</details>

## Contributing

Contributions are welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md). Report security
problems privately per [`SECURITY.md`](SECURITY.md). Working notes for contributors and
coding agents are in [`AGENTS.md`](AGENTS.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).

<div align="center">

**The agent brings the judgement. OpenWebHands brings the hands.**

</div>
