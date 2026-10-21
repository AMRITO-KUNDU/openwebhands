# openwebhands — Design: a browser for LLMs

## 1. What this is

`openwebhands` is a **browser for LLMs**: a single, self-hostable binary that gives
any AI agent — Claude Code, Codex, Cursor, or a custom one — the ability to move
around the web the way a person does: navigate across pages, read to understand,
fill in forms, and get past the messy parts of real sites. It is not a scraper and
not a test framework. It is the browser layer an agent reaches for.

Three properties define the product:

1. **Token-cheap.** The agent should never pay for a full DOM or a screenshot when
   a short, structured summary will do.
2. **Navigation-first.** Reading one page is table stakes. The value is *getting
   somewhere* — multi-step flows, forms, follow-ups across pages.
3. **Portable and resilient.** One binary, deployable anywhere (laptop, container,
   CI, a Go service), that keeps working when a page is slow, changes shape, or
   needs the user's own logged-in session.

## 2. Design principles

- **Cheap by default.** Every tool returns the smallest useful payload. Text is
  capped; interactive elements are a flat indexed list; after an action we return
  only what changed.
- **Deterministic references.** The agent refers to elements by a stable handle,
  never by authoring a selector or reading pixels.
- **Signal over sleep.** Waits are conditions, not fixed delays.
- **Be the human's browser.** The most reliable way to browse like a human is to
  *use the human's browser* — attach over CDP to their signed-in Chrome, so logins,
  cookies, and 2FA already work.
- **One binary.** No Node, no Python runtime on the deployment target.

## 3. Architecture

```
MCP client / CLI / HTTP
        │
        ▼
  protocol layer        plugins/protocol-mcp (stdio MCP server)
        │
        ▼
  kernel (Bus)          events: action.after, navigate.after
        │
        ├── mapper          plugins/mapper-zerodom   page → indexed elements / text
        ├── dispatcher      plugins/action-*         fill / click / navigate
        └── observer        plugins/observer-network bus subscriber
        │
        ▼
  browser backend       plugins/browser-lightpanda  go-rod over CDP
        │
        ▼
  Chrome / Chromium / Lightpanda  (local or remote, over CDP)
```

`contracts/` holds the interfaces; `kernel/` the plugin lifecycle and event bus;
`apps/cli` wires them. The browser backend speaks Chrome DevTools Protocol, so it
can launch a fresh browser *or* attach to one that is already running
(`CDP_URL=ws://127.0.0.1:9222`) — the same mechanism that lets it drive the user's
real, logged-in Chrome.

## 4. The token model (the core)

This is where a browser for LLMs wins or loses.

- **`browser_map`** returns only interactive elements, as a flat numbered list:
  `[3] textbox 'Email'`. Not nested JSON, no attributes the agent didn't ask for.
  Target: under ~500 tokens for a typical page.
- **`browser_read`** returns the page's *text*, capped (`max_chars`, default 8000)
  and pageable (`offset`), so an agent can understand a long page without
  ingesting all of it. Reading is what enables navigation decisions.
- **Delta after action.** After `click`/`fill`/`navigate`, the ideal response is
  the *change* (added/removed elements, new URL), not the whole page again.
  `contracts.PageDelta` is the mechanism; wiring it into every action response is
  on the roadmap.
- **Budgets.** Every payload carries a token estimate so the host can budget.

## 5. Capability surface

Implemented (v0.12):

| Tool | Purpose |
|------|---------|
| `browser_navigate` | Go to a URL |
| `browser_read` | Read page text (capped, pageable); prefers the engine's native Markdown |
| `browser_snapshot` | Accessibility tree as compact text (roles + names) |
| `browser_map` | List interactive elements (indexed) |
| `browser_fill` | Fill a field by handle |
| `browser_click` | Click an element by handle |
| `browser_wait` | Wait for a JS condition (resilience) |
| `browser_back` / `browser_forward` | History navigation |
| `browser_reload` | Reload |
| `browser_select` | Select a dropdown option by text or value |
| `browser_check` | Set a checkbox or radio |
| `browser_upload` | Set files on a file input |
| `browser_submit` | Submit the enclosing form |
| `browser_tabs` | list / open / switch / close tabs |
| `browser_storage_save` / `browser_storage_load` | Persist and restore a session (cookies + localStorage) |
| `browser_totp` | Current 2FA code from a base32 secret |
| `browser_eval` / `browser_assert` / `browser_extract` | Run JS, verify a condition, extract fields |
| `browser_find` | Locate elements by text / regex / role; returns refs |
| `browser_screenshot` / `browser_pdf` | Capture the page as PNG or PDF |
| `browser_console` / `browser_network` / `browser_dialogs` | What the page did (watchdog) |
| `browser_emulate` | Device metrics, locale, timezone, geolocation, colour scheme, offline |
| `browser_block` | Drop requests matching URL patterns (determinism) |

Actions return a **delta-only response**: after a click, fill, navigate, select,
check, upload or submit, the result carries just what changed (added, removed and
changed elements, plus the URL transition) rather than the whole page again.

Plugins also provide observability: `observer-metrics` exposes Prometheus
`/metrics` and `/healthz` with per-tool call counts, latency and token totals;
`observer-network` logs bus events.

The browser connects **lazily** on first use, so the server starts and answers
`tools/list` before a browser is reachable. `browser_snapshot` handles are
clickable: elements are resolved by ARIA role + accessible name, which survives
DOM churn (the re-resolve resilience item).

The CLI mirrors the tool surface (`openwebhands find|emulate|pdf|block|…`). A
Unix-socket daemon (`openwebhands serve`) lets many commands share one browser, and
`openwebhands mcp-http` serves the same tools over MCP Streamable HTTP so many
agents can share one daemon — and each client gets its own **workspace** (tab +
mapper + refs + dispatcher), so they never tread on each other. The same engine is
also an embeddable **Go SDK** (`openwebhands/sdk`), so Go services can drive a
browser in-process.
Human handoff is `openwebhands ask "<question>"`.

Deep locators: `map` and `find` see into open shadow roots and iframes —
including cross-origin ones, descended at the CDP level — and `deep:[...]`
handles resolve to a real element, so ordinary mouse and keyboard actions work
inside them.

Roadmap: full request mocking (route/stub, beyond `browser_block`), and the
verified benchmark number — deferred while the project is built in the dark.

## 6. Resilience model

What "bulletproof" means here — reliability against real sites, not evading
security controls:

- **Attach to a live session.** Reusing the user's Chrome means SSO, cookies, and
  2FA are already satisfied.
- **Waits, not sleeps.** `browser_wait` blocks on a real condition.
- **Re-resolve elements.** Handles are re-resolved by role + name on each use, so
  a re-rendered page doesn't break a flow.
- **Retries and reconnects.** Transient CDP/network failures are retried; the
  browser connection is re-established rather than the process dying.
- **Verification.** Actions report what changed so the agent can confirm, not
  assume.
- **Watchdogs (planned).** Background subscribers on the event bus for crashes,
  popups, downloads, and dialogs — the pattern that makes long runs stable.

Explicitly **out of scope**: defeating bot-detection or CAPTCHAs. That is an arms
race that violates sites' terms and breaks continuously. The supported answer is
session reuse and human handoff.

## 7. Deployment

- **One static binary.** `go build -o openwebhands ./apps/cli`. No runtime deps.
- **MCP over stdio** (default) and a **CLI + daemon** surface for coding agents.
- **HTTP transport** on the roadmap for shared, long-running servers.
- **CLI + skill (done).** `openwebhands serve` runs a daemon that owns the browser
  session; `openwebhands open|snapshot|map|click|fill|...` are thin commands. A
  `skills/openwebhands/SKILL.md` tells Claude Code / Codex when to reach for it.
  The framework holds the hard parts — session, waits, element resolution, stable
  refs — so the agent just clicks and fills, the way a human does.
- **Docker** included; `config.yaml` + environment variables for configuration.
- **Anywhere a browser endpoint is reachable**, local or remote, over CDP.

## 8. Security & ethics

- Runs with the user's own session only by the user's own configuration.
- Domain allow/block lists, per-domain sensitive data, and screenshot-free
  operation are on the roadmap.
- No detection evasion, no CAPTCHA solving.

## 9. Roadmap

- **v0.2 (done):** builds clean; navigation (back/forward/reload), `browser_read`,
  `browser_wait`, token-capped reads.
- **v0.3 (done):** delta-only action responses; full form tools; tabs; re-resolve handles.
- **v0.4:** `browser_extract` with schema; HTTP transport; CLI + skill; attach to
  an existing Chrome profile.
- **v1.0:** watchdogs, domain policy, observability (metrics/logs), benchmarks
  published, stable tool surface.

## 10. How we measure success

- **Tokens per completed task** (lower is better) — the headline metric.
- **Task success rate** on a fixed set of multi-page + form tasks.
- **Latency per step** and **cost per task**.
- **Steps to completion** for a given flow.

## 11. The boundary — a browser *for* agents, not an agent

This is the defining constraint of the project, and it is enforced, not just
aspired to (Article XIII). The framework owns the *how*; the caller owns the
*what* and the *why*.

| The framework owns (our job) | The caller owns (not our job) |
|---|---|
| Page state: DOM, accessibility tree, refs | Deciding which element to act on next |
| Waits, retries, re-resolution after re-render | Decomposing a goal into steps |
| Session, cookies, storage, 2FA primitives | Choosing when to use a credential |
| Observation: console, network, dialogs | Judging whether the result is correct |
| Transport: MCP, CLI + daemon, skill | The agent loop itself |
| Cheap, structured, deterministic output | The reasoning that consumes it |

A "browser agent" decides what to do next. We are the thing it decides *with*.
Every capability must be a primitive the caller composes — never a decision we
make on its behalf. If a feature needs to choose the next action, it is out of
order, however impressive it would look in a demo.

Corollary: an `Agent`, `Task` or `Result` type has no place in `contracts`. The
extension point for anyone who wants to build an agent on top is the Tool API —
`Browser`, `Tab`, `PageMapper`, `ActionDispatcher`, `Observer` — not a hook we
provide for running goals. A test enforces this (`contracts/boundary_test.go`).
