# openwebhands Python SDK

A dependency-free Python client for the `openwebhands` MCP server. It spawns the
`openwebhands` binary and speaks MCP JSON-RPC 2.0 over stdio.

## Install

```bash
pip install -e ./sdk/python
```

## Usage

```python
from openwebhands import BrowserClient

with BrowserClient("./openwebhands") as client:
    client.initialize()
    client.browser_navigate("https://example.com")
    print(client.browser_look())
    print(client.browser_click(target="More information"))
```

The client is also a context manager:

```python
with BrowserClient("./openwebhands") as client:
    client.initialize()
    print(client.browser_look())
```

## Notes

- Build the binary first: `go build -o openwebhands ./apps/cli`.
- The binary defaults to launch mode and starts its own browser; Chrome or Chromium must be installed and available locally. To reuse an existing browser/login, set `BROWSER_LAUNCH_MODE=attach` and `CDP_URL` before running the client, and start Chrome with `--remote-debugging-port`.
- Use visible names as they appear on the page, including non-English labels: `client.browser_click(target="次へ")`.
- `browser_map()` remains as a compatibility alias for `browser_look()`; use `browser_look()` in new code.
- This Python client connects over stdio, not Streamable HTTP.

## Any tool

The named helpers above are conveniences. `call_tool` reaches every tool the
server exposes; inspect the current schema with `list_tools()`:

```python
print(client.call_tool("browser_look"))
print(client.call_tool("browser_find", {"query": "Sign in"}))
print(client.call_tool("browser_assert", {"condition": "document.title.length > 0"}))
```

Run `client.list_tools()` for the full, current list — the server is the source
of truth, and this SDK is a thin client over it.
