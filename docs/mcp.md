# MCP

```bash
openwebhands mcp                 # MCP over stdio, the transport an agent runs
```

Claude Code:

```bash
claude mcp add openwebhands -- openwebhands mcp
```

Cursor, Codex and anything else that reads a config:

```json
{
  "mcpServers": {
    "openwebhands": {
      "command": "openwebhands",
      "args": ["mcp"]
    }
  }
}
```

The server sends its instructions in the MCP handshake, so there is no prompt to
paste. `openwebhands instructions` prints the same text for a `CLAUDE.md`.

## Three tools

| Tool | What it is for |
|---|---|
| `snapshot` | the page as a tree, one line per node, each with an id |
| `run` | act — by sentence, by id, by list of ids, or by script |
| `screenshot` | what structure cannot carry: canvas, charts, maps, layout |

Three tools is a cost decision, not an aesthetic one: every tool is a schema in
the agent's prompt on **every turn**, before it does anything. These three
serialise to about 2,000 characters. The Playwright MCP server's 25 tools
serialise to about 23,000, and the Chrome DevTools one's 37 to about 38,000 —
roughly 11× more context spent on descriptions before a single page is read.

## The loop

```
snapshot                        → [0-12] button "Pay now"
run {"op":"click","id":"0-12"}  → {"completed":1,"url":"..."}
snapshot                        → the page after the click
```

Or without the snapshot, when the page is obvious:

```
run {"instruction":"click the pay now button"}
```

## Code mode

`run {"code": "..."}` executes a script with a Playwright-shaped `page`,
`context` and `browser` in scope, for work a sequence of clicks cannot express —
scraping a table, reading a computed style, looping over rows. It is the one
capability that can do more than the page offers, so it is the one with a switch:

```bash
OPENWEBHANDS_ALLOW_CODE=1 openwebhands mcp      # or allow_code: true in config.yaml
```

## Configuration

`openwebhands init` writes a `config.yaml`; every key in it is read.

```yaml
executable_path: ""     # Chrome or Chromium; empty finds one on PATH
headless: true
user_data_dir: ""       # a persistent profile keeps logins across restarts
args: []                # extra Chrome flags, e.g. ["no-sandbox"] in a container
proxy_server: ""
dom_settle_timeout_ms: 45000
allow_code: true
```

`openwebhands doctor` checks the browser and the tools on the machine before an
agent spends a turn discovering they are missing.
