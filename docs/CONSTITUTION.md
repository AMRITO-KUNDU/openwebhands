# The OpenWebHands Constitution

A project, like a nation, is stronger when it takes the best of what already exists rather than reinventing everything. This document records the ideas we borrow, from whom, and why — and the principles we hold regardless of who is ahead this year. It is the standing law of the project; features are judged against it.

## Preamble

`openwebhands` is a **browser for AI coding agents**: a single, self-hostable binary that lets Claude Code, Codex, Cursor or a custom agent move around the web the way a person does — navigate, read, fill, verify — while the framework carries the hard parts (state, waits, element resolution, handles). It is a *tool*, not another agent: the control loop belongs to the caller.

## The Articles

**I. Structure over pixels.** Read the page as its accessibility tree and DOM, not screenshots. Structured, deterministic, cheap, no vision model needed. *(Borrowed from: Playwright MCP, browser-use.)*

**II. Addressable elements.** Give agents stable handles, while preferring accessible names in the page's original language and script. Handles should survive ordinary re-renders and reach controls inside iframes and shadow roots where possible. *(Borrowed from: browser-use; our own stability and depth layer.)*

**III. Deterministic where you can, AI only where you must.** Prefer plain selectors and code; drop to a model only where selectors rot. Extraction by CSS selector is deterministic; no LLM required. *(Borrowed from: Stagehand.)*

**IV. Vision is a fallback, not a foundation.** Canvas-heavy and hostile pages defeat structure; keep a visual path for those. *(Borrowed from: Skyvern, Magnitude. Planned.)*

**V. Cheap by default.** Never pay for the whole page twice. Actions return only the **delta**; reads are capped and pageable; outputs carry token estimates. *(Our own, informed by browser-use's token discipline.)*

**VI. Be the human's browser, with clear boundaries.** Prefer the user's own authorized signed-in session and native 2FA. A configurable stealth setting is enabled by default; it is not permission to access a site. Challenge handling is bounded to waiting for some interstitials, trying supported visible checkboxes, handing a challenge to a person, or using an operator-configured solver account. It is not guaranteed, and must not grow into site-specific bypasses or continue after an explicit denial. The caller is responsible for the provider account and for following the site's rules. *(Borrowed from: Playwright storage-state, Skyvern's TOTP, Browserbase and Steel's stealth; the line we draw is our own.)*

**VII. Verify, don't assume.** Every action can be checked (`browser_assert`); the caller confirms the result rather than guessing. *(Borrowed from: Playwright MCP's assertions.)*

**VIII. One binary, deployable anywhere.** Go, no runtime, static build; the browser connects lazily so the server starts before a browser exists. *(Our own.)*

**IX. Many surfaces, one core.** The same engine is served over **MCP** (stdio and Streamable HTTP), a **CLI + daemon**, and a **skill** file. MCP suits persistent agentic loops, the CLI suits scripts and coding agents, and HTTP lets authenticated tenants share one service. *(Borrowed from: browser-use's harness, and Microsoft's own guidance.)*

**X. Extensible by contract.** Everything is a plugin behind an interface (`contracts` + `kernel`); the core never hard-codes a capability. *(Our own.)*

**XI. Evidence over claims.** A browser framework is only as good as its measured success on real sites. Publish numbers with the conditions and limitations that produced them. *(Borrowed from: browser-use's benchmark culture.)*

**XII. Portable memory.** Sessions (cookies + storage) save and restore, so work resumes instead of re-authenticating. *(Borrowed from: Playwright storage-state.)*

**XIII. A browser for agents, not an agent.** The framework owns the *how* — state, waits, element resolution, handles, sessions, observation. It never owns the *what* or the *why*: no goal→steps loop, no autonomous task runner, no built-in planner. A caller — a coding agent, a script, a person — decides what to do next; we make each step reliable and cheap. Anything that would make us choose the next action is out of order, however tempting it looks in a demo. This is the one rule that, if broken, makes the project pointless: a second-rate agent is worth less than a first-rate browser. *(Our own.)*

## The capability map — what came from where

| Capability | Borrowed from | Status |
|---|---|---|
| Accessibility-tree perception | Playwright MCP, browser-use | done |
| Indexed interactive elements + stable handles | browser-use (+ our stability) | done |
| Delta-only action responses | our own | done |
| Deterministic extract by selector | Stagehand | done |
| Eval / scripting primitive | Playwright MCP | done |
| Assertions (PASS/FAIL) | Playwright MCP | done |
| Session save/restore | Playwright storage-state | done |
| Native TOTP 2FA | Skyvern | done |
| Tabs, history, reload | Playwright MCP | done |
| CLI + daemon + skill | browser-use harness, MS guidance | done |
| MCP over stdio | Playwright MCP, browser-use | done |
| MCP over Streamable HTTP (legacy sessions + 2026 stateless requests) | Playwright MCP | done |
| HTTP tenant workspaces (isolated context + tab + handles) | — (nobody) | done |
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
| Screenshot / vision readiness | Playwright MCP, Skyvern | partial — screenshot done, vision model planned |
| Structured extract with schema + LLM | Stagehand, browser-use | planned (LLM as a function, never a loop) |
| Stealth setting, proxies, and configured solver integration | browser-use, Steel, Browserbase | done; operators control configuration and use |
| Benchmarks (WebVoyager, Online-Mind2Web) | browser-use | planned |
| Workflow record & deterministic replay | Stagehand | planned (persistent recording/replay remains future work) |
| Caller-explicit inline run record (redacted before/after diff and check) | our own | done in expanded MCP profile; not persisted |
| Tenant-scoped human pause, takeover, and same-workspace continuation | our own | partial: authenticated HTTP tenants, accessible controls, 15-minute lease |
| Repeatable browser-workflow completion and recovery metrics | our own | done for deterministic local fixtures; not a live-site benchmark |

## Amendment

A new capability is admitted only if it (a) fits behind a `contracts` interface, (b) respects the Articles above — in particular I, III, V and VI — and (c) can be measured. Anything that would make the project an agent (Article XIII), add a site-specific bypass, or continue after an explicit access denial is out of order.
