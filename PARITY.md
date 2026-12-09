# Parity with Stagehand

What is identical, what is not, and what "100%" would cost. Measured against
`browserbase/stagehand` at `v4-go` (their Go SDK) and `main` (v4), not from their
docs.

## The Go surface: 69 of 69

`comm` over the exported methods of `Stagehand`, `Browser`, `BrowserContext`,
`Page` and `PageLocator` on both sides, by name:

```
=== THEY HAVE, WE DON'T ===
(empty)
```

Eight were missing and are now implemented:

| Method | What it does | Note |
|---|---|---|
| `BrowserContext.Clipboard()` | `ReadText`, `WriteText`, `Clear`, `Copy`, `Cut` | `Paste` refuses: Chrome blocks a synthetic paste |
| `BrowserContext.SetDomainPolicy()` | allow/block lists, checked before every navigation | enforced on `Goto`; history navigation is checked after and left if blocked |
| `BrowserContext.GetDomainPolicy()` | returns the policy in force | |
| `Browser.Provider()` | `local` | `browserbase` does not exist in this build |
| `Browser.Origin()` | `launched` | `connected` would need an attach mode |
| `Browser.SessionID()` | `""` | a cloud session id, and there is no cloud |
| `Browser.Closed()` | whether it is closed | |
| `Page.Ref()` / `PageLocator.Descriptor()` | identity without resolving | title/URL are the last ones seen |

## Identical

| | Evidence |
|---|---|
| Response JSON — `{data, metadata}`, `action_description`, `input_tokens`, `cache.status` | `sdk/models_test.go` compares marshalled bytes |
| Snapshot text — `[0-3] button: Add to cart`, two-space indent, `[checked]`, `xpathMap`/`urlMap` | `sdk/snapshot_tree_test.go` compares the exact string |
| MCP facade — `run`, `snapshot`, `screenshot`, `{completed, url}`, their recovery strings | `-surface facade`; `scripts/mcp-smoke.py` |
| Option structs — `LocalBrowserLaunchOptions`, `CreateOptions`, `GetByRoleOptions`, `LocatorFilterOptions` … | same field names |
| Locator semantics — smallest-element text matching, deeper-on-tie, filter per step, zero-based `Nth` | `sdk/locator_chain_test.go`, `sdk/page_events_test.go` |

## Same surface, different engine

| | Theirs | Ours |
|---|---|---|
| `act` / `observe` / `extract` | an LLM decides; needs a provider key | deterministic matching over the page; no key, same answer twice, and an ambiguous instruction fails with `ErrNoMatch` instead of guessing |
| Code mode | runs in their extension service worker | runs inside the page: DOM events, no navigation, `page.goto` refuses |
| `onToolsAdded` / `onToolsRemoved` | pushed from the extension | polled once a second |
| `experimentalBatch` | a worker boundary with a page per batch | the callback and its page, no worker to be fast on |
| `Metrics` | real token accounting | zeros, because no inference runs |
| `Response.Body` | waits for the stream | waits for `Network.loadingFinished` |

## Not implemented

These are products, not methods:

- **Browserbase** — sessions, proxies, stealth, Search, Fetch, Functions, Templates, domain policy at the edge. `Provider()` says `local` and the factories do not exist.
- **The Chrome extension and the JSON-RPC transport** (83 protocol methods). We drive CDP directly, in process.
- **The model layer** — provider-agnostic generation, server-side caching with token accounting, self-healing, `SystemPrompt`.
- **Batches with a worker boundary.**
- **The TypeScript and Python SDKs.** Go only.
- **The 16 framework integrations** (claude-code, codex, cursor, mastra, vercel-ai, deepagents, gemini-cua, claude-cua, pi, eve, fx…).
- **The evals harness** and its datasets.
- **Playwright / Puppeteer / Selenium interop**, and `Clipboard.Paste`.
- **Iframe subtrees nested inside the snapshot tree** — we list frame controls in `Observe` with `deep:` selectors instead.

## Ours, and not theirs

Kept deliberately; say so rather than pretend otherwise.

- Deterministic `act`/`observe`/`extract` — the reason it needs no key.
- `deep:` locators for controls inside iframes and shadow roots.
- `-surface full` (nine MCP tools) alongside `-surface facade` (their three).
- `doctor`, `init`, and `apps/demo`.
- `RunCode` as a page method, and `Page.SnapshotTree` where their Go SDK has `Page.Snapshot`.

## What 100% would cost

| Bucket | Work |
|---|---|
| Browserbase + extension + JSON-RPC | months: a second transport, a service worker, cloud session management |
| Model layer + caching | weeks: provider clients, prompt construction, cache keys, token accounting |
| TypeScript and Python SDKs | weeks each, or generate from the protocol schema |
| Integrations + evals | days each, and they need their hosts to exist |
| Remaining gaps above | a week |

The surface is done. What remains is the platform underneath it, and that is a
different project from a browser an agent can drive.
