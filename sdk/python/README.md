# agentbrowser Python SDK

A dependency-free Python client for the `agentbrowser` MCP server. It spawns the
`agentbrowser` binary and speaks MCP JSON-RPC 2.0 over stdio.

## Install

```bash
pip install -e ./sdk/python
```

## Usage

```python
from agentbrowser import BrowserClient

client = BrowserClient("./agentbrowser")
try:
    client.initialize()
    client.browser_navigate("https://example.com")
    print(client.browser_map())
    client.browser_fill("1", "hello")
    client.browser_click("2")
finally:
    client.close()
```

The client is also a context manager:

```python
with BrowserClient("./agentbrowser") as client:
    client.initialize()
    print(client.browser_map())
```

## Notes

- Build the binary first: `go build -o agentbrowser ./apps/cli`.
- The binary needs a running CDP endpoint (see `scripts/setup-lightpanda.sh`).

## Any tool

The named helpers above are a convenience. `call_tool` reaches every tool the
server exposes, including the newer ones:

```python
print(client.call_tool("browser_snapshot"))
print(client.call_tool("browser_find", {"query": "Sign in"}))
print(client.call_tool("browser_assert", {"condition": "document.title.length > 0"}))
```

Run `client.list_tools()` for the full, current list — the server is the source
of truth, and this SDK is a thin client over it.
