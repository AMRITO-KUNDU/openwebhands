package mcp

// AgentInstructions is what a local agent is told when it connects.
//
// It goes out in the MCP handshake, so Claude Code, opencode, Cursor or anything
// else that speaks MCP receives it without the user pasting anything. The three
// tools are useless to a model that does not know the order to call them in, and
// the ordering is the whole of this text.
const AgentInstructions = `Browser tools: openwebhands, one persistent local Chrome.

1. Open a page: run {"op":"goto","url":"https://example.com"}.
2. Read: snapshot {} returns a compact accessibility tree. Bracketed IDs identify controls; nearby text and groups provide context.
3. Act: run {"op":"click","id":"1-42"} or {"op":"fill","id":"1-43","value":"hello"}.
4. Use observe:true to return the new tree or diff with an action; agent mode does this by default. Supply expect:{text:"expected visible text"} or expect:{url_contains:"/expected"} to check a specific condition. completed counts input dispatch, not task success; verification describes only the observed condition. Never replay an action just because a condition is unverified. Use run {"op":"tabs"}, {"op":"get-href","id":"1-42"}, {"op":"tab-new","url":"..."} for code-free navigation recovery.

Other ops: type, select, press, hover, check, uncheck, scroll_to. Batch with actions: [{op,id,value}].
Refs are bound to the actual document and node, not positions. Stale or unavailable refs fail; take another snapshot.
Use screenshot for charts, canvas, images, layout or when the tree cannot verify the result. Do not screenshot routinely.
Use full=true to include all passive text. An embedded frame may need a separate view.
Optional: run {"code":"..."} uses page scripts (when enabled); these clicks are DOM events, not trusted input.
No model or API key is needed.`

const ShortInstructions = `Open: run {op:"goto",url}. Read: snapshot. Act: run {op:"click",id} or {op:"fill",id,value}. Read again to verify. Stale refs fail; re-snapshot. Use screenshot only for visual content or when the tree is insufficient.`
