package mcp

// AgentInstructions is what a local agent is told when it connects.
//
// It goes out in the MCP handshake, so Claude Code, opencode, Cursor or anything
// else that speaks MCP receives it without the user pasting anything. The three
// tools are useless to a model that does not know the order to call them in, and
// the ordering is the whole of this text.
const AgentInstructions = `Browser tool surface: openwebhands, Stagehand's three tools over a local Chrome.

You control one persistent browser through exactly three tools:

- snapshot: print the active page as a tree, one line per node, each with a
  bracketed id ("[0-3] button: Sign in"). Call it after every navigation or page
  change, before acting.
- run: either act on those ids (actions: [{op, id, value}], ops click, fill, type,
  select, press, hover, check, uncheck, scroll_to) and get {completed, url}, or
  execute a JavaScript body with a Playwright-shaped page in scope and get its
  value back. Pass exactly one of code or actions.
- screenshot: look at the rendered page. Call it before declaring success, and
  whenever layout, images or canvas matter.

The usual first call is run with code: await page.goto(url) — a script may
navigate, but only as its first action, because the script is re-run after the
page loads. After that, snapshot and act by id.

Rules that cost a round trip when broken:
- Snapshot ids belong to the latest snapshot of that page. After navigating or
  changing the page, call snapshot again; a stale id is refused, not guessed.
- Code mode runs inside the page: its clicks are DOM events, not trusted input. A
  control that ignores them wants the locator-style op through run actions.
- There is no model here. Nothing is inferred: if a snapshot has no line for what
  you want, the page does not have it, and the honest next move is to look again
  rather than to retry the same call.
- One browser. Do not start another, and do not shell out to one.`

// ShortInstructions is the same guidance for a system prompt that has less room.
const ShortInstructions = `Browser tools: snapshot prints the page as a tree of "[id] role: name" lines; run acts on those ids (actions) or executes a Playwright-shaped script (code, one of the two); screenshot shows the rendered page. Snapshot after every navigation — ids expire. A script may call page.goto only as its first action. No model is involved: the page is the only source of truth.`
