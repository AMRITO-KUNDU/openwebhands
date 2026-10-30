# Integration architecture

> **Coming soon:** this is a design and status note for a private pre-release. It is not a client setup guide. No public release date has been announced.

## Keep the harness; connect the browser

OpenWebHands is being built as a browser I/O layer. An external harness supplies the model, policies, and decision loop. It asks OpenWebHands to observe or act in Chrome or Chromium; it decides what to do next.

The simplest reusable connection is a protocol boundary rather than a different browser implementation for every agent. The current source tree includes an MCP server, a CLI, a Go SDK, and a Python client. Their interfaces are pre-release and are not yet public compatibility promises.

## Target-client status

| Client or surface | Current status |
|---|---|
| MCP-capable harnesses | MCP stdio and authenticated HTTP paths exist in source. Public setup and version-tested examples are still being prepared. |
| OpenClaw | Planned target. Compatibility has not been verified or released. |
| Claude Code | Planned target. Compatibility has not been verified or released. |
| CLI, Go SDK, Python client | Present in the source tree; APIs and release packaging may change. |

Do not interpret a code sample, client name, or protocol label on the showcase page as proof of a supported release. Client-specific instructions will be published only after they have been tested with a named client version and transport.

## Intended contract

The harness should remain the authority for decisions. A released integration should provide:

- a discoverable set of available operations and input schemas;
- structured results and stable, documented error categories;
- clear transport and authentication behavior;
- bounded operations and explicit ownership of browser state;
- a harmless verification action that can be run against a local fixture.

MCP-capable clients should use the same browser-facing server contract rather than a client-specific fork. If a target cannot speak a supported interface, add a thin adapter only when a concrete use case justifies it; keep client-specific policy out of the browser core.

## How compatibility will be verified

Before marking a client as supported, record the exact client and version, selected transport, operating system, and required configuration. Run a clean local connection check, confirm that the client can discover the enabled tools, then run a harmless browser read against a project fixture and verify the returned structured result. Keep unstable live websites and credentialed services out of the default test path.

The local source checks are documented in [Development](DEVELOPMENT.md) and the current tool behavior in the [Harness guide](HARNESS.md). The extension model for internal Go modules is separate; see [Plugin boundaries](PLUGINS.md).
