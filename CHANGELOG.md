# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to
follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The project is pre-1.0 and built in the open; interfaces may change between minor
versions until 1.0.

## [Unreleased]

Nothing yet.

## [0.20.0]

### Added
- **Enterprise deployment surface** for `mcp-http`: bearer-token authentication
  (constant-time, `/healthz` and `/readyz` open), optional TLS, request timeouts,
  an `X-Request-Id` on every response, and a graceful shutdown that drains.
- **Health and readiness endpoints**, and an `agentbrowser healthcheck` command
  that works in a distroless image — no shell, no curl.
- **Workspace lifecycle**: idle workspaces are reaped and their tabs closed, the
  socket daemon releases a client's workspace on disconnect, and
  `AGENTBROWSER_MAX_WORKSPACES` caps concurrency. Without this a long-running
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
- `skills/agentbrowser/SKILL.md` rewritten: it documented 16 of 37 commands and
  gave no instruction to verify. It now leads with a discipline — look before
  acting, locate rather than guess, read the delta, verify with `assert`, wait
  rather than sleep.
- `observer-events` no longer delegates to itself when the registry hands it the
  same dependency set.

## [0.17.0]

### Added
- **Embeddable Go SDK** (`sdk/`, package `agentbrowser`): the whole engine as a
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
- **MCP over Streamable HTTP** (`agentbrowser mcp-http`), so many agents share one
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
- Launch mode with proxy and user-agent; `agentbrowser ask` for human handoff.

## [0.9.0]

### Fixed
- Bugs found by the first live run on Chrome: the accessibility `nodeId` is a
  string, not an int; `wait`/`eval` need the script wrapped as a function; refs
  were global rather than per page; closing the daemon killed an attached browser.

### Added
- The first tests: `asJSFunc`, ref scoping, `Diff`, `RunRecipe`.

## [0.8.0]

### Added
- Recipe runner and benchmark harness: `agentbrowser run`, `agentbrowser bench`,
  and `docs/BENCHMARK.md`.

## [0.7.0]

### Added
- Native TOTP 2FA, `browser_eval` / `browser_extract` / `browser_assert`, and
  `docs/CONSTITUTION.md`.

## [0.6.0]

### Added
- CLI + Unix-socket daemon (`agentbrowser serve`) and the agent-facing skill.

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
