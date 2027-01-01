# Benchmark

Two SDKs, one machine, one Chrome, the same page and the same steps. Every number
below was measured here — nothing is quoted from anyone's documentation.

## What ran, and what could not

| | Version | Ran? |
|---|---|---|
| **openwebhands** | 0.42.0 | Yes — every row |
| **Stagehand, published v4** (`@browserbasehq/stagehand@4.5.0`) | 4.5.0 | **No.** It loads its own Chrome extension with `Extensions.loadUnpacked`. The browser in this environment is `chromium-headless-shell` (both `google-chrome` and `google-chrome-stable` are symlinks to it), a build with extensions stripped out. Verified three ways, below. |
| **Stagehand, published v3** (`@browserbasehq/stagehand@3.7.4`) | 3.7.4 | Yes — the local path, which drives Playwright directly and needs no extension |

So the head-to-head is against **v3.7.4**, their published line that runs a local
browser without an extension. The v4 rows are marked as unmeasurable rather than
guessed.

### Why v4 cannot start here, and why that is not a defect

Their v4 runs **inside** Chrome as a loaded extension: it needs the `Extensions`
CDP domain to install itself. The headless shell advertises the domain in
`/json/protocol` but does not register the command, so:

```
$ curl -s localhost:PORT/json/protocol | grep -c loadUnpacked     -> 1   (advertised)
$ CDP Extensions.loadUnpacked {path: "…/dist/extension"}
  -> {"code":-32601,"message":"'Extensions.loadUnpacked' wasn't found"}
$ chrome --headless=new --load-extension=…/dist/extension
  -> no chrome-extension:// target appears; the flag is ignored
```

The same result with `--enable-unsafe-extension-debugging`. On a machine with full
Google Chrome, v4 starts normally — this is a property of the container's browser,
not of their code.

Ours needs none of it: plain `Page`, `Runtime`, `Input`, `Network` and `Target`
commands, which every Chrome since forever has. That is the whole architectural
difference — same API, different mechanism — and it is why one of the two runs on a
headless shell.

`act`, `observe` and `extract` are **not** in the comparison table: on their side
those calls a model, and there is no API key here. Ours are measured, because ours
needs none.

## The machine and the method

- Chrome for Testing 158.0.8127.18, headless, `--no-sandbox --disable-dev-shm-usage`
- The same page for both: `fixtures/login.html` — a heading, an email field, a
  button — served over `file://`
- Three runs each, **median** reported
- Steps: launch → create → first page → goto → snapshot → click a button →
  evaluate → observe → act → extract → close
- Driver RSS is the SDK's own process (Node or the Go binary), sampled every 50 ms;
  Chrome is a child of both and is not counted

Reproduce ours:

```bash
BENCH_BIG_PAGE=/tmp/big.html go run ./apps/bench file:///abs/path/fixtures/login.html
```

## Results

| | openwebhands 0.42.0 | Stagehand 3.7.4 | |
|---|---|---|---|
| **Cold start → page loaded** | **1892 ms** | 4551 ms (init 4081 + goto 470) | **2.4× faster** |
| `goto`, browser already up | **153 ms** | 470 ms | **3.1× faster** |
| `click` on a button | **143 ms** | 316 ms | **2.2× faster** |
| `evaluate` an expression | **4.7 ms** | 80 ms | **17× faster** |
| `close` | 1002 ms | **309 ms** | **3.2× slower** |
| Driver process, peak RSS | **25 MB** | 194 MB | **7.8× less** |
| Install footprint | **18 MB** (one binary) | 104 MB `node_modules` + 94 MB Node | |
| Install time | **0 s** (or 14 s from source) | 33 s `npm install` | |
| Runtime needed | Chrome | Node 22+, npm, 231 packages | |

### Ours, in full

| Step | Median |
|---|---|
| Cold start → page loaded | 1892 ms |
| `goto` (warm) | 153 ms |
| `Snapshot`, 106-character tree | 11 ms |
| `Snapshot`, 100-row table (2129 characters) | 38 ms |
| `click` | 143 ms |
| `evaluate` | 4.7 ms |
| `observe` | 4.4 ms |
| `act` ("fill the email with …") | 371 ms |
| `extract` (typed struct) | 13 ms |
| `close` | 1002 ms |
| MCP: process start → initialized | 20 ms |
| MCP: → first page loaded | 1898 ms |
| MCP: → first snapshot | 1912 ms |

### Theirs, in full (v3.7.4)

| Step | Median |
|---|---|
| `init` (launch + Playwright connect) | 4081 ms |
| `goto` | 470 ms |
| `click` | 316 ms |
| `evaluate` | 80 ms |
| `close` | 309 ms |
| Page-level `snapshot` | not in this line — v4 has `page.snapshot()`, v3 does not |
| `act` / `observe` / `extract` | not measured: they need a model API key |

## The one number where we lose, and why

`close` is 1002 ms against their 309 ms. Ours waits for Chrome to exit on its own
before killing the process, because that is what lets Chrome flush a persistent
profile to disk; theirs disposes the context and returns. It is a deliberate trade —
losing a login on every run would be a worse bug than a second at shutdown — and it
is the only row where a caller waits on us.

## What this does not measure

- **Their v4 path**, which is the current release and the one with the three-tool
  surface. It could not run here at all.
- **Model-driven quality** — whether `act("click sign in")` finds the right thing.
  Ours answers deterministically and can be compared on correctness, but their
  answer needs a key and a provider, so any comparison would be of my key, not of
  their software.
- **Cloud** — Browserbase, proxies, session management: nothing to measure without
  an account.
- **Long sessions** — one page, one navigation. A 50-step workflow would mostly
  measure the browser, not the SDK.

## Complex website acceptance and public perception sweep

For a real-browser regression of new-tab activation (including a
`target=_blank rel=noopener` link and a delayed popup), HTTP error observation,
native partial-occlusion handling, covered-control refusal, and code-free MCP
tab/link recovery:

```sh
python3 scripts/navigation-smoke.py ./openwebhands
```

An opt-in public, read-only coverage sweep includes commerce, travel, developer,
education, media, news, maps, finance and public browser diagnostic pages:

```sh
python3 benchmarks/ab-runtime/complex-sites.py --binary ./openwebhands --out ./coverage-results
```

It records the exact CLI navigation and snapshot outputs, response status where
known, timing, and success/restriction/timeout classifications. It uses fresh
anonymous profiles and never clicks challenges, logs in, purchases, or attempts
detection evasion. Diagnostic results only describe what the public tests
reported; neither detection nor a successful navigation proves general
compatibility or actual task completion. Review raw logs for privacy before
public sharing. Use the controlled tests for correctness and independently
verified, multi-step agent tasks for task-completion claims.
