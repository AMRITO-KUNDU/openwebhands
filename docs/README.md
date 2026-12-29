# openwebhands docs

Start where your problem is.

| If you want to… | Read |
|---|---|
| Use a browser from Python, JavaScript, Go, or curl | [Quickstart](quickstart.md) |
| Call the local daemon over HTTP | [HTTP API](http-api.md) |
| Give an agent a browser it can drive itself | [MCP](mcp.md) |
| Write a Python script | [Python SDK](sdk-python.md) |
| Write a JavaScript or TypeScript script | [JavaScript SDK](sdk-typescript.md) |
| Publish the Go modules, npm package or PyPI package | [Publishing](publishing.md) |

The one-paragraph version: openwebhands is a single Go binary that drives the
Chrome already on your machine. It holds no model and needs no API key — the
caller is the model. It speaks two protocols, HTTP and MCP, and ships a
dependency-free client for Python and JavaScript.

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDO/openwebhands/main/install.sh | sh
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"  # keep private
openwebhands serve &
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/goto -d '{"url":"https://example.com"}'
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/snapshot
```
