# Project design

## What this is

OpenWebHands is a browser-control layer for external AI harnesses. It connects a real Chrome/Chromium browser to MCP, a CLI/daemon, or an embedded Go caller. The caller supplies the model, goal, and decisions; OpenWebHands observes the page, performs explicit browser actions, waits, and reports results. It does not contain an autonomous planning loop.

The product is built around three commitments: keep page state compact, act on controls by their visible accessible names, and make multi-step browser work composable without taking control away from the caller.

## Interaction model

1. `browser_look` exposes actionable controls and their current state; `browser_read` and `browser_screenshot` provide additional context when useful.
2. The caller may use a unique accessible name in the page's original language and script, or a current handle. The mapper does not translate or infer synonyms. Ambiguous names are refused.
3. `browser_click`, `browser_fill`, and other action tools report what changed. `browser_act` accepts a typed sequence chosen by the caller; later steps resolve against the page state produced by earlier steps.
4. The caller verifies important outcomes with another observation or an assertion before choosing what to do next.

This supports Japanese, Hindi, Arabic, and other Unicode page labels without transliteration. It does not provide general language understanding or translation; that belongs to the external harness.

## Architecture

```text
MCP / CLI / Go caller
        │
        ▼
protocol plugins ──▶ kernel lifecycle + event bus
        │
        ├── page mapper       accessibility/DOM state and visible labels
        ├── action plugins    fill, click, navigation, wait, and other actions
        ├── observer plugins  console, network, dialogs, and metrics
        └── browser backend   Chrome DevTools Protocol via go-rod
                               │
                               ▼
                         Chrome / Chromium
```

`contracts/` defines shared interfaces and data. `kernel/` wires dependencies and plugin lifecycles. `plugins/` contains the browser, mapping, action, protocol, and observer implementations. `apps/cli/` assembles the runnable binary. The same core is available as a Go SDK under `sdk/`; `sdk/python/` provides a lightweight stdio client.

## HTTP and workspaces

The HTTP server requires bearer-token authentication before it starts. Tokens map to tenant identities; each tenant gets an isolated browser context, tab, mapper, and page handles. A request that cannot obtain its tenant workspace fails closed rather than falling back to a shared default tab. Tenants still share the Chrome process and operating-system account, so separate processes or containers are appropriate for hostile trust boundaries.

The HTTP transport preserves the stateful session path for older supported MCP clients and routes protocol version `2026-07-28` to a stateless per-request handler. Both paths carry the authenticated tenant context into tool handling. Browser workspaces remain in process memory, so multi-replica deployments must keep a tenant's requests on the same replica.

## Reliability and limits

The framework waits on page conditions rather than fixed sleeps where possible, resolves names against the current page, and provides structured results so a caller can verify what happened. A bounded popup wait follows a new page when a click opens one. These mechanisms improve reliability but do not guarantee compatibility with every website, accessibility implementation, browser version, or challenge.

Access-control handling is deliberately conservative. The repository has no built-in browser-fingerprint masking, CAPTCHA-solving, proxy-pool rotation, or challenge-page retry feature. The optional User-Agent override is for compatibility testing, not access-control evasion. When its page mapper recognizes a bot-protection interstitial or access denial, it labels the page and tells the caller to stop. No challenge metadata is sent to a solver service. A single operator-configured proxy is available as an ordinary network route; it is not rotated to evade restrictions.

## Project boundary

OpenWebHands owns browser state, element resolution, waits, sessions, and observation. The caller owns task decomposition, action selection, and deciding whether the result is correct. A feature that chooses the next action would turn the project into an agent and is outside its design.

For current tool schemas and examples, see [API reference](API.md) and [Build an AI harness](HARNESS.md). For contributor rules, see [CONTRIBUTING.md](../CONTRIBUTING.md) and the [Constitution](CONSTITUTION.md). For deployment and security settings, see [Deployment](DEPLOYMENT.md).
