# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The project is pre-1.0 and built in the open; interfaces may change between minor
versions until 1.0.

## [Unreleased]

### Removed

- **`PDF` and `Emulate` from the contract.** Both tools were deleted two commits
  ago; the only remaining callers were the Go SDK, so the two methods and their
  option structs left `contracts.Tab`, both drivers and the SDK.
- **`metrics_port`.** Parsed, validated and never read since the metrics plugin
  went. The int-parsing test that guarded it had nothing left to guard.

### Removed

- **The workspace pool, the tenant lease and the reaper.** One operator, one
  browser, one tab set: `workspacePool`, `MaxWorkspaces`, the idle reaper,
  `TenantWorkspaceKey`/`IsTenantWorkspaceKey` and the per-tenant pause state in
  `contracts/control.go` are gone. What actually mattered — two tool calls must
  not drive one tab at once — is now a mutex in `BeginBrowserAction`, with tests
  for serialisation and for a double release.

### Removed

- **The CLI verbs, the socket daemon and `protocol-socket`.** Twenty-two verbs
  (`open`, `click`, `fill`, `pdf`, `totp`…) were a second interface to the same
  engine, reachable only through a daemon over a socket protocol nobody else
  spoke — and they had already drifted from the agent surface, still offering
  `pdf` and `totp` after MCP stopped. One transport: MCP. The binary now does
  four things: serve MCP over stdio, serve it against the open browser, pair, and
  diagnose. `serve`, `run`, `bench`, `ask`, `demo` and `client.go` go with it.
- **`skills/openwebhands/SKILL.md`** and the test that guarded it. It documented
  the CLI verbs; with them gone it described a product that no longer exists, and
  MCP tools are self-describing. `scripts/make-demo-gif.py` and the 700 KB
  `assets/demo.gif` went with the `demo` command.

### Removed

- **PinchTab.** The mapper could be pointed at an external `/snapshot` service
  and would prefer it over the browser's own tree, sending page structure off the
  machine and giving the same page two different shapes depending on a config
  string. `pinchtab_url`, `callPinchTab`, its response types and the
  `data-pinchtab-ref` handle branch in the CDP driver are gone. One page, one
  source of truth.
- **The Python client** (`sdk/python`), and its CI and Makefile steps. An agent
  reaches this over MCP; a second client in a second language is a second thing
  to keep in step.

### Changed

- **The mapper is written against the contract, not the driver.** `Read` and
  `Look` take `contracts.Tab`; the raw CDP commands they need (a DOM snapshot, an
  accessibility tree) come from an optional capability (`CallCDP`), as do native
  Markdown and the page-change probe. `Title` joined the contract because both
  drivers can answer it and the mapper was reading it from a rod page object.
  Only the delta path (`Map`) still needs the CDP driver, and it degrades to no
  delta rather than failing when the driver cannot do it.

### Added

- **The browser you already have open.** A Chromium extension (`extension/`) and a
  driver (`plugins/browser-extension/`) let an agent drive the running browser —
  your tabs, your logins, your extensions — with no relaunch and no
  `--remote-debugging-port`. `openwebhands extension` serves MCP over stdio
  against it; the CLI prints the loopback relay URL and the pairing token.
  - transport: a loopback WebSocket, token-checked in constant time, refusing a
    protocol-version mismatch rather than half-working
  - the extension runs every command through `chrome.debugger`, so the agent sees
    exactly the CDP surface the launched driver sees
  - agent tabs live in a collapsed "agent" group; idle tabs detach
  - **handoff**: a card in a closed shadow root hands the tab to the person for a
    login, a 2FA prompt or a payment, and only a real click on Continue resumes
    the agent. A page cannot forge it.
  - **lend a tab**: the toolbar button hands an open tab to the agent, and takes
    it back mid-work
  - `contracts.Browser` is now the only thing the CLI depends on: the workspace
    pool takes the interface and treats an isolated browser context as an optional
    driver capability

### Changed

- **Calls answer instead of going quiet.** Every tool now emits an MCP progress
  notification when it starts, and another naming how long it took once a call
  passes one second. A client that sent no progress token pays nothing.
- **Action ceilings cut to the point where waiting stops being about the page.**
  `defaultActionTimeout` 30 s → 8 s, `clickOperationTimeout` 15 s → 8 s,
  `defaultNavTimeout` 45 s → 12 s, `actionAttempts` 3 → 2. A click that cannot
  land now costs seconds rather than most of a minute, and navigation no longer
  waits for adverts.
- **An unusable control says why, once.** A control that is not visible, disabled
  or still moving returns immediately with that reason instead of being retried
  until a timeout. Retries are reserved for the failure they can actually fix: a
  handle that a re-render killed.

### Removed

- **Four tools that were not access**: `browser_pdf`, `browser_emulate`,
  `browser_objects` (a duplicate of `look`) and `browser_totp` (2FA belongs to
  the person, not the agent).
- **`browser_pause` / `browser_resume`.** They were built on the tenant takeover
  page and now refuse over stdio. They come back when the browser extension can
  hand a tab to the person locally.
- **`plugins/observer-metrics`** — a second HTTP listener for a local tool — and
  **`contracts.LLM`**, an unused seam whose own comment said it was not an agent.

- **The hosted multi-tenant axis.** `plugins/protocol-http` (bearer tokens,
  tenant workspaces, live view, takeover), `plugins/limits-default`,
  `plugins/observer-webhook`, and the `mcp-http`, `healthcheck`, `start`,
  `status` and `stop` commands that existed to serve them. This is a local tool:
  one operator, one browser, one daemon. About 2,780 lines go, and the binary
  drops from 26 MB to 17 MB. The socket transport (`serve`) stays — it is how the
  CLI talks to its own daemon.
- **The trafilatura extractor** (`plugins/extract-trafilatura`) and its PDF
  reader. Reading the web is solved elsewhere; this project is about driving it.
  `browser_read` now uses the mapper's native markdown path and falls back to
  page text, which is truthful rather than summarised.
- **Tenant configuration**: `http_token`, `tokens`, `tls_cert`, `tls_key`,
  `allow_localhost`, `max_requests_per_minute`, `max_concurrent` and
  `workspace_idle_minutes` are gone from `Config`, `config.yaml` and the
  environment.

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
