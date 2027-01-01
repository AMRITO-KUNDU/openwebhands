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

## Agent-first mode

Start `openwebhands agent` instead of `openwebhands mcp` to enable a hydrated tree or structural diff after each action by default. This is still the exact same three-tool interface. Existing MCP configurations continue to work; use `observe: false` on operations where no fresh tree is useful.

```
run {"op":"goto","url":"https://example.com"}
run {"op":"click","id":"1-42","expect":{"text":"Saved"}}
run {"op":"verify","expect":{"url_contains":"/settings"}}
```

The optional expectation performs a bounded, read-only condition check; it is not a claim that the previous input caused the state. A missing condition is explicitly reported as unverified and never triggers replay.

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

For fewer calls, ask `run` to return the action receipt and a freshly hydrated observation:

```
run {"op":"goto","url":"https://example.com","observe":true}
run {"op":"click","id":"1-42","observe":true}
```

The first includes the initial tree; subsequent observations return readable structural differences or the full tree when navigation or a large change invalidates the baseline. Refs stay bound to the live document. An action remains unverified until the resulting state shows the intended outcome. If the observation fails, the action is not replayed. The existing four-step loop still works:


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

### Navigation and action outcomes

The existing `run` tool also offers code-free navigation recovery:

- `{"op":"tabs"}` lists logical browser tabs with stable IDs.
- `{"op":"tab-new","url":"https://example.com"}` creates a tab.
- `{"op":"tab-select","id":"tab-2"}` and `{"op":"tab-close","id":"tab-2"}` select or close it.
- `{"op":"get-href","id":"1-42"}` reads the href from the exact live snapshot reference (with its current page URL for resolving relative links).

Native activation follows a newly opened, matching-opener tab when Chromium exposes that target. The driver retains the originating page as the fallback if that popup closes; this is one logical agent tab, not a promise to import unrelated browser tabs. If the website does not create a correlated target, read the link and explicitly open it instead.

Actions report dispatch count and an additive `observation` (URL change, readiness, matching main-document HTTP status when known, and `outcome: "unverified"`). HTTP errors and pending page loads are explicit. A successful click or changed URL does not prove the agent's requested outcome, and no application-specific postcondition is invented. Take a new snapshot and confirm the desired state. An access challenge should be reported, not bypassed.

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
