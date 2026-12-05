# Stagehand v4 vs openwebhands — features, pipelines, tools

Sources: `browserbase/stagehand` at `main` (v4) and branch `v4-go` (their Go SDK),
plus this repository at `f2f0633`. Counts are from the trees, not from the docs.

---

## 1. Bottom line

We copied their **API surface and response JSON** and kept our own **engine**. What
that buys: a Go caller ported from Stagehand compiles and reads identical results.
What it does not buy: their pipeline. Stagehand is a **driver-plus-inference
platform** — an extension-hosted browser service, an LLM layer, a cache, and a
cloud. Ours is **one binary with a deterministic engine** and no model.

So: same front door, different building. They have far more features; we have a
much smaller one and a few things they do not ship.

---

## 2. Their pipeline

```
your code (TS / Python / Go)
   │  SDK call: client.Act(...), page.Locator(...).click(), ...
   ▼
JSON-RPC client  ── 83 methods, snake_case on the wire  ──►  transport
   │                                                          ├── local  → Chrome extension (service worker)
   │                                                          └── cloud  → Browserbase
   ▼
extension/service-worker.ts → rpcRouter.ts → controllers/
   ├── stagehandController  → services/actService · observeService · extractService
   │        │                       │
   │        │                       └── services/llmService → llm.generate  ──┐
   │        │                                                                  │ request goes BACK to the client,
   │        │                                                                  │ so the API key never leaves it
   │        └── services/cacheService  → cache HIT/MISS + tokens saved        │
   │        └── services/resultUsage    → token accounting per call           │
   ├── pageController   → page.goto / screenshot / pdf / evaluate / on / wait_for_*
   ├── locatorController→ locator.click / fill / type / is_visible / count / ...
   ├── contextController→ pages, cookies, clipboard, domain policy, init scripts
   └── responseController → body, headers_array, security_details, server_addr
   ▼
Chrome DevTools Protocol  →  Chrome (local) or Browserbase (cloud)
```

Three things define their pipeline:

1. **The browser lives behind an RPC boundary.** That is why an extension can
   drive the browser you are already signed into, and why Browserbase can drive a
   browser you cannot reach.
2. **Inference is a round trip, not a library.** `act`/`observe`/`extract` ask the
   client to run the model (`llm.generate`), so the SDK owns provider choice and
   keys while the extension owns the page.
3. **Everything is observable.** Page events, logs and metrics come back as
   JSON-RPC notifications; `page.on(...)` subscribes.

## 3. Our pipeline

```
your code (Go)                          an agent (Claude Code, opencode, …)
   │  SDK call                                │  MCP tool call
   ▼                                          ▼
sdk/  (Stagehand's surface)  ◄────────  plugins/protocol-mcp  (7 tools, thin adapter)
   │
   ├── snapshot  → plugins/mapper-dom   one JS eval → []Action with absolute XPaths
   ├── match     → sdk/match.go + sdk/engine.go   deterministic ranking, no model
   ├── execute   → plugins/actions      one Action → done
   └── driver    → plugins/browser-cdp  launch/attach, tabs, input, frames
   ▼
Chrome DevTools Protocol → Chrome (local only)
```

Differences that matter: **no RPC hop** (everything is in one process), **no
extension**, **no inference**, **no cache**, **no cloud**. A snapshot is one
`Runtime.evaluate` against the page; an action is one CDP input event through the
driver's retry/actionability path.

---

## 4. Feature matrix

Legend: ✅ have · 🟡 partial or different · ❌ absent

### 4.1 Browser and lifecycle

| Feature | Stagehand | Ours |
|---|---|---|
| Launch local Chrome | ✅ `LaunchLocalBrowser` | ✅ same name/options |
| Launch with persistent profile | ✅ `UserDataDir`, `PreserveUserDataDir` | ✅ `UserDataDir` (preserve refused) |
| Custom executable | ✅ | ✅ |
| Extra Chrome args | ✅ `Args`, `IgnoreDefaultArgs` | ✅ `Args` (ignore-defaults refused) |
| Proxy (server/user/pass/bypass) | ✅ | 🟡 server only |
| Viewport / device scale / touch / locale | ✅ | 🟡 viewport + locale; DSF and touch refused |
| Downloads path, accept downloads | ✅ | ❌ refused by name |
| Devtools flag | ✅ | ❌ refused by name |
| `ChromiumSandbox` | ✅ | ✅ |
| Attach to a running browser | 🟡 via Browserbase/extension | ✅ `Mode: attach` in the driver (not on the surface) |
| **Drive the browser you're signed into (extension)** | ✅ | ❌ |
| **Browserbase cloud** | ✅ `LaunchBrowserbase`, sessions, proxies, stealth | ❌ |
| Multiple pages / contexts | ✅ | ✅ pages, one context |
| Cookies, storage state | ✅ `context.cookies/add/clear` | ❌ no surface |
| Clipboard (read/write/copy/cut/paste/clear) | ✅ | ❌ |
| Domain policy (allow/deny) | ✅ | ❌ |
| Extra HTTP headers, init scripts | ✅ | ❌ |

### 4.2 Page and navigation

| Feature | Stagehand | Ours |
|---|---|---|
| `goto` / `reload` / `back` / `forward` | ✅ returning `*Response` | ✅ same signatures |
| `url` / `title` | ✅ | ✅ |
| `evaluate` | ✅ `json.RawMessage` | ✅ same |
| `screenshot` (type/quality/clip/full/mask) | ✅ | 🟡 PNG only, full-page flag |
| **`pdf`** | ✅ | ❌ |
| `set_viewport_size` | ✅ | ❌ |
| `wait_for_load_state` / `selector` / `timeout` / `function` | ✅ | 🟡 first three; no `wait_for_function` |
| `click`/`hover`/`type`/`key_press`/`drag_and_drop`/`scroll` on the page | ✅ | 🟡 click, hover, type, key_press; no drag/drop or scroll |
| **Page events** (`page.on/off`: console, network, dialog, frame) | ✅ | ❌ |
| `cdp_event` raw subscription | ✅ | ❌ |

### 4.3 Locators

| Feature | Stagehand | Ours |
|---|---|---|
| `Page.Locator(selector)` (CSS or XPath) | ✅ | ✅ |
| `click` / `fill` / `type` / `press` / `hover` | ✅ | ✅ |
| `text` / `inner_text` / `text_content` / `inner_html` | ✅ | 🟡 `Text`/`InnerText`; no inner_html/text_content |
| `input_value` | ✅ | ✅ |
| `is_visible` / `is_checked` / `count` | ✅ | 🟡 visible + count; no is_checked |
| `check` / `uncheck` / `select_option` | ✅ | ✅ |
| `set_input_files` (upload) | ✅ | ❌ on the surface |
| `wait_for` | ✅ | ✅ |
| `highlight` / `centroid` / `scroll_to` / `send_click_event` | ✅ | ❌ |
| Locator chaining, `getByRole` and friends | ✅ Playwright-shaped | ❌ one selector per locator |

### 4.4 The Stagehand verbs

| Feature | Stagehand | Ours |
|---|---|---|
| `act(instruction)` | ✅ LLM picks the element | ✅ deterministic match |
| `act(action)` deterministic | ✅ `ObservedAction` | ✅ same |
| **Self-healing** | ✅ re-resolves a stale target with the model | 🟡 driver retries; no model-driven heal |
| `observe(instruction)` | ✅ LLM ranks | ✅ deterministic ranking over the page's own words |
| `extract(instruction, schema)` | ✅ LLM fills it | 🟡 label matching; omits what it cannot find |
| `Extract[T]` generic | ✅ | ✅ same |
| `variables` (`%name%`) | ✅ | ✅ substituted locally |
| `metrics()` | ✅ real token counts | 🟡 exists, always zero |
| **Cache** (`cache.status` HIT/MISS, `tokens_saved`) | ✅ server-side | ❌ always `DISABLED` |
| `agent()` | ❌ removed in v4 | ❌ removed to match |
| `DOMSettleTimeoutMs`, `SelfHeal`, `SystemPrompt`, `Model` | ✅ honoured | 🟡 accepted, only timeout read |
| Batches (`ExperimentalBatch`, callback batches) | ✅ | ❌ |
| `LLMGenerateFunc` (caller-supplied generation) | ✅ | 🟡 type exists, never called |

### 4.5 Agent-facing surfaces

| Surface | Stagehand | Ours |
|---|---|---|
| **MCP server** | 🟡 3-tool facade in `integrations/core`: `run`, `snapshot`, `screenshot` (+ `session_info`) | ✅ 7 tools: `act`, `observe`, `extract`, `goto`, `locator`, `screenshot`, `page` |
| **Code mode** — agent writes Playwright JS, host executes it | ✅ the `run` tool's primary mode | ❌ deliberately: no eval surface |
| CLI | ✅ `browse`, ~31 commands, its own skill | 🟡 5 commands: `mcp`, `doctor`, `init`, `version`, `help` |
| Framework integrations | ✅ 16 dirs: claude-code, codex, cursor, mastra, vercel-ai, deepagents, gemini-cua, claude-cua, eve, fx, pi, middleware… | ❌ |
| SDKs | ✅ TypeScript, Python, **Go** | ✅ Go |
| Skills / templates / Browse.sh discovery | ✅ | ❌ |
| Evals harness in-repo | ✅ `packages/evals` | ❌ |

### 4.6 Platform

| Feature | Stagehand | Ours |
|---|---|---|
| Languages of the core | TS + Python + Go (three implementations of the protocol) | Go only |
| Runtime needed | Node 24 / Python / Go + extension | one static binary |
| Protocol | 83 JSON-RPC methods, versioned, schema-generated | none (in-process) |
| Cloud APIs (Search, Fetch, Functions, Templates) | ✅ | ❌ |
| Iframes (out-of-process) + **closed** shadow DOM in snapshots | ✅ | ❌ open DOM only |
| WebMCP (page-exposed tools) | ✅ | ❌ (driver can; surface cannot) |
| Tracing / instrumentation / structured logs | ✅ | 🟡 stderr logs |
| Docs site content in-repo | ✅ `packages/docs` | 🟡 README + AGENTS + CHANGELOG |

---

## 5. Their tools, in full

**Protocol: 83 JSON-RPC methods** — `stagehand.*` 8 (`init`, `close`, `act`,
`observe`, `extract`, `metrics`, `callback_batch`, `log`); `page.*` 30 (`goto`,
`reload`, `go_back`, `go_forward`, `url`, `title`, `evaluate`, `screenshot`, `pdf`,
`click`, `hover`, `type`, `key_press`, `drag_and_drop`, `scroll`, `close`,
`snapshot`, `on`, `off`, `event`, `cdp_event`, `set_viewport_size`,
`set_extra_http_headers`, `add_init_script`, `wait_for_selector`,
`wait_for_load_state`, `wait_for_timeout`, `wait_for_function`, `webmcp_*` ×3);
`locator.*` 17 (`click`, `fill`, `type`, `hover`, `count`, `is_visible`,
`is_checked`, `input_value`, `inner_text`, `inner_html`, `text_content`,
`select_option`, `set_input_files`, `scroll_to`, `highlight`, `centroid`,
`send_click_event`); `context.*` 17 (pages, active page, new page, cookies ×3,
clipboard ×6, domain policy ×2, init script, headers); `response.*` 6;
`browserbase.*` 2; `llm.generate` 1.

**MCP facade: 4 tools** — `run` (Playwright JS *or* a batch of snapshot actions),
`snapshot`, `screenshot`, `session_info`.

**`browse` CLI: ~31 commands** — `open`, `snapshot`, `click`, `fill`, `type`,
`press`, `select`, `get`, `is`, `screenshot`, `upload`, `wait`, `back`, `forward`,
`reload`, `tab`, `viewport`, `highlight`, `eval`, `cdp`, `network`, `mouse`,
`functions`, `templates`, `cloud`, `skills`, `cursor`, `daemon`, `doctor`,
`status`, `stop`.

**Integrations: 16 packages** — claude-code, claude-cua-sdk, codex, cursor, eve,
fx, gemini-cua-sdk, mastra, middleware, pi, pi-sdk, deepagents, deepagents-sdk,
vercel-ai, core, README.

---

## 6. Our tools, in full

**MCP: 7 tools**

| Tool | Arguments | Returns |
|---|---|---|
| `act` | `instruction` or `action{selector,description,method,arguments}`, `variables`, `timeout` | `ActResult` `{data,metadata}` |
| `observe` | `instruction?`, `selector?`, `variables?` | `ObserveResult` `{data:[Action],metadata}` |
| `extract` | `instruction`, `schema`, `selector?` | `ExtractResult` `{data,metadata}` |
| `goto` | `url`, `wait_until?`, `timeout?` | `{url,status,status_text}` |
| `locator` | `selector`, `method` (click, fill, type, press, check, uncheck, select, hover, wait, text, value, visible, count), `arguments`, `timeout` | `{ok,result}` |
| `screenshot` | `full_page?` | PNG |
| `page` | `action` (back, forward, reload, url, title, pages, new_page, active_page, close), `index?` | `{url,title,page_id}` |

**Go SDK: 58 methods**

- `Stagehand` (6): `Act`, `Observe`, `Extract`, `Metrics`, `Close`, `Browser`, `Initialized`
- `Browser` (2) + `BrowserContext` (5): `Context`, `Close` · `Pages`, `NewPage`, `ActivePage`, `SetActivePage`, `Close`
- `Page` (19): `Goto`, `Reload`, `GoBack`, `GoForward`, `URL`, `Title`, `Locator`, `Click`, `Hover`, `Type`, `KeyPress`, `Evaluate`, `Screenshot`, `WaitForSelector`, `WaitForLoadState`, `WaitForTimeout`, `PageID`, `Close`
- `PageLocator` (14): `Click`, `Fill`, `Type`, `Press`, `Clear`, `Check`, `Uncheck`, `SelectOption`, `Hover`, `Text`, `InnerText`, `InputValue`, `IsVisible`, `Count`, `WaitFor`, `Selector`
- `Response` (10): `URL`, `Status`, `StatusText`, `OK`, `Headers`, `AllHeaders`, `Body`, `Text`, `JSON`, `Finished`
- Package functions (5): `LaunchLocalBrowser`, `Create`, `Extract[T]`, `ActInstruction`, `ObservedAction`
- 30 exported types, `Action`/`ActResult`/`ObserveResult`/`ExtractResult`/metadata
  identical to theirs; `Version`.

**CLI: 5 commands** — `mcp` (default), `doctor`, `init`, `version`, `help`.

**Plugins: 4** — `mapper-dom` (snapshot), `actions` (runner), `browser-cdp`
(driver), `protocol-mcp` (transport), behind a `kernel.Registry` with manifests and
ordered lifecycle. Eight modules total in the workspace.

---

## 7. What we have that they don't

Honest list — it is short, and two of the four are packaging:

1. **A discrete-tool MCP server over the SDK verbs.** Theirs is code mode: the
   agent writes Playwright JS into `run`. Ours gives seven named tools whose results
   are typed structs. For an agent that cannot execute arbitrary code, ours is the
   safer shape; for a strong agent, theirs is more capable per call.
2. **No model, no key, no cost, works offline.** `act`/`observe`/`extract` are
   deterministic, so there is nothing to provision and nothing to bill.
3. **One static binary, no Node/npm/Python and no extension to install.**
4. **`init` + `doctor` + `install.sh` with checksum verification** as the whole
   setup story, and a `doctor` that drives a real page rather than checking versions.

Everything else in our tree exists in theirs, and usually with more behind it.

## 8. What they have that we don't

Grouped by how much it would cost us:

**Cheap to add (a week each, roughly)**
- `page.pdf`, `set_viewport_size`, `add_init_script`, `set_extra_http_headers`
- locator `inner_html`, `text_content`, `is_checked`, `set_input_files`, `highlight`, `centroid`, `scroll_to`
- `wait_for_function`, page-level `drag_and_drop` and `scroll`
- response `headers`, `body` (needs a network interceptor)
- cookies on the context
- iframe + shadow-DOM traversal in the snapshot (the driver already has `DeepScan`)

**Real projects**
- **The extension transport** — drive the browser you are already signed into, with
  no debug port. This is their single biggest practical advantage for local agents.
- **The LLM layer** — provider-agnostic generation, self-healing, `SystemPrompt`,
  cache-aware retries. Without it our `act` cannot handle "the one on the right".
- **Server-side caching** — HIT/MISS, `tokens_saved`, thresholds.
- **Browserbase cloud** — sessions, stealth proxies, Search, Fetch, Functions,
  Templates, domain policy.
- **Page events and network observation** — console, dialogs, requests, `page.on`.
- **Code mode** — the `run` tool and a Playwright-shaped JS API inside the host.
- **WebMCP**, clipboard, batches, tracing/metrics.
- **16 framework integrations, 3 SDK languages, an evals harness, a 31-command CLI
  and a docs site.**

---

## 9. Verdict

| If you want… | Use |
|---|---|
| An agent to browse with no keys, no Node, one binary | ours |
| An agent that writes Playwright JS per task | theirs (`run` + code mode) |
| The browser you are already logged into | theirs (extension) |
| Cloud browsers, proxies, search/fetch at scale | theirs (Browserbase) |
| A Go program with Stagehand's API and no inference bill | ours |
| A library with real inference behind `act`/`observe`/`extract` | theirs |
| Test coverage of a website | Playwright, neither of these |

The gap is not in the shape of the API — that is now identical — it is in the
**pipeline**: they have a service, a model and a cloud; we have a binary and a
match. Closing it is a series of projects, not a series of commits.
