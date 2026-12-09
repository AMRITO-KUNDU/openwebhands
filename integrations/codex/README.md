# Codex CLI

Add the server to `~/.codex/config.toml`:

```toml
[mcp_servers.openwebhands]
command = "openwebhands"
args = ["mcp"]
```

Then `codex` sees the three tools in every session. The instructions arrive in the
MCP handshake; `openwebhands instructions` prints them if you want them in an
`AGENTS.md` instead.

Turn code mode off for a session with `OPENWEBHANDS_ALLOW_CODE=0` in the environment
Codex launches the server with.
