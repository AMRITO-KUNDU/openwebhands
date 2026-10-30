# API reference

This page describes the APIs shipped in the repository. The MCP server's runtime schema is authoritative: call `tools/list` on the server you are using rather than copying an old schema from a document.

## MCP tools

OpenWebHands exposes the Model Context Protocol over stdio and Streamable HTTP. The default profile includes these 15 browsing tools:

- `browser_look`, `browser_read`, and `browser_screenshot` to observe the page;
- `browser_click`, `browser_fill`, `browser_hover`, `browser_keys`, `browser_scroll`, and `browser_act` to interact;
- `browser_navigate`, `browser_back`, and `browser_wait` for navigation and readiness;
- `browser_ask` to hand a blocking step to a person;
- `browser_pause` and `browser_resume` to pause or resume an authenticated HTTP tenant workspace for a human takeover. These two tools require tenant-scoped HTTP authentication; stdio-only sessions do not have a tenant-bound remote takeover view.

Set `OPENWEBHANDS_TOOLS=all` to expose the expanded tool surface. Use `tools/list` to get the names, descriptions, and exact JSON Schemas enabled by that server. Do not assume the expanded count or schema is stable across versions.

Prefer a control's accessible name in the same language and script shown on the page. A name is resolved against the live page immediately before the action; duplicate matches fail instead of guessing. A handle returned by `browser_look` is also accepted, but is tied to the current page/workspace and may become stale after a navigation or reconnect.

### Multi-step calls

`browser_act` accepts a typed array of caller-chosen steps. It does not plan the task or decide what comes next.

```json
{
  "name": "browser_act",
  "arguments": {
    "steps": [
      {"action": "fill", "target": "住所", "value": "東京都渋谷区"},
      {"action": "click", "target": "次へ"}
    ]
  }
}
```

The result includes structured completion status, step counts, the failing step (if any), per-step results, and available page deltas. See [Build an AI harness](HARNESS.md) for a complete example and safe verification loop.

### Run records and human takeover

With `OPENWEBHANDS_TOOLS=all`, `browser_run_record` runs only the caller-provided steps and assertion condition, then returns an inline, versioned record with before-state, action/result summaries, after-state, a redacted page diff, a PASS/FAIL check, and a SHA-256 digest. It is not written to disk or appended to the audit log. Submitted values, scripts, assertion source, URL query strings, and URL fragments are omitted; visible control labels, page titles, and target names remain in the record, so callers should still treat it as page-derived data. The digest lets a consumer detect changes to the returned JSON, but is not a signature or a persisted audit guarantee.

For an authenticated HTTP tenant, `browser_pause` blocks new MCP tool calls while a person operates the same in-memory tenant workspace at `/takeover`; `browser_resume` releases the pause but does not choose or perform the next agent action. A pause is refused if an automated operation is already in flight and expires after 15 minutes. The panel exposes explicit click, fill, select, check/uncheck, and submit actions for accessible targets; it does not provide arbitrary pixel control for canvas-only or unnamed controls. Ambiguous targets are refused rather than guessed. Pause state and workspaces are process-local, so keep a tenant pinned to one replica. The panel's browser-view URL may carry a query-string bearer token; treat it as sensitive. Its POST controls use bearer authentication rather than accepting query-string tokens.

## HTTP transport and protocol versions

The HTTP endpoint is `/mcp` and requires `Authorization: Bearer <token>` on every MCP request. Configure `OPENWEBHANDS_HTTP_TOKEN` for one tenant or `OPENWEBHANDS_TOKENS` for named tenants. Health and readiness probes are separate routes and intentionally unauthenticated.

The authenticated takeover endpoints are `GET /takeover`, `GET /takeover/state`, and bearer-authenticated `POST /takeover/start`, `/takeover/action`, and `/takeover/end`. They resolve the workspace from the authenticated tenant identity; callers cannot select another tenant or browser session in request parameters.

The transport routes MCP `2026-07-28` requests to the SDK's stateless handler: each request carries its own protocol context, no persistent `Mcp-Session-Id` is issued, and the client should use the protocol's per-request discovery/call flow. Older supported MCP clients retain the stateful session path for compatibility. Both paths use the authenticated tenant workspace. With multiple replicas, route all requests for a tenant to the same replica because browser workspaces live in process memory. See the [deployment guide](DEPLOYMENT.md) for host protection, limits, and scaling.

For integrations, use an MCP SDK that supports the protocol version and transport mode you choose. Avoid hand-crafting discovery headers; the SDK supplies the protocol metadata correctly.

## Go interfaces and embedded use

The embeddable Go package lives under [`sdk/`](../sdk/). Shared interfaces and data types live under [`contracts/`](../contracts/), and plugin lifecycle/wiring lives under [`kernel/`](../kernel/). The SDK is part of this repository's multi-module workspace and uses local sibling modules; see the [Go SDK guide](GO_SDK.md) for a runnable example and workspace details. Go documentation is generated from those source packages; use their exported declarations as the signature reference.

The project is a multi-module Go workspace. From the repository root, build with:

```bash
go build all
go build -o openwebhands ./apps/cli
```

## Python client

[`sdk/python/`](../sdk/python/) is a dependency-free Python client for the local stdio server. It provides JSON-RPC/MCP plumbing and a generic `call_tool` method. The server's `tools/list` response is the current tool catalog. See its [README](../sdk/python/README.md) for installation and an example.

## CLI and configuration

Run `openwebhands --help` for the command list and `openwebhands <command> --help` for command-specific flags. Configuration defaults and environment variables are documented in [`config.yaml`](../config.yaml) and the [deployment guide](DEPLOYMENT.md). For build and test commands, see [Development](DEVELOPMENT.md).
