# Claude Code

Copy [`.mcp.json`](.mcp.json) into the project you want the browser available in, or
register it once for every project:

```bash
claude mcp add openwebhands -- openwebhands mcp
```

Restart Claude Code and ask it to look at a page. On the first call it receives the
three tools and the instructions that say what order to use them in.

If you would rather put the guidance in `CLAUDE.md` than rely on the handshake:

```bash
openwebhands instructions >> CLAUDE.md
```

The [browse skill](../../skills/browse/SKILL.md) is the other half: a skill tells the
agent *when* to reach for the browser, which the tool list cannot.
