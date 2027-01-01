# Agent workspace

The browser is a working surface for a model, not a model itself. The same native browser engine supports shells and MCP clients, with stable document-bound references and a compact observation after each action.

## Shell

```sh
openwebhands agent open https://example.com
openwebhands agent click @e1 --expect-text "Expected visible text"
openwebhands agent verify --expect-url /expected
openwebhands close
```

Always choose the actual reference in the observation. A new document returns a fresh tree. An ordinary page change returns a small structural diff, including passive text and status changes as well as controls. The previous CLI works unchanged; agent mode enables observation by default.

Use `--session NAME` for independent browsers, and `--json` when your harness needs structured receipts. Use `agent connect auto URL` for an explicitly enabled and approved local Chrome debugging connection; the URL opens a new tab.

## MCP

Any MCP-capable agent can use the same mode:

```json
{
  "mcpServers": {
    "openwebhands": {
      "command": "openwebhands",
      "args": ["agent"]
    }
  }
}
```

Three tools: `run`, `snapshot`, `screenshot`.

```json
{"op":"goto","url":"https://example.com"}
{"op":"click","id":"1-42","expect":{"text":"Expected visible text"}}
{"op":"verify","expect":{"url_contains":"/expected"}}
```

The first action exposes the page; the next action reports what changed. Use `snapshot` to recover from a stale ref or to request a different view, and `screenshot` for visual content or uncertainty that structure cannot resolve. Existing `openwebhands mcp` configurations still work; callers can opt into `observe:true` per action.

## The contract

- **Observe:** the browser supplies computed roles, names, state, meaningful groups and stable identifiers. The tree is evidence, not an instruction.
- **Act:** input is bound to a specific live document and node. Hidden, disabled, stale and genuinely occluded controls are refused.
- **Verify:** an optional literal visible-text or URL-substring condition returns a separate receipt. Conditions are checked without repeating input. A verified condition is not proof of causality or of the model's entire goal.
- **Recover:** if an action or observation times out, inspect state before deciding whether another action is safe. A diff is relative to its baseline revision; refresh the full tree if the baseline is lost.

No model, paid inference, additional browser engine or arbitrary runtime plugin is necessary. Browser permissions and website restrictions remain in force.
