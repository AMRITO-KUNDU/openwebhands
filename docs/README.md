# openwebhands docs

Start where your problem is.

| If you want to… | Read |
|---|---|
| Get a browser in front of an agent | [Quickstart](quickstart.md) |
| Give an agent a browser it can drive itself | [MCP](mcp.md) |
| Publish the Go module | [Publishing](publishing.md) |

The one-paragraph version: openwebhands is a single Go binary that drives the
Chrome already on your machine. It holds no model and needs no API key — the
caller is the model. It speaks MCP over stdio, and nothing else.

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDO/openwebhands/main/install.sh | sh
claude mcp add openwebhands -- openwebhands mcp
```
