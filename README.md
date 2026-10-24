<div align="center">

<img src="assets/banner.svg" alt="OpenWebHands — the web, in your agent's hands" width="100%">

**The web, in your agent's hands.**

The agent brings the judgement. OpenWebHands brings the eyes, the hands, and the patience.

One binary · no runtime · no cloud account · no API key

[![License](https://img.shields.io/badge/license-Apache--2.0-2DD4BF?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.25-38BDF8?style=flat-square)](https://go.dev)
[![Tools](https://img.shields.io/badge/MCP_tools-13_default_%2F_39_full-2DD4BF?style=flat-square)](#what-it-does)
[![Self-hosted](https://img.shields.io/badge/self--hosted-yes-2DD4BF?style=flat-square)](#deploy)
[![Owns a control loop](https://img.shields.io/badge/owns_a_control_loop-no-8B98A5?style=flat-square)](#what-it-deliberately-does-not-do)

[The idea](#the-whole-idea-in-one-command) · [Benchmarks](#benchmarks) · [What it does](#what-it-does) · [Quickstart](#quickstart) · [Architecture](#architecture) · [Status](#project-status)

</div>

---

## The whole idea, in one command

```console
$ openwebhands demo

openwebhands dev — the web, in your agent's hands
One binary, no runtime, no cloud account, no API key.
──────────────────────────────────────────────────────────────────

1. open a page
   https://github.com/torvalds/linux
   in 2.4s

2. describe it
   GitHub - torvalds/linux: Linux kernel source tree · GitHub
   36,853 characters (~9,213 tokens), 151 things to act on, in 2.8s

3. describe it again — without asking twice
   605 characters in 0.4s
   61x smaller than the first look, because nothing had changed.
   This is the whole idea: the page is paid for once, not once per step.

4. act on it by name — no ref to remember
   clicked "Homepage" — clicked
   and what came back was only the change: 158 added, 0 gone
```

**That is the product.** Everything below is detail.

> **AI agents and crawlers:** this file is the whole product map. Every tool, every
> command and every measurement is here. There is no `llms.txt` to fetch, because
> there is nothing behind this page that is not on it.

---

## Why this exists

Every browser tool in the field takes a photograph of the page and sends it again on
every step. The agent's context grows with the square of its steps, and the model
spends its attention re-reading navigation it has already read.

**OpenWebHands describes a page once.** Every look after that reports only what
changed, because after an action that is the only part the caller does not already
know. It is the one cost the entire field pays and nobody has removed.

---

## Benchmarks

<img src="assets/benchmark.png" alt="OpenWebHands vs browser-use: payload per look, time to describe a page, and tool surface size" width="100%">

Measured by running each tool over its own protocol, in the same sandbox, on the same
Chrome, at the same 1280×900 viewport. browser-use ran its own `DomService`;
OpenWebHands ran `browser_look` over MCP. **Neither needed an LLM.**

**A single reading of a live page is not a measurement.** bing.com measured **803,
1,559, 1,684 and 1,575 characters across four runs of the same build** — the page's
own content moved. Every number here is one sample per site, with that attached.

### Payload handed to the model

| site | OpenWebHands | browser-use | winner |
|---|---:|---:|---|
| google.com | 1,681 | 1,140 | browser-use **1.5×** |
| bing.com | 1,575 | 2,648 | **OpenWebHands 1.7×** |
| wikipedia.org | 2,987 | 9,762 | **OpenWebHands 3.3×** |
| github.com | 4,769 | 3,586 | browser-use **1.3×** |

**Split 2–2, and we win by more than we lose** (3.3× and 1.7× against 1.5× and 1.3×).

### Time to describe a page

| site | OpenWebHands | browser-use | margin |
|---|---:|---:|---:|
| google.com | **0.11 s** | 0.83 s | **7.5×** |
| bing.com | **0.08 s** | 0.24 s | **3.0×** |
| wikipedia.org | **1.24 s** | 2.51 s | **2.0×** |
| github.com | **0.43 s** | 1.03 s | **2.4×** |

Four of four — and the comparison is generous to them: their number is in-process,
ours crosses a process boundary and speaks JSON-RPC over stdio.

### Tool surface

| | tools | schema characters |
|---|---:|---:|
| **OpenWebHands, default** | **13** | **5,022** |
| OpenWebHands, `OPENWEBHANDS_TOOLS=all` | 39 | 14,566 |
| browser-use | 16 | 6,008 |

**The default surface is 17% smaller than browser-use's while doing the same work.**
The 39-tool surface is opt-in, and that is the point of having a default.

### What a page costs over a ten-step task

Measured over each tool's own protocol on `github.com/torvalds/linux`; character counts
are exact, token counts are characters ÷ 4 applied identically to every side.

| | tools/list | first look | every look after | ten-step task |
|---|---:|---:|---:|---:|
| **OpenWebHands** | **17,139** | 36,853 | **605** | **42,298** |
| public-browser | 20,355 | **7,157** | 7,157 | 71,570 |
| Chrome DevTools MCP | 30,801 | 33,373 | 33,373 | 333,730 |
| Playwright's a11y tree | — | 40,301 | 40,301 | 403,010 |
| Playwright MCP | 21,343 | 64,878 | 64,878 | 648,780 |

**7.9× smaller than Chrome DevTools MCP over a ten-step task. 15.3× smaller than
Playwright MCP. 9.5× smaller than the raw accessibility tree the whole field is built
on.**

### Where it does not win, stated plainly

- **The first look is not the smallest.** public-browser returns 7,157 characters to our
  36,853, and says so itself: *"downsampled L4 from ~4043 tokens"*. It is a summary of
  the page, not the page. We describe all of it once, and then stop.
- **browser-use indexes more of a dense page.** On Wikipedia it found **139 elements to
  our 80** — the same page where our payload is 3.3× smaller. We describe fewer things
  more compactly; whether that is better depends on whether the model needed the other 59.
- **We lose Google and GitHub on payload.** On Google we list 47 elements to their 30 at
  **35 characters each against their 44** — cheaper per element, and seeing more. On
  GitHub we carry the link destination and they carry none; their payload instead repeats
  `<svg … collapsed />` more than fifty times. **We do not lose GitHub on compression; we
  lose it on carrying something they omit.**
- **A page that is genuinely all links is still expensive.** Past 40,000 characters the
  outline falls back to the page's spine — what can be acted on, the headings, the
  landmarks — and says so.

### One more thing the benchmark found

A page holding an email, a password and a card number:

```
OpenWebHands : no secret in the payload
browser-use  : LEAKS card
```

Their payload, verbatim:

```
|SHADOW(open)|*[22]<input id=c autocomplete=cc-number type=text value=4111111111111111 />
```

**The card number in full, inside the description of the page.** Their redaction covers
password, file and hidden inputs and strips the password value — but the card reached
the payload through the **attribute string**, not the value field. It is the same class
of leak we found and fixed in our own mapper: a secret carried somewhere other than the
field's value.

---

## What it does

| | |
|---|---|
| **Describes a page** | Structure in reading order, what each element is, its state, and what it will do — in words, not syntax |
| **Describes it compactly** | `look` returns only what can be acted on, one line each — the cheapest way to see what you can do, and smaller than any rival's downsampled summary |
| **Describes it again cheaply** | Only what changed since the last look |
| **Acts by name** | `click "Sign in"` — no ref to carry between calls, and an ambiguous name is refused rather than guessed |
| **Hovers, drags, scrolls** | A menu that opens on hover, a slider you drag, the part of the page below the fold |
| **Presses keys** | Chords, Enter, Escape, Tab — and a form that only submits on a keystroke |
| **Fills forms, uploads, downloads** | Including file inputs and what a page hands back |
| **Reads the page as text** | Not the DOM dump — the readable content |
| **Sees it** | An annotated PNG with every actionable element boxed and labelled |
| **Runs the page's own tools** | WebMCP: list what a site exposes to agents through `navigator.modelContext`, and call it — cheaper and steadier than driving the UI that wraps it |
| **Records the session** | Frames to disk with a manifest, and an MP4 when ffmpeg is present |
| **Tells your backend** | Signed webhook POSTs on every action, and an SSE stream for a person watching |
| **Loads extensions** | Unpacked extension directories, expanded at launch |
| **Emulates the device** | Viewport, locale, timezone, geolocation, colour scheme, reduced-motion, forced-colors — plus CPU and network throttling |
| **Watches itself** | A live view of the browser, a replayable timeline, and console errors folded into the page |
| **Hands off to a person** | When a check or a sign-in blocks it, it asks — with a live crop of the QR or code field — rather than pretending |
| **Knows what it is throwing** | Console errors, network failures and dialogs, surfaced rather than left for the agent to notice |

**13 tools by default, 39 when you ask for them.** MCP over stdio and HTTP, a CLI, and a
Go SDK. The same engine behind all four.

---

## Quickstart

### One binary, no dependencies

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
make build
```

Or build it directly — it is Go, and it has no runtime to install:

```bash
go build -o openwebhands ./apps/cli
```

### As an MCP server

```bash
openwebhands init      # writes a config and prints a paste-ready MCP client config
openwebhands start     # serves MCP over HTTP, prints the endpoint and the token
```

Point your agent at it. `start` prints exactly what to paste.

### As a CLI

```bash
openwebhands demo                       # what this is, in one command
openwebhands open https://example.com   # open a page
openwebhands look                       # describe it — then again, and pay only for the change
openwebhands click --target "Sign in"   # act on it by name
openwebhands scroll 800                 # reach what is below the fold
openwebhands webmcp                     # the tools this page offers agents
```

### As a Go SDK

```go
import "openwebhands/contracts"
```

### Which do I need?

- **MCP server** — you have an agent (Claude Code, Codex, Cursor, anything that speaks
  MCP) and want it to browse.
- **CLI** — you want to drive a browser from a shell or a script.
- **Go SDK** — you are building something and want the engine in it.

---

## What it deliberately does not do

**It does not build a bespoke bypass of any one site's security.** Stealth is on by
default, so the ordinary tells that mark a headless browser — `navigator.webdriver`, an
empty plugin list, a "Headless" user agent — do not block a legitimate session; that is
the same head start a person's browser already has. Where a page asks for a human,
`captcha` detects the challenge and, if the operator has supplied a solver account of
their own, answers it; otherwise it hands the check to a person with `ask`. The account
is the caller's, the answer is theirs to give, and neither path pretends to be someone
they are not.

**It never owns the control loop.** There is no goal-to-steps planner, no autonomous task
runner, no built-in agent. Your agent decides; OpenWebHands perceives and acts. That is
enforced by a test, not by intention.

**It does not pretend the agent is a person.** No cursor animation, no synthetic mouse
paths. It acts on elements, not pixels, because that is what an agent needs and what
survives a redesign.

**It does not phone home.** No account, no telemetry, no license check. Nothing reaches
out, which is why it works air-gapped.

---

## Architecture

Every capability sits behind an interface in `contracts`, and each implementation is a
plugin. Swapping the browser, the mapper, the extraction, or the protocol is a one-line
change in `go.work` — not a refactor.

```
contracts/            the interfaces. What a browser, a mapper, an action must be.
kernel/               wiring. Dependencies, lifecycle, registration.
plugins/
  browser-cdp/        the browser, over the Chrome DevTools Protocol
  mapper-zerodom/     perception: the page as structure, as objects, and what changed
  action-*/           acting: click, fill, navigate, wait, auth
  extract-trafilatura/ reading a page as text
  captcha-solver/     answering a challenge, or handing it over
  protocol-mcp/       MCP over stdio and HTTP
  protocol-socket/    the CLI's transport
  protocol-http/      health, metrics, the live view, the replay, /events
  observer-*/         console, network, dialogs, metrics, audit, webhooks
  record/             the session, to a file
  limits-default/     per-tenant quotas
  session-state/      workspaces
apps/cli/             the binary, and the demo
```

The interfaces exist so a part can be replaced without replacing the product. The plugin
system is for *our* development, not a public extension surface — it is a harness for the
engine, not the engine.

---

## Deploy

One binary, no runtime, no cloud dependency. It runs where you run things.

```bash
docker build -t openwebhands . && docker run -p 8080:8080 -e OPENWEBHANDS_HTTP_TOKEN=secret openwebhands
```

Sessions live in the process, so the Service sets `sessionAffinity: ClientIP`; a shared
session store is what makes replicas interchangeable, and until then one replica is the
honest answer. Kubernetes manifests, a Railway config and a compose file with a Chrome
sidecar are in `deploy/`.

**Self-hostable is the point.** The hosted browsers in this field are cloud-only by
design. OpenWebHands runs inside your building, on your network, with no account.

---

## Tests

```bash
python3 scripts/live-test.py      # 39 checks against a real browser and real pages
python3 scripts/task-success.py   # 9 authored multi-step tasks, pass/fail, against fixtures
python3 scripts/corpus-test.py    # a corpus of real sites and hard fixtures
go test ./contracts/...           # including a guard against contract fields nothing reads
```

`scripts/corpus-test.py` is the honest one. It runs a fixed corpus and prints a pass rate
with the reason for every failure — **currently 8/9** on the hard local fixtures (login,
a three-step wizard, ambiguous labels, a re-render, a popup, a PDF, a download, an
ambiguous fixture). The one failure is a contradiction inside the repo: the corpus expects
a refusal for a button under inert paint and the fixture's own comment says the agent
should act on it. **Neither has been edited to make the number look better.**

---

## Configuration

One file, `config.yaml`, and environment variables that override it. `openwebhands init`
writes a commented one. Nothing requires an account.

---

## Project status

OpenWebHands is pre-1.0 and built in the open; interfaces may change between minor
versions until 1.0. What is solid and what is not, stated plainly:

- **Verified.** The build, the plugin registry, the contract boundary, the delta engine,
  the MCP surface and the HTTP transport are compile-checked and unit-tested.
  `scripts/live-test.py` drives a real Chrome end to end. `scripts/task-success.py` runs
  nine authored multi-step tasks and passes 9/9. Recording, WebMCP, webhooks, the event
  stream, media emulation and extension loading were each verified against a real browser
  before this line was written.
- **Compile-verified, not yet run live.** Deep locators into shadow DOM and cross-origin
  iframes, request blocking, session save/load, and TOTP. Treat "it builds" as weaker
  evidence than usual for these.
- **Declared, not implemented.** `contracts.LLM` is an extension point with no
  implementation yet.
- **Not built.** A deterministic action cache (the biggest speed lever left), network
  response mocking, and cloud infrastructure — proxies, managed stealth, browser pools,
  managed auth. The last group is bought rather than built.

Working notes for contributors and coding agents are in [`AGENTS.md`](AGENTS.md).

---

## Contributing

Contributions are welcome — see [`CONTRIBUTING.md`](CONTRIBUTING.md). Please report
security problems privately per [`SECURITY.md`](SECURITY.md), and read the
[`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md).

---

## License

Apache-2.0. See [`LICENSE`](LICENSE).

<div align="center">

**The agent brings the judgement. OpenWebHands brings the hands.**

</div>
