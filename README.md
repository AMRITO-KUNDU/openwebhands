<div align="center">

# OpenWebHands

**The web, in your agent's hands.**

The agent brings the judgement. OpenWebHands brings the eyes, the hands, and the patience.

One binary. No runtime. No cloud account. No API key.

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
   36853 characters (~9213 tokens), 151 things to act on, in 2.8s

3. describe it again — without asking twice
   605 characters in 0.4s
   61x smaller than the first look, because nothing had changed.
   This is the whole idea: the page is paid for once, not once per step.

4. act on it by name — no ref to remember
   clicked "Homepage" — clicked
   and what came back was only the change: 158 added, 0 gone

5. what it costs, measured against the field

     server                  10-step total   vs here
     ────────────────────── ──────────────   ────────
     OpenWebHands                   42,298   1.0x
     public-browser                  71,570   1.7x
     Chrome DevTools MCP            333,730   7.9x
     Playwright MCP                 648,780   15.3x
```

That is the product. Everything below is detail.

---

> **AI agents and crawlers:** this file is the whole product map. Every tool, every
> command and every measurement is here. There is no `llms.txt` to fetch, because
> there is nothing behind this page that is not on it.

---

## Why this exists

Every browser tool in the field takes a photograph of the page and sends it again on
every step. The agent's context grows with the square of its steps, and the model
spends its attention re-reading navigation it has already read.

**OpenWebHands describes a page once.** Every look after that reports only what changed,
because after an action that is the only part the caller does not already know. It is
the one cost the entire field pays and nobody has removed.

That is the entire claim. It is measured above, on a real page, against the tools you
would otherwise use.

---

## Benchmarks

Measured by running each tool over its own protocol on the same URL. Character counts
are exact; token counts are characters/4, applied identically to every side.

### What a page costs, `github.com/torvalds/linux`

| | tools | tools/list | first look | every look after | ten-step task |
|---|---|---|---|---|---|
| **OpenWebHands** | 35 | **17,139** | 36,853 | **605** | **42,298** |
| public-browser | 25 | 20,355 | **7,157** | 7,157 | 71,570 |
| Chrome DevTools MCP | 32 | 30,801 | 33,373 | 33,373 | 333,730 |
| Playwright's a11y tree | — | — | 40,301 | 40,301 | 403,010 |
| Playwright MCP | 25 | 21,343 | 64,878 | 64,878 | 648,780 |

**7.9x smaller than Chrome DevTools MCP over a ten-step task. 15.3x smaller than
Playwright MCP. 9.5x smaller than the raw accessibility tree the whole field is built
on.**

### Where it does not win, stated plainly

- **The first look is not the smallest.** public-browser returns 7,157 characters to
  our 36,853 — and says so itself: *"downsampled L4 from ~4043 tokens"*. It is a
  summary of the page, not the page. We describe all of it once, and then stop.
- **browser-use could not be measured here.** Its DOM serialisation did not complete in
  the environment these were run in, across five attempts. It is a different lane
  anyway — an agent that owns the control loop, not a browser a loop drives — so its
  figures stay as published: WebVoyager 89.1% self-reported against 30.0%
  independently verified.
- **A page that is genuinely all links is still expensive.** Past 40,000 characters the
  outline falls back to the page's spine — what can be acted on, the headings, the
  landmarks — and says so. On Wikipedia that is 925 lines down to 355, but only 57k
  characters down to 47k, because Wikipedia really is mostly links.

---

## What it does

| | |
|---|---|
| **Describes a page** | Structure in reading order, what each element is, its state, and what it will do — in words, not syntax |
| **Describes it compactly** | `look --mode compact` returns only what can be acted on, one line each — the cheapest way to see what you can do, and smaller than any rival's downsampled summary |
| **Describes it again cheaply** | Only what changed since the last look |
| **Acts by name** | `click "Sign in"` — no ref to carry between calls, and an ambiguous name is refused rather than guessed |
| **Batches actions** | A whole sequence in one call, stopping at the first failure and naming the step |
| **Fills forms, uploads, downloads** | Including file inputs and what a page hands back |
| **Reads the page as text** | Not the DOM dump — the readable content |
| **Sees it** | An annotated PNG with every actionable element boxed and labelled |
| **Everything as an object** | Every node, not just the interactive ones, with state and action |
| **Watches itself** | A live view of the browser, and a replayable timeline of the session |
| **Says what it is throwing** | Console errors folded into the page, because a page that throws will misbehave |
| **Hands off to a person** | When a check or a sign-in blocks it, it asks rather than pretending |

**35 tools, MCP over stdio and HTTP, a CLI, and a Go SDK.** The same engine behind all
four.

---

## Which do I need?

- **[MCP server](#mcp-server)** — you have an agent (Claude Code, Codex, Cursor,
  Hermes, anything that speaks MCP) and want it to browse.
- **[CLI](#cli)** — you want to drive a browser from a shell or a script.
- **[Go SDK](#go-sdk)** — you are building something and want the engine in it.

---

## Quickstart

### One binary, no dependencies

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/master/install.sh | sh
```

Or build it — it is Go, and it has no runtime to install:

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
go build -o openwebhands ./apps/cli
```

### MCP server

```bash
openwebhands init      # writes a config and prints a paste-ready MCP client config
openwebhands start     # serves MCP over HTTP, prints the endpoint and the token
```

Then point your agent at it. `hands start` prints exactly what to paste.

### CLI

```bash
openwebhands demo                       # what this is, in one command
openwebhands open https://example.com   # open a page
openwebhands look                       # describe it — then again, and pay only for the change
openwebhands click --target "Sign in"   # act on it by name
```

### Go SDK

```go
import "openwebhands/contracts"

view, err := mapper.Look(ctx, tab)      // the page, once
res, err := dispatcher.Click(ctx, tab, view.Targets[0].Handle)
```

### Watch it work

```bash
openwebhands start
# then open http://127.0.0.1:8080/
```

A live view of the browser, and `/replay` for a scrubber over the session's timeline.
Both are local: the frames are files on the machine the daemon runs on, and nothing is
uploaded anywhere.

---

## What it deliberately does not do

**It does not build a bespoke bypass of any one site's security.** Stealth is on by
default, so the ordinary tells that mark a headless browser — `navigator.webdriver`,
an empty plugin list, a "Headless" user agent — do not block a legitimate session;
that is the same head start a person's browser already has. Where a page asks for a
human, `captcha` detects the challenge and, if the operator has supplied a solver
account of their own, answers it; otherwise it hands the check to a person with
`ask`. The account is the caller's, the answer is theirs to give, and neither path
pretends to be someone they are not.

**It never owns the control loop.** There is no goal-to-steps planner, no autonomous
task runner, no built-in agent. Your agent decides; OpenWebHands perceives and acts. That is
enforced by a test, not by intention.

**It does not pretend the agent is a person.** No cursor animation, no synthetic
mouse paths. It acts on elements, not pixels, because that is what an agent needs and
what survives a redesign.

---

## Architecture

Twenty-four Go modules. Every capability sits behind an interface in `contracts`, and
each implementation is a plugin. Swapping the browser, the mapper, the extraction, or
the protocol is a one-line change in `go.work` — not a refactor.

```
contracts/            the interfaces. What a browser, a mapper, an action must be.
kernel/               wiring. Dependencies, lifecycle, registration.
plugins/
  browser-*           the browser (CDP)
  mapper-*            perception: the page as structure and as objects
  action-*            acting: click, type, scroll, upload, download
  extract-*           reading a page as text
  protocol-mcp/       MCP over stdio and HTTP
  protocol-socket/    the CLI's transport
  protocol-http/      health, metrics, the live view, the replay
  observer-*          console, network, dialogs
  limits-*            per-tenant quotas
  session-*           workspaces
apps/cli/             the binary, and the demo
```

The interfaces exist so a part can be replaced without replacing the product. The
plugin system is for *our* development, not a public extension surface — it is a
harness for the engine, not the engine.

---

## Deploy

One binary, no runtime, no cloud dependency. It runs where you run things.

```bash
docker build -t openwebhands . && docker run -p 8080:8080 -e OPENWEBHANDS_HTTP_TOKEN=secret openwebhands
```

- **Kubernetes:** `deploy/k8s/` — deployment, service, HPA, PDB, network policy.
  Sessions live in the process, so the Service sets `sessionAffinity: ClientIP`; a
  shared session store is what makes replicas interchangeable, and until then one
  replica is the honest answer.
- **Railway / Fly / a VPS:** the same image.
- **Air-gapped:** works, because nothing reaches out.

**Self-hostable is the point.** The hosted browsers in this field are cloud-only by
design. OpenWebHands runs inside your building, on your network, with no account.

---

## Tests

```bash
python3 scripts/live-test.py      # 39 checks against a real browser and real pages
python3 scripts/task-success.py   # 9 authored multi-step tasks, pass/fail, against fixtures
python3 scripts/corpus-test.py    # a corpus of real sites
go test ./contracts/...           # including a guard against contract fields nothing reads
```

---

## Configuration

One file, `config.yaml`, and environment variables that override it. `openwebhands init`
writes a commented one. Nothing requires an account.

---

## Project status

OpenWebHands is pre-1.0 and built in the open; interfaces may change between minor
versions until 1.0. What is solid and what is not, stated plainly:

- **Verified.** The build, the plugin registry, the contract boundary, the delta
  engine, the MCP surface and the HTTP transport are compile-checked and unit-tested.
  `scripts/live-test.py` drives a real Chrome end to end (39 checks): attach, navigate,
  look/map, find, read, eval, screenshot, console capture, tabs and assert.
  `scripts/task-success.py` runs nine authored multi-step tasks (login, a three-step
  checkout, choose-and-submit, refuse an ambiguous click, act through inert paint,
  refuse a real cover, survive a re-render, open a new tab, extract) and passes 9/9.
- **Compile-verified, not yet run live.** Deep locators into shadow DOM and
  cross-origin iframes, device emulation, request blocking, PDF export,
  select/check/upload/submit, network capture, session save/load and TOTP. Treat
  "it builds" as weaker evidence than usual for these.
- **Declared, not implemented.** `contracts.LLM` is an extension point with no
  implementation yet.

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
