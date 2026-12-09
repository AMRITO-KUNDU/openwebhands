# Connecting a local agent

openwebhands speaks MCP over stdin/stdout. Nothing listens on a port, there is no
account, and the only requirement is the binary on the same machine as the agent —
which is the point: it drives the Chrome that is already installed.

Build it once and keep it somewhere on your `PATH`:

```bash
go build -o ~/bin/openwebhands ./apps/cli
~/bin/openwebhands doctor        # names the browser it found, and drives one page
```

| Host | Where the config goes | File |
|---|---|---|
| Claude Code | project `.mcp.json`, or `claude mcp add` | [claude-code](claude-code/) |
| Codex CLI | `~/.codex/config.toml` | [codex](codex/) |
| Cursor | `.cursor/mcp.json` | [cursor](cursor/) |
| Anything else that speaks MCP | `command: openwebhands`, `args: ["mcp"]` | — |

Each host is told how to use the three tools automatically: the instructions travel
in the MCP handshake, so there is no prompt to paste. If a host ignores them, or you
want them in a `CLAUDE.md`, print them:

```bash
openwebhands instructions
```

## What the agent gets

- `snapshot` — the page as a tree of `[0-3] button: Sign in` lines.
- `run` — act on those ids, or execute a script with a Playwright-shaped `page`.
- `screenshot` — the rendered page.

Code mode is on by default. Turn it off with `OPENWEBHANDS_ALLOW_CODE=0` if the
browser holds credentials you would not hand to a script; the agent keeps the small
surface and says so when it needs the rest.
