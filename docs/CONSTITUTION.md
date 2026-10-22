# The openwebhands Constitution

A project, like a nation, is stronger when it takes the best of what already
exists rather than reinventing everything. This document records the ideas we
borrow, from whom, and why — and the principles we hold regardless of who is
ahead this year. It is the standing law of the project; features are judged
against it.

## Preamble

`openwebhands` is a **browser for AI coding agents**: a single, self-hostable
binary that lets Claude Code, Codex, Cursor or a custom agent move around the
web the way a person does — navigate, read, fill, verify — while the framework
carries the hard parts (session, waits, element resolution, refs). It is a
*tool*, not another agent: the control loop belongs to the caller.

## The Articles

**I. Structure over pixels.** Read the page as its accessibility tree and DOM,
not screenshots. Structured, deterministic, cheap, no vision model needed.
*(Borrowed from: Playwright MCP, browser-use.)*

**II. Numbered, addressable elements.** Every interactive element gets a stable
ref; the agent says "click 3", never "author a selector". Refs survive
re-renders and repeated reads — and reach past the top document, into iframes
and shadow roots, because that is where real sites hide their controls.
*(Borrowed from: browser-use; our own stability and depth layer.)*

**III. Deterministic where you can, AI only where you must.** Prefer plain
selectors and code; drop to a model only where selectors rot. Extraction by CSS
selector is deterministic; no LLM required. *(Borrowed from: Stagehand.)*

**IV. Vision is a fallback, not a foundation.** Canvas-heavy and hostile pages
defeat structure; keep a visual path for those. *(Borrowed from: Skyvern,
Magnitude. Planned.)*

**V. Cheap by default.** Never pay for the whole page twice. Actions return only
the **delta**; reads are capped and pageable; outputs carry token estimates.
*(Our own, informed by browser-use's token discipline.)*

**VI. Be the human's browser.** The durable way past logins is the user's own
signed-in session, plus native 2FA. Where a site puts a check in front of a session
that is otherwise legitimate, we carry the tools a person would use: stealth on by
default, so the tells that mark a headless browser do not block it, and an optional
solver account the caller supplies to answer a challenge. It is not a bespoke bypass
of a particular site's security, and the account is the caller's to hold.
*(Borrowed from: Playwright storage-state, Skyvern's TOTP, Browserbase and Steel's
stealth; the line we draw is our own.)*

**VII. Verify, don't assume.** Every action can be checked (`assert`); the agent
confirms the result rather than guessing. *(Borrowed from: Playwright MCP's
assertions.)*

**VIII. One binary, deployable anywhere.** Go, no runtime, static build; the
browser connects lazily so the server starts before a browser exists.
*(Our own.)*

**IX. Many surfaces, one core.** The same engine is served over **MCP** (stdio
and Streamable HTTP), a **CLI + daemon**, and a **skill** file — because coding
agents increasingly prefer CLI + skills, while MCP suits persistent agentic
loops, and HTTP lets many agents share one browser. *(Borrowed from: browser-use's
harness, and Microsoft's own guidance.)*

**X. Extensible by contract.** Everything is a plugin behind an interface
(`contracts` + `kernel`); the core never hard-codes a capability. *(Our own.)*

**XI. Evidence over claims.** A browser framework is only as good as its
measured success on real sites. Publish numbers on public benchmarks.
*(Borrowed from: browser-use's benchmark culture. Planned.)*

**XII. Portable memory.** Sessions (cookies + storage) save and restore, so work
resumes instead of re-authenticating. *(Borrowed from: Playwright storage-state.)*

**XIII. A browser for agents, not an agent.** The framework owns the *how* —
state, waits, element resolution, refs, sessions, observation. It never owns the
*what* or the *why*: no goal→steps loop, no autonomous task runner, no built-in
planner. A caller — a coding agent, a script, a person — decides what to do next;
we make each step reliable and cheap. Anything that would make us choose the next
action is out of order, however tempting it looks in a demo. This is the one rule
that, if broken, makes the project pointless: a second-rate agent is worth less
than a first-rate browser. *(Our own.)*

## The capability map — what came from where

| Capability | Borrowed from | Status |
|---|---|---|
| Accessibility-tree perception | Playwright MCP, browser-use | done |
| Indexed interactive elements + stable refs | browser-use (+ our stability) | done |
| Delta-only action responses | our own | done |
| Deterministic extract by selector | Stagehand | done |
| Eval / scripting primitive | Playwright MCP | done |
| Assertions (PASS/FAIL) | Playwright MCP | done |
| Session save/restore | Playwright storage-state | done |
| Native TOTP 2FA | Skyvern | done |
| Tabs, history, reload | Playwright MCP | done |
| CLI + daemon + skill | browser-use harness, MS guidance | done |
| MCP over stdio | Playwright MCP, browser-use | done |
| MCP over Streamable HTTP (shared daemon) | Playwright MCP | done |
| Per-client workspaces (isolated tab + refs) | — (nobody) | done |
| Deployment hardening (auth, TLS, probes, limits) | our own | done |
| Multi-tenant tokens + audit trail | our own | done |
| Perception surface: one `look`, act by name | our own | done |
| Resilience ladder + measured corpus | Playwright (semantics), our own | done |
| Go SDK / embeddable library | — (nobody) | done |
| Per-tool metrics | our own | done |
| Plugin architecture (contracts/kernel) | our own | done |
| Actionability waits + retry / re-resolve | Stagehand, browser-use | done |
| Semantic find / observe | Stagehand, Playwright MCP | done |
| Request blocking (determinism) | Playwright MCP | done (full mock planned) |
| Device emulation | Playwright MCP, Chrome DevTools MCP | done |
| Deep locators (iframes incl. cross-origin, shadow DOM) | Playwright MCP, Stagehand | done |
| PDF export | Playwright MCP | done |
| Event/watchdog layer (console, network, dialogs) | browser-use | done |
| Screenshot / vision readiness | Playwright MCP, Skyvern | done |
| Launch mode + proxy / user-agent | Browserbase, Steel | done |
| Human handoff (`ask`) | Browser MCP's `browser_ask_user` | done |
| Vision fallback (OmniParser/SoM) | Skyvern, Magnitude, Microsoft | partial — screenshot done, vision model planned |
| Structured extract with schema + LLM | Stagehand, browser-use | planned (LLM as a function, never a loop) |
| Stealth / proxies / cloud browsers | browser-use, Steel, Browserbase | done (stealth on by default; proxies; solver integration) |
| Benchmarks (WebVoyager, Online-Mind2Web) | browser-use | planned |
| Workflow record & deterministic replay | Stagehand | planned |

## Amendment

A new capability is admitted only if it (a) fits behind a `contracts`
interface, (b) respects the Articles above — in particular I, III, V and VI —
and (c) can be measured. Anything that would make the project an agent (Article
XIII), or that requires evading a site's controls (Article VI), is out of order.
