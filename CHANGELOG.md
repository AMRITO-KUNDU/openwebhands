# openwebhands

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The project is pre-1.0 and built in the open; interfaces may change between minor
versions until 1.0.

## [Unreleased]

The simplification pass: one transport, two modules, and no surface that promises
something the process cannot do.

### Removed

- **The HTTP daemon, and the clients that spoke to it.** `plugins/protocol-http`,
  the `serve` verb, `docs/http-api.md`, and the Python and JavaScript clients in
  `sdks/` are gone. The binary speaks MCP over stdio and nothing else, so there is
  one transport to keep honest instead of two that had to agree. If you called the
  daemon with curl, `openwebhands mcp` is the replacement, and the tools are the
  same three.
- **The dead plugin scaffolding.** `contracts` no longer declares `EventBus`,
  `Event`, `Manifest`, `SessionStore` or `Runner`: none had an implementation or a
  caller. `AGENTS.md` and `CONTRIBUTING.md` no longer document a `kernel/` directory
  that was deleted, and no longer tell a contributor to implement `kernel.Plugin`.
- **The model-shaped option fields.** `CreateOptions` loses `APIKey`, `APIURL`,
  `Model`, `Generate`, `SelfHeal`, `SystemPrompt` and `Cache`; `ActOptions`,
  `ObserveOptions` and `ExtractOptions` lose `Cache` and `Model`. Nothing read any
  of them, so setting one was a silent no-op that read as a capability. `ModelConfig`,
  `ModelName` and `Caching` go with them.
- **Fifteen exported methods nothing called**, among them `Page.GoBack`,
  `Page.GoForward`, `Page.KeyPress`, `Page.WaitForTimeout`, `Page.EvaluateJSON`,
  `Locator.Clear`, `Locator.InnerText`, `Client.Initialized` and
  `Client.ExtractFields`. `Page.WaitForLoadState` stays, unexported, because every
  navigation goes through it.

### Changed

- **Two Go modules, not nine.** `sdk/`, `plugins/` and `apps/` are packages of the
  root module; `contracts/` remains its own module with no dependencies. `go.work`,
  its fourteen mirror `replace`s and the eight per-module `go.mod` files are gone —
  the four mirror replaces the build actually needs live in the root `go.mod`.
- `go build ./...`, `go vet ./...` and `go test ./...` now mean what they mean in
  any other Go project. The Makefile and CI stop looping over a module list, and
  `make test` is one command.
- The root module requires `contracts` at a real version, so `go get
  github.com/AMRITO-KUNDU/openwebhands/sdk` resolves once both tags are pushed.

## [0.43.0] - 2026-12-21

The integration layer: the same browser, reachable from any language, without a
model or a second implementation to keep in sync.

### Added

- **`openwebhands serve` — an HTTP daemon.** One process, one warm browser,
  JSON in and out: `/v1/goto`, `/v1/snapshot`, `/v1/run`, `/v1/extract`,
  `/v1/evaluate`, `/v1/text`, `/v1/screenshot`, `/v1/pdf`, and `/v1/sessions` for
  running several browsers side by side. A call that names no session uses
  `default`, launched on the first request, so the first thing a new user types is
  a curl that works rather than a setup step. `GET /` lists every endpoint, so the
  documentation is one request away.
- **Python client** (`sdks/python`, `pip install openwebhands`). No dependencies —
  urllib only — and it starts the daemon itself when the binary is on `PATH`.
- **JavaScript client** (`sdks/typescript`, `npm install openwebhands`). No
  dependencies, Node 18+, TypeScript types shipped with it and no build step.
- **`Client.ExtractFields`** — extract against a schema known only at runtime,
  which is what a transport that receives field names as JSON needs. `Extract[T]`
  is unchanged.
- **Docs** — `docs/quickstart.md`, `docs/http-api.md`, `docs/mcp.md`, both SDK
  guides, and `docs/publishing.md` (the module tagging scheme, written down).
- **CI** — the daemon's end-to-end test and both clients now run in the browser
  job; `make test-http` and `make test-sdks` run them locally.

### Changed

- **Module paths are real import paths.** Every module is now
  `github.com/AMRITO-KUNDU/openwebhands/...` instead of `openwebhands/...`, which
  is what `go get` needs. The workspace and the `replace` directives are unchanged,
  so a clone still builds offline.
- **`serve` means HTTP.** It used to be a second name for `mcp`; `serve --stdio`
  keeps that behaviour for anything already scripted against it.
- **The `init` verb is reachable.** `runInit` existed and nothing called it.
- **The help text names the surface that exists.** It still listed the seven MCP
  tools that 0.41.0 removed.

### Removed

- **The 15 MB `bench` binary** is no longer tracked; `make bench` writes it, and
  `.gitignore` now says so.

## [0.42.0] - 2026-12-09

The last two capabilities of the reference surface that were missing.

### Added

- **Iframe content inside the snapshot tree.** Frame controls are nested under the
  `iframe` line they came from, one level in, in document order. Nested frames hang
  under the top frame rather than recursively.
- **`Clipboard.Paste`.** Chrome refuses a synthetic Control+V, so this does what a
  paste does: read the clipboard, insert at the caret of the focused input,
  textarea or editable element, and dispatch the `input` event a framework listens
  for. With nothing focused it refuses and says so.

## [0.41.0] - 2026-12-09

Removed everything the surface had that the reference does not.

### Removed

- **Six MCP tools** — `act`, `observe`, `extract`, `goto`, `locator`, `page`. The
  server presents `run`, `snapshot` and `screenshot`, which is the reference's
  facade exactly.
- **The `-surface` flag**, the **`init` verb**, the **`Stagehand.Extract`** method
  (the generic `Extract[T]` remains, as theirs is) and **`Page.SnapshotTree`**
  (renamed `Page.Snapshot`, their name and their `{formattedTree, xpathMap,
  urlMap}`).

### Changed

- **Code mode can navigate.** With three tools there is no `goto`, so `page.goto`
  hands the URL back to the driver, which navigates and re-runs the script with the
  goto already done. A goto after any other action is refused, because re-running a
  script that already clicked would click twice.
- The MCP handshake carries the agent instructions, so a client is told the order to
  call the three tools in without anyone pasting a prompt.

## [0.40.0] - 2026-12-09

The last eight methods of their Go surface, and an honest accounting of the rest.

### Added

- **`BrowserContext.Clipboard()`** — `ReadText`, `WriteText`, `Clear`, `Copy`,
  `Cut`, on the async clipboard with the permission granted at the browser target
  (a page session cannot grant it) and the promise awaited. `Paste` refuses with a
  reason: Chrome blocks a synthetic paste, and a silent no-op reads as a broken page.
- **`BrowserContext.SetDomainPolicy` / `GetDomainPolicy`** — allow and block lists
  matched by host suffix, checked *before* a navigation leaves and again after it,
  because history navigation and a server redirect both land somewhere nobody named.
  A blocked page is left rather than reported.
- **`Browser.Provider`, `Origin`, `SessionID`, `Closed`** and **`Page.Ref`,
  `PageLocator.Descriptor`** — the accessors a caller touches in the first five
  minutes of a port.
- **`PARITY.md`** — the measured diff: 69 of 69 exported methods on the five public
  types, what is identical, what is the same surface on a different engine, what is
  not implemented at all, and what each of those would cost.

### Notes

- `comm` over both Go SDKs now prints an empty "they have, we don't" list. The
  remaining distance is the platform — Browserbase, the extension transport, the
  model layer, two more languages, the integrations — not the API.
- `Clipboard.Paste` and `Provider() == browserbase` are the two places a ported
  caller will notice: both refuse or report honestly instead of pretending.

## [0.39.0] - 2026-12-09

Demo readiness: one command that proves the thing works, and their three-tool
surface on request.

### Added

- **`apps/demo`** — `go run ./apps/demo` launches a real browser, serves its own
  page, and walks the surface step by step: goto with the real response, the
  snapshot tree, acting by a snapshot id, `Observe`'s `Action[]`, `Act` from a
  sentence, code mode totalling a column, `Extract`, and a PDF. No account, no key,
  no network. `-show` opens the window.
- **`-surface facade`** on `mcp` — presents exactly Stagehand's three tools (`run`,
  `snapshot`, `screenshot`) and nothing else, so a caller written against their
  facade sees the tool list it expects. `-surface full` (the default) keeps the
  rest.
- **`DEMO.md`** — the two-minute script, the parity table, the three questions to
  expect, and what to check if the browser will not start.

### Fixed

- **"filld"**. Action messages were built by concatenating "ed", so a fill read
  `Successfully filld "x" into textbox`. There is now a past-tense table, because a
  message an agent quotes back to a person is worth getting right.
- **A table's snapshot name was every cell it contained.** `[0-4] table: Item Price
  Hosting 12 …` is the page, not a label; a table is now named by its caption, or
  nothing.

## [0.38.0] - 2026-12-06

The small surface by default, and a script for the work a sequence of clicks
cannot express.

### Added

- **`Page.RunCode(script)`** — a JavaScript body with a Playwright-shaped `page`
  in scope: `locator(sel)` with `click`, `fill`, `type`, `press`, `hover`, `check`,
  `uncheck`, `selectOption`, `textContent`, `innerText`, `innerHTML`,
  `inputValue`, `isVisible`, `count`, `nth`, `first`, `last`, `locator` to go
  deeper, `waitFor`; plus `page.waitForSelector`, `waitForTimeout`,
  `waitForFunction`, `evaluate`, `url`, `title`, `content`. Returns the script's
  value as JSON, with the console lines it wrote. Twenty-second default timeout and
  the same 10 MB result cap Stagehand applies, with their message.
- **The policy** — `allow_code` in `config.yaml` and `OPENWEBHANDS_ALLOW_CODE`,
  on by default. The `run` tool accepts `actions` (click, fill, type, select,
  press, hover, check, uncheck, scroll_to) regardless; `code` only when allowed,
  and the refusal says which setting turns it on.
- MCP `run` now returns the script's value directly, as their facade does.

### Notes

- Code mode is not Playwright. It runs inside the page, so its clicks are DOM
  events rather than trusted input, and it cannot navigate: `page.goto` refuses
  with a message pointing at the `goto` tool. Both are stated in the method doc and
  in the README, because the failure mode otherwise is "the click did nothing".
- A script that never returns keeps the page busy. The call times out; the tab may
  need a reload. There is no safe way to kill running page JavaScript.
- `SECURITY.md` now says plainly what `allow_code: true` means: the script runs
  with the page's privileges in the browser you are signed into.

### Fixed

- **A response body read while the response was still streaming came back empty.**
  A network event arrives when the status and headers do, not when the body is
  complete, so `Response.Body()` on a fresh response returned "" — which reads
  exactly like a page that returned nothing. The driver now tracks
  `Network.loadingFinished` and the reader waits, boundedly, for it. This is the
  intermittent failure seen twice in the suite; it was this, not browser
  contention.

## [0.37.0] - 2026-12-05

The rest of the locator surface, the accessibility states, and the page's own
tools — the gaps left open by reading their reference docs.

### Added

- **Locator chaining** — `Locator(".card").Locator("button")`, resolved inside the
  matches of the step before it, as a `chain:` locator the driver walks in one
  evaluation.
- **`Filter({hasText, hasNotText})`, `First()`, `Nth(index)`** — the filter belongs
  to the step it was set on, so "the Billing card's button" means the button
  inside the matching card, not the button whose own text says Billing. Getting
  that wrong was the first thing the tests caught.
- **`SendClickEvent({bubbles, cancelable, composed, detail})`** — a DOM click with
  no pointer, for a control behind an overlay.
- **`GetByRole` state filters** — `checked`, `pressed`, `selected`, `expanded`,
  `disabled` and `level`, read from the accessibility tree, with their documented
  rule: an absent state does not match false, except disabled, whose absence means
  enabled. Carried as an `axq:` query.
- **`Page.Tools()`, `OnToolsAdded`, `OnToolsRemoved`** — WebMCP. The two change
  events poll once a second, because this driver has no registration event to hook;
  that is stated in their doc comments rather than implied.
- **`Stagehand.ExperimentalBatch(ctx, input, fn)`** — the callback and its page,
  without the extension worker their version exists to reach. Ported code
  compiles; nobody is promised a worker that is not there.
- MCP: `locator` gained `send_click`, and `page` gained `tools`.

### Fixed

- A locator whose identifier was not a plain selector (`text:`, `ax:`, `axq:`,
  `chain:`, `deep:`) was handed straight to `querySelectorAll` by the page reads —
  `Count`, `Highlight`, `Centroid` and the rest failed with "not a valid selector".
  `contracts.IsPlainSelector` is now the one definition, used by the driver and the
  SDK.
- The browser tests retry a launch once: a contended runner was failing the suite
  on a coin flip.

## [0.36.0] - 2026-12-05

The locators a person would use, and the live feed of what the page is doing —
both read out of their v4 reference docs (`page.mdx`, `locator.mdx`) rather than
guessed from the API.

### Added

- **`Page.GetByText(text, {exact})`** — the smallest element whose words are those
  words. "Click Sign in" is how a human describes a target, and the div wrapping
  the form also contains the text, so ties go to the deeper element. Resolved by a
  `text:` locator the driver understands, so it re-resolves on every action.
- **`Page.GetByRole(role, {name, exact, nth})`** — matches the role and accessible
  name Chromium computed, which is how a screen reader names a control: a `<label
  for>` name works, and an empty button with only a label is still findable.
- **`Page.OnConsole(listener)`**, **`Page.OnResponse(listener)`** and
  **`Page.On(ctx, "console", listener)`** — live subscriptions with an
  `Unsubscribe()`, pushed from the driver's event loop rather than polled. A
  response handle reads its own body while the page is open.
- The MCP `locator` tool now documents the two extra selector forms it accepts:
  `ax:<role>|<name>` and `text:{"text":"…"}`.

### Notes

- The listener runs on the driver's event goroutine; calling back into the page
  from inside one blocks the feed. That is stated in the method docs, because it
  is the kind of thing found the hard way otherwise.
- `GetByRole`'s state filters (`checked`, `pressed`, `selected`, `expanded`,
  `disabled`, `level`) are not implemented. They are absent from the options
  struct rather than accepted and ignored, which is the difference between a gap
  and a lie.

## [0.35.0] - 2026-12-05

Stagehand's **snapshot output**, not just its result shapes. Their agent surface
is three tools, and the important one does not return JSON: it prints a tree, one
line per node, each with a bracketed id, and the agent acts by that id.

### Added

- **`Page.SnapshotTree`** — the page as Stagehand's text, plus the map from id to
  locator and the frame URL map, matching `page.snapshot()`'s
  `{formattedTree, xpathMap, urlMap}`:

  ```
  [0-1] main: Checkout
    [0-2] region: Payment
      [0-3] textbox: Card number
      [0-4] button: Pay now
  ```

  Lines are `[<frame>-<index>] <role>: <name>`, two spaces per level, with
  `[selected]` and `[checked]` flags, and text cleaned the way theirs is (private
  use characters dropped, non-breaking spaces normalised).
- **`FormatSnapshotTree`** — their CLI's `maxDepth`, `filter` (substring or
  `/regexp/`, keeping ancestors) and `compact` pass, so a filtered tree matches
  one filtered there.
- **MCP `snapshot`** — returns the tree as text, and remembers the id → locator
  map for the page.
- **MCP `run`** — acts on those ids: `{actions: [{op, id, value, values}]}` with
  click, fill, type, select, press, hover, check, uncheck and scroll_to, returning
  `{completed, url}`.
- Their recovery messages, word for word: `No hydrated snapshot exists for the
  active page; call snapshot first.`, `The active page navigated after its
  snapshot; call snapshot again.`, and `Snapshot ID "<id>" is stale or not
  actionable; call snapshot again.`

### Changed

- The snapshot now carries the page tree as well as the actions, in one pass and
  one evaluation. Indentation nests by the tree's own structure rather than the
  DOM's, so a page wrapped in six divs does not print a tree six levels deep.

### Not copied

- **Code mode.** Their `run` also accepts JavaScript against a Playwright-shaped
  page API. This build refuses it by name: there is no execution surface here,
  which is a property of a tool driving a browser someone is signed into.

## [0.34.0] - 2026-12-05

The capabilities that make this a browser an agent can use the way a person uses
one: read the document it was given, look at the page as a phone would, patch a
page it does not own, drag something onto something else, scroll, and see into
iframes and shadow roots.

### Added

- **`Page.PDF`** — `Page.printToPDF`, with format, landscape, background, scale,
  margins, header/footer templates and CSS page size.
- **`Page.SetViewportSize`**, **`Page.AddInitScript`**, **`Page.SetExtraHTTPHeaders`**.
- **`Page.DragAndDrop`** — press, move in steps, release, with real mouse events,
  because a page that listens for pointer moves ignores synthetic drag events.
- **`Page.Scroll`**, **`Page.WaitForFunction`**, **`Page.EvaluateJSON`**.
- **`BrowserContext.Cookies` / `AddCookies` / `ClearCookies`**.
- **Locator `InnerHTML`, `TextContent`, `IsChecked`, `SetInputFiles`, `ScrollTo`,
  `Highlight`, `Centroid`**.
- **Response headers and body.** The driver keeps the main-document response from
  `Network.responseReceived`, so `Response.Headers()`, `Body()`, `Text()`,
  `JSON()` and `MimeType()` are real rather than placeholders.
- **Iframes and shadow roots in the snapshot.** `mapper-dom` counts frames and
  shadow hosts as it walks; when there are any it asks the driver's `DeepScan`
  for what it cannot see and adds those controls with a `deep:` selector that
  `Locator` resolves. Cross-origin frames included, which is where sign-in and
  payment forms live.
- The MCP `locator` tool gained `text_content`, `inner_html`, `checked`, `upload`,
  `scroll_to`, `highlight` and `centroid`; the `page` tool gained `scroll`,
  `drag_and_drop`, `wait_for_function`, `viewport`, `init_script`, `headers`,
  `cookies`, `add_cookies`, `clear_cookies` and `pdf`.

### Fixed

- **A scroll reported success before the page had moved.** A synthetic wheel goes
  through the compositor, so the driver returned while `scrollY` was still the old
  value and a caller read that as a failed scroll. It now waits, boundedly, for
  the position to change and falls back to `scrollBy`.
- **`ClearCookies` asked the browser target for a page domain** and failed with
  "Network.clearBrowserCookies wasn't found"; it now runs against a page session.
- **`Centroid` returned Go's formatting of an object** instead of JSON, so it
  could not be decoded.

## [0.33.0] - 2026-12-05

Parity with Stagehand v4, taken from their Go SDK
(`browserbase/stagehand/packages/sdk-go`, MIT) rather than from their docs. The
API names, the option structs and — the part that matters to a caller — the
response JSON are now theirs.

### Added

- **`LaunchLocalBrowser` and `Create`**, with `LocalBrowserLaunchOptions` and
  `CreateOptions` field for field, including `ChromiumSandbox`, `Proxy`,
  `Viewport`, `Locale`, `DOMSettleTimeoutMs` and `Cache`.
- **`Browser.Context().Pages()` / `NewPage` / `ActivePage` / `SetActivePage`**, so
  the browser is a browser and the client is separate, as in Stagehand.
- **`Page.Goto/Reload/GoBack/GoForward` returning `(*Response, error)`**, with
  `Response.URL/Status/StatusText/OK`, and **`Page.Locator(selector)`** returning a
  `PageLocator` with `Click`, `Fill`, `Type`, `Press`, `Clear`, `Check`, `Uncheck`,
  `SelectOption`, `Hover`, `Text`, `InnerText`, `InputValue`, `IsVisible`, `Count`,
  `WaitFor`.
- **`ActInstruction(...)` / `ObservedAction(...)`**, Stagehand's union for `Act`.
- **`Extract[T]`**, the generic form, with the schema derived from the type's JSON
  tags.
- **`models_test.go`**, which compares the marshalled `ActResult`, `ObserveResult`
  and `ExtractResult` against the expected bytes, so the output cannot drift.

### Changed

- **Every result is `{data, metadata}`.** `metadata.cache.status` is `DISABLED`
  and `metadata.usage` is `{}` — what Stagehand reports when no inference ran.
  Field names are snake_case on the wire (`action_description`, `input_tokens`),
  and the struct field order matches their generated models.
- `Act` returns `ErrNoMatch` for an instruction the page cannot satisfy, instead
  of a result with `success: false`: a caller ported from Stagehand checks `err`,
  and silently proceeding was the worse of the two.
- `Extract` omits fields the page does not answer. It invents nothing, and an
  extraction where nothing matched is an error rather than an empty object.
- The CLI config uses Stagehand's option names (`executable_path`,
  `user_data_dir`, `args`, `proxy_server`, `dom_settle_timeout_ms`).
- The MCP adapter serves seven tools — `act`, `observe`, `extract`, `goto`,
  `locator`, `screenshot`, `page` — each a direct call into the SDK, and returns
  the SDK's result structs unchanged.

### Removed

- **`Agent` and its CUA/DOM/HYBRID modes.** Stagehand v4 has no agent in its
  protocol; the client is the agent. Keeping a second, differently shaped one
  would have been the thing this release exists to remove.
- Our flat result shapes (`{success, message, actionDescription, actions}` at the
  top level), and the `Material`, `Missing` and `Plan` fields invented for the
  previous design.
- The `env`, `mode`, `cdp_url` and `max_elements` config keys, and the functional
  `WithHeadless`-style options: Stagehand's option structs replace both.
- Nine driver methods nothing called — `See`, `CropPNG`, `WaitDownload`,
  `FindBlock`, `WebMCPTools`, `WebMCPCall`, `BlockURLs`, `DeepScan`, `ClickPoint` —
  from `contracts.Tab`. The driver still implements them; the surface does not.

## [0.32.0] - 2026-12-05

The Stagehand-shaped rewrite. The product is now a Go implementation of
Stagehand's surface — `init`, `act`, `observe`, `extract`, `agent` — with the same
`Action` and `ActResult` fields and the same absolute-XPath selector model. There
is no model in the process: the caller is the agent, and every method answers
deterministically from the page unless a `Model` is injected.

### Added

- **`sdk/`** — the product. `New`, `Init`, `Close`, `Page`, `Act`, `ActAction`,
  `Observe`, `Extract`, `Agent().Execute`, `WithModel`, and Stagehand's option
  vocabulary (`WithHeadless`, `WithMode`, `WithUserDataDir`, `WithProxy`, …).
- **`plugins/mapper-dom/`** — page → `[]Action` in one script: one round trip,
  absolute XPaths, a description and a method per element.
- **`plugins/actions/`** — one `Action` → done: click, fill, type, select, press,
  hover, drag, check, upload, scroll, goto, eval.
- **`plugins/protocol-mcp/`** — six tools over stdio (`act`, `observe`, `extract`,
  `agent`, `page`, `screenshot`), a thin adapter over the SDK.
- Deterministic instruction matching, argument derivation ("fill the email with
  x" carries `x`), `%variable%` substitution, and `extract` that reports
  `missing` fields instead of inventing them.
- `README.md` with the Stagehand parity table and the stated limits.
- CI: a formatting gate, a golangci-lint job, and a browser job that runs the
  real loop against Chromium.

### Fixed

- **`URL()` and `Title()` read the document, not the target.** On a `file://`
  page the tab reported `""` and `about:blank` for a page it had already
  navigated to, which made every caller's "where am I" wrong.
- **`contracts.Env()` now reads the legacy prefix.** It read one name twice while
  its comment described a two-name fallback, so a deployment on the old prefix
  silently lost its settings.
- `init` writes a config whose every key is read — no bearer token for a
  transport that does not exist, no quota keys nothing enforces.
- `gofmt` drift across the tree, and a Dockerfile cache-warm step that ran
  against module directories that did not exist yet.

### Changed

- Every environment variable is `OPENWEBHANDS_*`, read through `contracts.Env`.
- The workspace is eight modules, down from twenty-four.

### Removed

- The extension path, the delta engine and its dispatcher, the accessibility
  handle mapper, the recorder, the tenant/workspace layer and its file scoping,
  the session and observer plugins, the ask/WebMCP/PDF surfaces, and the old CLI
  verbs (the binary does four things now).
- The Article XIII boundary test. The product includes an `agent` on purpose;
  the guard that forbade one is gone with the rule it enforced.
- `scripts/task-success.py`, `scripts/token_benchmark.py`, and a 20 MB compiled
  binary that had been committed at `apps/cli/cli`.

## [0.31.0]

### Added
- **Reading PDFs.** Chrome renders a PDF out-of-band: it hands the document to a
  viewer, leaves the tab on `about:blank`, and exposes nothing to the page — no
  text, no elements, not even a title. A browser therefore cannot read a PDF by
  looking at it, however good its perception of HTML is. `read` now fetches the
  bytes and extracts the text, behind `contracts.PDFReader`:

  ```
  $ openwebhands open https://example.com/report.pdf
  $ openwebhands read
  Sign in
  Email
  Password
  ```

  The fetch happens with the browser's own cookies for that URL, so an
  authenticated document is read as the session rather than as a stranger. The
  text extractor says no when there is no text — a scanned document is a picture
  of words, and returning an empty page as though it were a read is worse than
  saying so.
- `fixtures/sample.pdf`, generated by the tool's own `pdf` command, so the corpus
  covers the case.

### Fixed
- **`EvalAsync`**: rod's `Eval` does not await a promise, so any script that had to
  wait for something in the page silently returned nothing. It now sets
  `AwaitPromise`.

### Note
- The mirror replaces for `golang.org/x` and `gopkg.in` are declared both in
  `go.work` (for builds) and in the extractor module's `go.mod` (because `go get`
  resolves the module graph itself and does not read the workspace). Redundant,
  and deliberate.

## [0.30.0]

### Added
- **Self-healing handles.** A page that re-renders between a look and an action
  leaves the caller holding a handle that still exists but no longer points
  anywhere. That is not a mistake the caller made, and it is the most common way a
  real flow breaks. The mapper now remembers what each handle *was* — its role,
  its name, its landmark — and the dispatcher re-finds the element by that
  description and retries once:

  ```
  $ openwebhands click 3
  clicked (re-found after the page changed)
  ```

  It heals only when a failure *looks* like a dead handle ("not found", "no
  element", "no matches"). An occluded button or a disabled control is a real
  problem, and re-finding it would just find the same problem — `looksStale`
  draws that line, and a test pins it from both sides.
- `fixtures/rerender.html` — a panel that rebuilds itself with a different wrapper
  each time, so the button keeps its name and loses its path.
- The corpus and the live suite both cover the re-render flow.

### Verified
- `scripts/live-test.py`: **35/35**. Corpus flows: 7/7 locally (login, wizard, mock
  test, re-render, new tab, download, and both refusal cases).
- `go build all`; `go vet` clean; tests on 11 modules.

### Note
- The sandbox this was developed in has 2 GB of RAM, and the extractor's
  dependency tree no longer compiles cold at default settings. The build needs
  `GOGC=20 GOMEMLIMIT=1400MiB go build -p 1`. That is a constraint of the
  development environment, not of the project.

## [0.29.0]

Three parts replaced with the best-measured work in the field, each behind the
interface it belongs to, so the next swap is a new plugin rather than a rewrite.

### Added
- **Main-content extraction, with trafilatura.** `read` no longer returns whatever
  text is on the page — it returns what a person came to read. Trafilatura is the
  best-measured open extractor on the public benchmarks (F1 0.960 on the
  article-extraction benchmark, and the strongest precision of the heuristic
  family on the broader WCXB set), and it is pure Go, so it costs no subprocess
  and no runtime. Precision is the point: boilerplate that reaches an agent costs
  its context and can be mistaken for the page.
  - On Wikipedia: the page's raw text is 20,359 characters including "Jump to
    content", "Donate" and "Main menu"; the extracted article is 17,588 characters
    of prose. The furniture is gone.
  - It is behind `contracts.Extractor` and lives in `plugins/extract-trafilatura`.
    The mapper falls back to the raw page text when no extractor is configured or
    when the extractor finds nothing — a listing page or an application screen has
    no main content, and it says so rather than returning a fragment.
  - Trafilatura also bundles Readability and Dom Distiller as fallbacks, so one
    call gets the best of three algorithms.

### Changed
- **`look` is 65% smaller**, because an outline an agent cannot afford is not an
  outline. On Wikipedia it went from 135,885 bytes (2,469 lines) to 47,878 bytes
  (1,208 lines):
  - Text runs whose words are already in their parent's accessible name are no
    longer printed. Half the outline was the same words twice.
  - Indentation now describes what is *printed*, not the raw tree. Incrementing
    depth on every node produced an average of 24 leading spaces per line — 43% of
    the entire output was whitespace.
  - A long run of sibling elements is summarised (`… 478 more here`) instead of
    listed. Four hundred navigation links are one piece of information repeated,
    and `find` still reaches every element.

### Note
- The Go toolchain now serves `golang.org/x` and `gopkg.in` modules from their
  canonical GitHub mirrors, declared once in `go.work`, so the workspace builds in
  restricted networks as well as open ones. The code is byte-identical; only the
  fetch path differs.

## [0.28.0]

### Added
- **Following new tabs.** A click with `target="_blank"` — a terms page, an external
  payment, a checkout that leaves the site — used to strand the caller: the new
  page existed, but nothing pointed at it, so the next command acted on the old
  one and the flow looked broken. The click now adopts the page the action
  produced and says so: `clicked — followed a new tab to <url>`. Every later
  command acts on the new page, which is what a person does.
- `fixtures/popup.html` + `fixtures/popup-target.html`, and a "new tab" entry in the
  corpus that clicks through and asserts it landed.

### Verified
- The corpus flows are **7/7** locally: login form, multi-step wizard, mock test,
  new tab, download, and both refusal cases.
- `scripts/live-test.py`: **33/33**.

## [0.27.0]

### Added
- **Downloads.** A page that answers with a *file* instead of a page — a receipt, a
  statement, an export — was a dead end: the click looked like it did nothing.
  `browser_download` (or `openwebhands download --target "Download receipt"`)
  arms the catcher, clicks, and returns the file. It is saved under the name the
  page suggested, and a second download does not overwrite the first.
- **`fixtures/wizard.html`** (a three-step checkout), **`fixtures/quiz.html`** (a
  mock test) and **`fixtures/download.html`** — the categories a single-page read
  cannot cover.
- `scripts/corpus-test.py` now runs whole **flows** per page, not just one read, and
  can be filtered with `CORPUS_ONLY`.

### Fixed
- **Elements were named by their `name` attribute instead of their label.** A radio
  button came back as `q1` rather than "Blink" — the text a person actually sees,
  and the only thing they could have meant. The label now comes first.
- **Target matching was case-sensitive**, so "Address" failed to match a field
  labelled "Delivery address". It is case-insensitive now.
- **The scan perceived hidden elements.** A wizard's inactive steps were listed as
  targets, which turned one obvious "Next" into an ambiguous pair. The scan now
  matches Playwright's definition of visible: a person cannot click what is not on
  screen, and neither should this.
- **A failed scan read as an empty page.** `scanFrame` returned silently on error,
  so a scan failure surfaced as "nothing matches" — sending the caller to look for
  a problem that was ours. It reports now, and it is bounded.

### Verified
- The corpus covers the flows end to end: login form, multi-step wizard, mock test,
  download, and both refusal cases — **6/6** locally, and the five real pages pass.
- `scripts/live-test.py`: **31/31**.

## [0.26.0]

**The resilience round.** A corpus of five real pages and three fixtures went from
**2/8 to 8/8**, and github.com from 71s-and-failing to 20s-and-passing. Not one
new tool was added — every win came from not giving up at the wrong moment.

### Fixed
- **The daemon died after 30 seconds.** rod's `page.Timeout(d)` sets an ABSOLUTE
  deadline from the moment it is called, so the tab's page context expired for
  good and every later call failed instantly with "context deadline exceeded". A
  long-lived daemon was unusable, and no unit test could see it. The bound is now
  a fresh context per call.
- **`read` failed on any long page.** It used rod's `Element("body")`, which waits
  for visibility and stability — which a tall article never satisfies — so
  Wikipedia timed out with 20,000 characters of text plainly on the page. It
  extracts in-page now.
- **A slow load was treated as a failure.** Real pages never finish loading; a
  navigation that arrived is now a success.
- **The page was scanned twice per action.** The delta's "before" is what the
  caller last saw, kept in memory, not a second scan — which halved the cost on
  exactly the heavy pages that needed the budget.

### Changed
- **Actionability is now the full ladder**, which rod already implemented and we
  were using half of: visible, enabled, stable, and *receiving the pointer*. A
  transient overlay is waited out; a permanent one is reported at once, with the
  reason, and not retried.
- **Resolution escalates**: exact name, then substring, then significant words — so
  "the Email field" resolves, because that is how a model phrases a target.

### Added
- `scripts/corpus-test.py` — a pass rate over a corpus of real pages. The corpus is
  the instrument; every failing page becomes a regression test.
- `docs/RESILIENCE.md` — what "works everywhere" actually takes, what to take from
  the battle-tested projects, and why evasion is not on the list.

## [0.24.0]

### Added
- **`look` — one call that shows the page the way a person sees it.** The layout
  in reading order, each element's role, name, state and what it will do, ending
  in the list of things you can act on. It replaces snapshot+map+read for
  understanding a page, and needs no ref.
- **Actions by name.** `click --target "Sign in"`, `fill --target "Email"` — the
  framework finds the element. Refs remain for scripts, but nothing requires one,
  so there is no number to lose when a page re-renders.
- **Ambiguity is refused, not guessed.** Two buttons called "Submit" cannot be
  silently picked between: the call returns the candidates with the landmark each
  one lives in ("in Newsletter" / "in Feedback") and does nothing. That refusal is
  the difference between acting correctly and misclicking.

### Fixed
- **Refs collided by name.** Two elements with the same accessible name shared one
  ref, so a caller could not tell them apart even when told there were two. Refs
  are now keyed on the element's own identity, and the accessibility resolver
  takes an nth match.
- **Refs were wiped by every scan.** `Map`, `Snapshot` and `Look` each cleared the
  handle map, so the delta wrapper re-mapping between resolving a target and
  acting on it destroyed the handle mid-action ("handle not found"). The map is
  now cleared only when the page actually changes — which is what "refs are stable
  within a page" always claimed.
- **The deep scan ignored `placeholder`, `name` and `title`**, so an empty
  unlabelled field — the normal state of a form you are about to fill — had no ref
  at all.
- **The mapper discarded every top-level element the deep scan found**, assuming a
  primary pass had covered them; that pass is PinchTab, which is usually absent.

- **An action could hang forever.** An element resolved through the deep path
  comes from a context-bound page and does not inherit the page timeout, so rod
  waited with no bound at all — the exact hang the bounded waits exist to prevent.
  Every attempt is now bounded at the one point all actions pass through, and the
  element carries the bound too. A click that cannot succeed now returns in about
  ten seconds instead of never.
- **A covered element is refused, with the reason.** If another element sits on
  top of the target's click point, the click is not delivered — that would be a
  misclick — and the error names what is in the way: `not clicked: button "View
  API Code" covers it at the click point`. Previously this surfaced as an
  unexplained timeout.

### Verified
- `scripts/live-test.py` covers the by-name flow, the ambiguity refusal and the
  occlusion refusal: **29/29**, against real Chrome.
- Against a live third-party page (a Hugging Face model page): `look` describes
  it, `find` locates the widget, and `fill --target` put 352 characters into the
  detector's text box — a fill the old surface reported as "filled" while storing
  nothing.

## [0.22.0]

**The first real live run.** The browser path had been compile-verified and never
exercised; it now runs end to end against Chrome for Testing 153 (headless) and
passes 17/17 checks. It found three bugs, all fixed below.

### Fixed
- **Every browser operation hung for 30 seconds.** `startWatchers` called rod's
  `page.EachEvent(...)()` inline. `EachEvent` runs the event loop and blocks until
  the page closes, so it must run in a goroutine — called inline it deadlocked
  `Ensure`, which holds the browser lock. Navigation, mapping, and every other
  operation waited out the full timeout. This was the first thing a user would
  have hit.
- **The daemon lost the page between commands.** Per-client workspaces keyed on
  the socket *connection*, so every CLI invocation got a fresh tab: `open` in one
  command and `map` in the next saw different pages. The daemon is a single-user
  surface and now uses one shared workspace; `OPENWEBHANDS_CLIENT` (or a `client`
  field) opts a caller into its own. Per-client isolation stays on the HTTP
  transport, where many agents really do share a daemon.
- **A failed assertion exited in silence.** The client exited 1 without printing
  anything, because the message travels in `Text` and it only printed `Err`.

### Added
- `scripts/live-test.py` — the automated live test: real Chrome, the daemon, the
  recipe and 17 checks, no network needed.
- `plugins/browser-cdp/live_test.go` — a Go live test that runs when
  `OPENWEBHANDS_LIVE_CDP` points at a browser. It isolates rod from our own
  plumbing, which is how the deadlock was found.

## [0.21.0]

### Added
- **Multi-tenant tokens**: `OPENWEBHANDS_TOKENS=tok1:team-a,tok2:team-b` maps each
  bearer token to a tenant, so one daemon serves several tenants and a token can
  be revoked alone. Tokens are compared in constant time with no early exit. The
  tenant travels from the edge into the tool handler's context.
- **Audit trail** (`plugins/observer-audit`): one JSON line per tool call —
  timestamp, tenant, tool, status, duration, tokens — to a file or stderr. It
  subscribes to the event bus, so the transport and the tools know nothing about
  it. **Tool arguments are deliberately not logged**: `browser_fill` carries
  passwords, and an audit log that records credentials is a liability.

### Verified
- Live end-to-end: a wrong token is refused (401), the right token initializes a
  session, a tool call is delivered, and the audit line attributes it to the named
  tenant — run against the real binary over real HTTP.

## [0.20.0]

### Added
- **Enterprise deployment surface** for `mcp-http`: bearer-token authentication
  (constant-time, `/healthz` and `/readyz` open), optional TLS, request timeouts,
  an `X-Request-Id` on every response, and a graceful shutdown that drains.
- **Health and readiness endpoints**, and an `openwebhands healthcheck` command
  that works in a distroless image — no shell, no curl.
- **Workspace lifecycle**: idle workspaces are reaped and their tabs closed, the
  socket daemon releases a client's workspace on disconnect, and
  `OPENWEBHANDS_MAX_WORKSPACES` caps concurrency. Without this a long-running
  daemon leaked a tab per client that ever connected.
- **Deployment artefacts**: a distroless, non-root `Dockerfile` with a
  healthcheck; `docker-compose.yml` with a Chrome sidecar; and Kubernetes
  manifests (Deployment with a Chrome sidecar, Service, ConfigMap, Secret, HPA,
  PDB, NetworkPolicy).
- **CI**: a release workflow (multi-arch binaries, multi-arch image with
  provenance and SBOM, checksums) and a security workflow (govulncheck, weekly),
  plus Dependabot.
- `docs/DEPLOYMENT.md`, the operator guide.

### Changed
- `docs/PRODUCTION.md` is now a pointer to `DEPLOYMENT.md`, which is accurate;
  the old guide described a deployment shape the project did not have.
- `SECURITY.md` no longer claims the HTTP transport has no authentication.

## [0.18.0]

### Added
- `kernel.Registry` — one lifecycle for every plugin: start in order, stop in
  reverse, and a failure stops what already started.
- `docs/PRINCIPLES-AUDIT.md` — the architecture audited against the project's own
  principles, including the gaps.
- A test that fails if any CLI command is missing from the agent-facing skill.

### Changed
- `skills/openwebhands/SKILL.md` rewritten: it documented 16 of 37 commands and
  gave no instruction to verify. It now leads with a discipline — look before
  acting, locate rather than guess, read the delta, verify with `assert`, wait
  rather than sleep.
- `observer-events` no longer delegates to itself when the registry hands it the
  same dependency set.

## [0.17.0]

### Added
- **Embeddable Go SDK** (`sdk/`, package `openwebhands`): the whole engine as a
  library. No daemon, no subprocess, no runtime other than Go.

### Changed
- The action dispatcher moved out of `apps/cli` into `plugins/dispatcher-default`,
  so the CLI and the SDK share one implementation.

## [0.16.0]

### Added
- **Per-client workspaces**: each client gets its own tab, mapper and refs. The
  serialising mutex from 0.15 is gone — isolation, not serialisation, is what
  makes concurrency safe.

## [0.15.0]

### Added
- **MCP over Streamable HTTP** (`openwebhands mcp-http`), so many agents share one
  daemon.

## [0.14.0]

### Added
- **Cross-origin iframes** in deep locators: frames are descended at the CDP
  level, where `contentDocument` is not required.

## [0.13.0]

### Added
- **Deep locators**: `map` and `find` see into shadow roots and iframes, and
  `deep:` handles resolve to real elements.

## [0.12.0]

### Added
- `browser_find` — locate elements by text, regex or role.
- `browser_emulate` — device metrics, locale, timezone, geolocation, colour
  scheme, offline.
- `browser_pdf` — render the page to PDF.
- `browser_block` — drop requests by URL pattern, for deterministic runs.

## [0.11.0]

### Added
- **Resilience layer**: every action waits for the element to be actionable and
  re-resolves on failure; rod's unbounded waits are capped at 30s.

## [0.10.0]

### Added
- **Event/watchdog layer**: console, network and dialog capture; dialogs are
  auto-dismissed so they cannot stall a run.
- `browser_screenshot` (a real MCP image block), `browser_console`,
  `browser_network`, `browser_dialogs`.
- Launch mode with proxy and user-agent; `openwebhands ask` for human handoff.

## [0.9.0]

### Fixed
- Bugs found by the first live run on Chrome: the accessibility `nodeId` is a
  string, not an int; `wait`/`eval` need the script wrapped as a function; refs
  were global rather than per page; closing the daemon killed an attached browser.

### Added
- The first tests: `asJSFunc`, ref scoping, `Diff`, `RunRecipe`.

## [0.8.0]

### Added
- Recipe runner and benchmark harness: `openwebhands run`, `openwebhands bench`,
  and `docs/BENCHMARK.md`.

## [0.7.0]

### Added
- Native TOTP 2FA, `browser_eval` / `browser_extract` / `browser_assert`, and
  `docs/CONSTITUTION.md`.

## [0.6.0]

### Added
- CLI + Unix-socket daemon (`openwebhands serve`) and the agent-facing skill.

## [0.5.0]

### Added
- Delta-only responses; form tools (`select`, `check`, `upload`, `submit`); tabs.

## [0.4.0]

### Added
- Lazy connect, clickable snapshots resolved by role + name, per-tool metrics.

## [0.3.0]

### Added
- Session persistence, the accessibility snapshot, and the metrics plugin.

## [0.2.0]

### Added
- Navigation-first capabilities and `docs/DESIGN.md`.

## [0.1.0]

### Added
- First working workspace: the missing SDK stub, Docker and CI, and the docs
  aligned with reality.
