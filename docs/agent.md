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

On long search and shopping pages, narrow the tree without dropping the context next to the control:

```sh
openwebhands agent snapshot --filter "Archer T3U Plus" --context 6 --wait-ms 15000
```

The filter keeps matching lines, their ancestors, and the requested number of neighboring lines (up to 12), clipped to the nearest explicit article, list item or table row so adjacent product controls do not get mixed in. References remain bound to live nodes. It does not fetch or guess missing product details. In MCP, call `snapshot` with `{"filter":"Archer T3U Plus","context":6,"waitMs":15000}`. The wait is optional and bounded (up to 30 seconds); absence is an explicit not-found error, not an empty success. A browser navigation error stops the wait immediately. Each observation is read-only. No click, fill or navigation is replayed.

For a known next observation, combine it with an action:

```sh
openwebhands agent open https://www.amazon.in/ --observe-filter "Search Amazon.in"
openwebhands agent fill @e9 "best wifi dongle"
openwebhands agent press Enter --observe-filter "Archer T3U" --observe-context 6 --observe-wait-ms 20000
```

The reference above is illustrative: always use the live ref from the first result. The focused tree is a fresh snippet rather than a delta baseline. The optional wait only repeats observation; action success and observation failure are distinct, so the caller never needs to replay an input just because its observation timed out.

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

For the same focused action observation, pass `{"op":"goto","url":"https://example.com","observe_filter":"Search","observe_context":4,"observe_wait_ms":10000}`.

The first action exposes the page; the next action reports what changed. Use `snapshot` to recover from a stale ref or to request a different view, and `screenshot` for visual content or uncertainty that structure cannot resolve. Existing `openwebhands mcp` configurations still work; callers can opt into `observe:true` per action.

## The contract

- **Observe:** the browser supplies computed roles, names, state, meaningful groups and stable identifiers. The tree is evidence, not an instruction.
- **Act:** input is bound to a specific live document and node. Hidden, disabled, stale and genuinely occluded controls are refused.
- **Verify:** an optional literal visible-text or URL-substring condition returns a separate receipt. Conditions are checked without repeating input. A verified condition is not proof of causality or of the model's entire goal.
- **Recover:** if an action or observation times out, inspect state before deciding whether another action is safe. A diff is relative to its baseline revision; refresh the full tree if the baseline is lost.

No model, paid inference, additional browser engine or arbitrary runtime plugin is necessary. Browser permissions and website restrictions remain in force.


## Design references and launch checks

- [Playwright actionability](https://playwright.dev/docs/actionability): check the bound target's state and geometry before dispatching real input. The Chromium provider now scrolls and focuses through native CDP without waiting for a page animation frame; pointer actions still hit-test. Failed capture returns within a bounded budget.
- [Playwright MCP](https://github.com/microsoft/playwright-mcp): contextual snapshot filtering keeps relevant prices, ratings and other neighbors without requiring the entire page in the model context.
- [agent-browser](https://github.com/vercel-labs/agent-browser): short shell commands, stable references, persistent sessions and explicit state conditions instead of waiting for idle networking.
- [Stagehand observe](https://docs.stagehand.dev/v4/basics/observe): separate observation from action execution. The caller supplies decisions; the engine remains model-independent.
- Clean document reading stays in the independent Reader plugin, rather than replacing the actionable accessibility tree.

A real Windows Amazon India search exposed a regression that fixtures had missed. The original CLI filled intermittently and timed out clicking the selected item. A fresh-profile run of the native-scroll candidate completed the same search and selected the exact Archer T3U Plus product (ASIN B0859M539M): fill 0.183 s, click 2.077 s, screenshot 1.266 s, followed by a verified URL and visible product title. These are individual command measurements on different live page loads, not a controlled speed ranking. The fixture now also exercises fill, clear and selection with requestAnimationFrame unavailable. Treat access restrictions and missing content as separate outcomes; never work around them.

The condition-based observation was tested on a 120-product delayed-render fixture: one filtered wait returned 7 lines (215 bytes) instead of 486 lines (17,126 bytes), preserving its live product reference and price/rating text. Clicking that reference verified the intended item. A separate deliberately refused local connection returned a navigation-error result in 0.069 s instead of waiting 15 seconds. On a second live Amazon search, the Plus model was absent; the tool correctly returned no match, and filtering a different Archer T3U result retained price, ratings and a clickable link in 17 lines rather than 764. That run's subsequent product navigation reached Chrome's error document, so it was not a task completion. The grouped fixture addresses the adjacent-card context leakage observed there.

The focused post-action mode subsequently reduced the same controlled 120-product fixture to two commands: open with the desired observation filter (2.996 s), then click the returned reference with an explicit visible receipt condition and focused receipt observation (2.262 s). The condition matched. The 5.258 s total excludes session close and is a fixture measurement, not a live-site speed claim.
