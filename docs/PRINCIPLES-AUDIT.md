# Principles audit

*Does the architecture follow the project's principles? Answered against the code,
not from memory. October 2026.*

## The principles

1. Everything is a plugin.
2. A clean browser **for** agents — not an agent itself.
3. The framework does most of the hard part itself.
4. Agents browse simply.
5. Agents understand the site properly and navigate deliberately — they do not
   estimate, predict, or guess.

## Verdicts

### 1. Everything is a plugin — ✅ (after a fix this round)

**Modules.** 17 plugin modules; every capability sits behind a `contracts`
interface: `Browser`, `Tab`, `PageMapper`, `ActionDispatcher`, `Observer`,
`SessionStore`, `EventBus`, `LLM`, `Workspace`, `WorkspacePool`, `Manifest`. No
capability is hard-coded in a core.

**Lifecycle.** It was *not* uniform: `bootstrap` hand-wired `Init`/`Start`/`Stop`
for each plugin, and the protocols were started individually in each run mode.
Fixed: `kernel.Registry` now runs one lifecycle for all of them — `Start` in
order, `Stop` in reverse, and a failure stops the plugins already started.
Protocols register through the same path (`Registry.Add`). Verified live: the
daemon starts through the registry and answers `ping`.

**Honest nuance.** Nine of the seventeen are *factories*, not singletons:
`action-*`, `mapper-zerodom`, `browser-lightpanda`, `dispatcher-default` are
instantiated **per client workspace**, because isolation needs per-client state
(see v0.16). A singleton plugin registry cannot hold them, and that is correct,
not a violation — the dispatcher is a package precisely so the CLI and SDK share
one implementation. There is also no *dynamic* loading: Go cannot safely load
plugins across versions, so plugins are compiled in and registered. That is
normal, but it is not a plugin system in the "drop a file in" sense.

### 2. A browser for agents, not an agent — ✅ verified

No `Agent`, `Task` or `Result` type exists; `contracts/boundary_test.go` fails the
build if one reappears. Nothing owns a goal→steps loop. The recipe runner replays
an *authored* sequence — it never decides what to do. A2A was deliberately not
built for this reason. The boundary is enforced, not merely documented.

### 3. The framework does the hard part itself — ✅

The framework owns, so the agent does not: page state and element resolution,
actionability waits (visible + enabled), **retry with re-resolution** after a
re-render, bounded waits (rod waits forever by default — we capped it), stable
refs scoped per page, delta-only responses, sessions and storage, console/network/
dialog capture with **auto-dismissed dialogs**, deep locators (cross-origin
iframes and shadow DOM, resolved to real elements), device emulation, request
blocking, per-client workspaces, and native 2FA.

The agent is never asked to manage state, write a selector, or sleep.

### 4. Agents browse simply — ✅

The surface is small and human-shaped: `open`, `snapshot`/`map`, then act on
`[ref]`. Refs are stable across commands. The caveat is that the agent still
chooses *which* of `snapshot` / `map` / `find` / `read` to use — inherent to
giving an agent primitives rather than a loop, and now covered explicitly in the
skill.

### 5. Understand properly, not estimate — ⚠️ → ✅ (fixed this round)

**The engine was already right.** It gives a faithful, structured view: the
accessibility tree (`snapshot`), indexed interactive elements with names (`map`),
`find` by text/regex/role reaching into frames and shadow DOM, deterministic
`extract` with no model guessing, and `assert` for verification. Article III says
deterministic where you can, AI only where you must — and it holds.

**The instructions were wrong.** `skills/agentbrowser/SKILL.md` documented 16 of
37 commands. Missing: `find`, `assert`, `ask`, `totp`, `console`, `network`,
`dialogs`, `emulate`, `pdf`, `screenshot`, `block`, `eval`, `extract` — and, most
damagingly, any instruction to **verify**. The skill now leads with a discipline:
look before acting, locate rather than guess, read the delta, **verify with
`assert`**, wait rather than sleep, and never invent a selector. A test
(`apps/cli/skill_test.go`) fails if a command is ever missing from the skill
again.

## Remaining gaps — stated plainly

- **Live verification is now real, but partial.** As of v0.22 the browser path
  runs for real: `scripts/live-test.py` drives Chrome for Testing 153 (headless)
  end to end and passes **17/17** — attach, navigate, map, the accessibility
  snapshot, `find` by text and by role, read, eval, screenshot, console capture,
  tabs, `assert` both ways, and the six-step login recipe. The first live run
  found **three real bugs**, all now fixed: a deadlock in the event watcher that
  made *every* browser operation hang for 30 seconds, a per-connection workspace
  regression that silently broke the daemon, and an assertion that failed
  silently. None of these were visible to the compiler or the unit tests.
  **Still not covered live:** deep locators into shadow DOM and cross-origin
  iframes, device emulation, request blocking, PDF export, select/check/upload/
  submit, network capture, session save/load, and TOTP. Treat those as unproven.
- **`contracts.LLM` has no implementation.** It is a declared extension point, not
  a capability in use. Article III means this is fine — but it is a stub.
- **Compiled-in plugins only.** No dynamic loading, by design.
- **The skill must stay in sync** — now guarded by a test, but the guard is a
  substring check, not a proof of correctness.
