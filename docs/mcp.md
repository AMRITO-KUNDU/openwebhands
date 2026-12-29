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
| `snapshot` | a compact accessibility tree; IDs only on controls |
| `run` | navigate or act by ID, batch, sentence, or script |
| `screenshot` | what structure cannot carry: canvas, charts, maps, layout |

Three tools keep the agent surface small. Chrome calculates accessible names
and roles; the tree keeps meaningful context and state without printing a
bounding box on every control. Use a screenshot for visual evidence, not before
every success.

## The loop

```
run {"op":"goto","url":"https://example.com"}
snapshot                        → [1-42] button: Pay now
run {"op":"click","id":"1-42"}  → {"completed":1,"url":"..."}
snapshot                        → the page after the click
```

IDs are tied to a document and a Chrome backend node. A moved node keeps its
ID; a removed/replaced node or same-URL reload is refused. Never reuse IDs
across pages. The tree may omit passive text after a budget; request
`full:true` to see all passive text. An unavailable frame is marked rather
than silently guessed. This is not a visual layout or pixel-perfect visibility
guarantee; use screenshots when genuinely needed.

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
