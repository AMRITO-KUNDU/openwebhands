# API reference

This page describes the APIs shipped in the repository. The MCP server's runtime schema is authoritative: call `tools/list` on the server you are using rather than copying an old schema from a document.

## MCP tools

OpenWebHands exposes the Model Context Protocol over stdio and Streamable HTTP. The default profile includes these 13 browsing tools:

- `browser_look`, `browser_read`, and `browser_screenshot` to observe the page;
- `browser_click`, `browser_fill`, `browser_hover`, `browser_keys`, `browser_scroll`, and `browser_act` to interact;
- `browser_navigate`, `browser_back`, and `browser_wait` for navigation and readiness;
- `browser_ask` to hand a blocking step to a person.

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

## HTTP transport and protocol versions

The HTTP endpoint is `/mcp` and requires `Authorization: Bearer <token>` on every MCP request. Configure `OPENWEBHANDS_HTTP_TOKEN` for one tenant or `OPENWEBHANDS_TOKENS` for named tenants. Health and readiness probes are separate routes and intentionally unauthenticated.

The transport routes MCP `2026-07-28` requests to the SDK's stateless handler: each request carries its own protocol context, no persistent `Mcp-Session-Id` is issued, and the client should use the protocol's per-request discovery/call flow. Older supported MCP clients retain the stateful session path for compatibility. Both paths use the authenticated tenant workspace. With multiple replicas, route all requests for a tenant to the same replica because browser workspaces live in process memory. See the [deployment guide](DEPLOYMENT.md) for host protection, limits, and scaling.

For integrations, use an MCP SDK that supports the protocol version and transport mode you choose. Avoid hand-crafting discovery headers; the SDK supplies the protocol metadata correctly.

## Go interfaces and embedded use

The embeddable Go package lives under [`sdk/`](../sdk/). Shared interfaces and data types live under [`contracts/`](../contracts/), and plugin lifecycle/wiring lives under [`kernel/`](../kernel/). Go documentation is generated from those source packages; use their exported declarations as the signature reference.

The project is a multi-module Go workspace. From the repository root, build with:

```bash
go build all
go build -o openwebhands ./apps/cli
```

## Python client

[`sdk/python/`](../sdk/python/) is a dependency-free Python client for the local stdio server. It provides JSON-RPC/MCP plumbing and a generic `call_tool` method. The server's `tools/list` response is the current tool catalog. See its [README](../sdk/python/README.md) for installation and an example.

## CLI and configuration

Run `openwebhands --help` for the command list and `openwebhands <command> --help` for command-specific flags. Configuration defaults and environment variables are documented in [`config.yaml`](../config.yaml) and the [deployment guide](DEPLOYMENT.md). For build and test commands, see [Development](DEVELOPMENT.md).
