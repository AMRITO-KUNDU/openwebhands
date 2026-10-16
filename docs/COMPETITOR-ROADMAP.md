# agentbrowser — competitor roadmap

*What to build next to compete with the field, October 2026. Filtered through the
project's defining constraint: we are a browser **for** agents, not an agent
(Constitution, Article XIII). Every item below is a **primitive the caller
composes** — never a decision we make for it.*

---

## 1. The filter

A rival feature is only worth copying if it is a *primitive*. "Goal → steps
planner" is not (that is the caller's loop). "Route a request" is. Applying the
filter to the whole field leaves a short, high-value list — and it removes most
of what browser-use, Skyvern and the big-tech CUAs do, because that is agent
behaviour, not browser behaviour.

---

## 2. Parity matrix

| Capability | Who has it | Us | Priority |
|---|---|---|---|
| Accessibility-tree perception + refs | Playwright MCP, browser-use | **have** | — |
| Delta-only responses, token caps | us | **have** | — |
| CLI + daemon + skill | browser-use harness | **have** | — |
| Session save/restore, TOTP 2FA | Playwright, Skyvern | **have** | — |
| Assertions | Playwright MCP | **have** | — |
| Console / network / dialogs capture | browser-use | **have (v0.10)** | — |
| Screenshot / vision readiness | Playwright MCP, Skyvern | **have (v0.10)** | — |
| Launch mode + proxy / UA | Browserbase, Steel | **have (v0.10)** | — |
| Human handoff (`ask`) | BrowserMCP | **have (v0.10)** | — |
| **Actionability waits + retry/re-resolve** | Stagehand (self-healing), browser-use | **have (v0.11)** | — |
| **Network interception / mocking** | Playwright MCP | no | **P1** |
| **Semantic find / observe** | Stagehand, Playwright MCP `find` | no | **P1** |
| **Deep locators (iframes incl. cross-origin, shadow DOM)** | Playwright MCP, Stagehand | **have (v0.14)** | — |
| **HTTP transport (Streamable HTTP)** | Playwright MCP, others | **have (v0.15)** | — |
| PDF export | Playwright MCP | no | P2 |
| Tracing / action recording | Playwright MCP, Chrome DevTools MCP | no | P2 |
| Performance / Core Web Vitals | Chrome DevTools MCP | no | P2 |
| Device emulation (viewport, geo, TZ, offline) | Playwright MCP, Chrome DevTools MCP | no | P2 |
| Credential vault (1Password/Bitwarden) | Skyvern | no | P2 |
| Stealth profile (Patchright/Camoufox) | browser-use cloud, Anchor | no | P2 |
| Deterministic record → replay | Stagehand | recipe runner exists | P2 |
| Per-client workspaces (isolated tab + refs) | — (nobody) | **have (v0.16)** | — |
| Go SDK / embeddable library | — (nobody) | **have (v0.17)** | — |
| Verified benchmark harness | browser-use | no | P3 |

---

## 3. Tier 1 — build these next

**1. Resilience: actionability waits + retry with re-resolution.** *(done, v0.11)*
Every action now waits for the element to be visible and enabled, and retries
with re-resolution up to three times — a page that re-renders between `map` and
`click` is the single most common real-world failure. This is the framework's
job, and it is the gap that most often makes rivals "work in the demo, fail on
the site."

**2. Network interception / mocking.** Route, block, stub and rewrite requests.
Playwright MCP ships this and we only observe. It unlocks: deterministic tests
(block the ad/tracker that changes every run), offline fixtures, and speed
(block images/fonts for a text-only read). A `browser_route` primitive the caller
configures — a primitive, not a decision.

**3. Semantic find / observe.** `browser_find "<description>"` → candidate refs.
Stagehand's `observe` and Playwright MCP's `browser_find` both do this, and it is
the single biggest ergonomics win for a coding agent: instead of mapping the whole
page, the agent asks "which element is the login button?" Deterministic text/regex
first; an optional LLM path (LLM-as-function, never a loop) for fuzzy matches.

**4. Deep locators.** *(done, v0.14)* `map` and `find` traverse open shadow roots
and iframes — **including cross-origin ones**, descended at the CDP level rather
than through `contentDocument` — and deep handles resolve to a real element, so
normal mouse/keyboard actions work inside them. Closed shadow roots remain out of
reach, as they are for every rival that reads the DOM.

**5. HTTP transport.** *(done, v0.15)* The same tools are now served over MCP
Streamable HTTP, so many agents share one daemon (`agentbrowser mcp-http`). A2A
is deliberately **not** built: its model is agent-to-agent task delegation, which
would cast us as an agent and break Article XIII. The **Go SDK / embeddable
library** remains — the thing no rival has.

---

## 4. Tier 2 — parity and depth

- **PDF export** — trivial, expected, cheap parity with Playwright MCP.
- **Tracing / action recording** — every action already emits a bus event; add an
  optional screenshot-per-step and a replayable trace file.
- **Performance inspection** — Core Web Vitals, request timings, a Lighthouse-ish
  summary. Chrome DevTools MCP owns this; a coding agent debugging a slow page
  wants it.
- **Device emulation** — viewport, geolocation, timezone, locale, offline, CPU
  throttling. All CDP one-liners once wired.
- **Credential vault integration** — 1Password / Bitwarden, so credentials never
  pass through the model (Skyvern's approach; the safe one).
- **Stealth profile** — integrate Patchright/Camoufox as a launch profile. We
  already have launch mode + proxy; stealth is the missing half. (Ethics: Article
  VI still forbids evasion as a *goal*; this is for sites that block legitimate
  automation.)
- **Deterministic record → replay** — the recipe runner exists; add a recorder
  that turns a driven session into a recipe.
- **Per-client workspaces.** *(done, v0.16)* Each client (a daemon connection, or
  an MCP session) gets its own tab, mapper and dispatcher, so two agents sharing
  one daemon keep their own page and their own refs. Isolating only the tab would
  not be enough — the mapper's ref map is shared mutable state.

---

## 5. Tier 3 — differentiators (nobody has these)

- **Go SDK + embeddable engine** — no rival ships a Go core; Go teams have
  nothing to embed.
- **Verified benchmark harness** — an open, reproducible runner. Attacks the
  field's weakest point (vendor-judged numbers).
- **Cost/throughput leadership** — Lightpanda's profile + deltas + no runtime.
- **Per-step reliability reporting** — publish the compounding-success math the
  incumbents hide.

---

## 6. What we will NOT build (the boundary)

No goal→steps planner. No autonomous task runner. No "agent mode". No
"do this for me" endpoint. No built-in decision about which element to act on.
Those are the caller's loop, and building them would make us a second-rate agent
instead of a first-rate browser (Article XIII — enforced by a test).

---

## 7. Recommendation

**Next: full request mocking.** Resilience, `find`, blocking, emulation, deep
locators, HTTP transport, per-client isolation and the Go SDK have all shipped
(v0.11–v0.17). What remains is route/stub mocking — blocking a request is done,
rewriting a response is not — and the verified benchmark number, deferred while
the project is built in the dark.
