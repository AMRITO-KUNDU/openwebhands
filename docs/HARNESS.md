# Build an AI harness on OpenWebHands

OpenWebHands is the browser-control layer; your harness supplies the model, goal and decisions. It connects over MCP (stdio or Streamable HTTP) to a real browser and exposes rendered page state, visible-name actions, waits and readback. It is not a scraper-only API and it does not contain a planner or autonomous task loop.

## The page’s language is the target language

Start with `browser_look` to see the current page’s interactive controls in reading order, including their browser-provided accessible names and state. `browser_read` returns readable page text; `browser_screenshot` can provide a visual view when the rendered labels do not explain an icon or layout.

Use a control name as it appears on the page. Names and values are carried as Unicode, so an external harness can observe and act on Japanese, Hindi, Arabic and other page text without transliterating it first. The mapper searches the page’s accessible names; it does **not** translate text, infer cross-language synonyms, or replace the harness’s language understanding. A name that is duplicated is refused rather than guessed.

```json
{"name":"browser_click","arguments":{"target":"次へ"}}
```

Single-action tools accept `target` (an accessible name from the page) or `handle` (a reference from `browser_look`). Prefer the name when it is clear and unique.

## Several caller-chosen actions in one MCP call

`browser_act` takes a structured array of action objects. Each `target` can be a page name in its original language or a handle. A name is resolved against the current page immediately before that step runs, so a later step can target a control exposed by an earlier click. Ambiguity or failure stops the batch; no later step runs.

```json
{
  "name": "browser_act",
  "arguments": {
    "steps": [
      {"action":"fill", "target":"お名前", "value":"山田花子"},
      {"action":"fill", "target":"住所", "value":"東京都渋谷区"},
      {"action":"click", "target":"次へ"},
      {"action":"click", "target":"注文を確定"}
    ]
  }
}
```

The MCP result includes `structuredContent` with:

- `status`: `completed` or `stopped`;
- `steps_total` and `steps_completed`;
- `failed_step` (one-based, only when stopped);
- `results`, in which `index` is zero-based and each successful action may include a structured `delta` with added, removed or changed page elements.

A batch executes only the steps the caller sent. It does not decide what to do next. Use the per-step deltas to track state, then call `browser_look`, `browser_read` or `browser_assert` to verify an important outcome before continuing. Older clients may continue sending `steps` as a JSON-encoded string; the server also accepts that form.

## A minimal control loop

1. Navigate with `browser_navigate`.
2. Observe with `browser_look` (and `browser_read` or `browser_screenshot` when useful).
3. Let your model choose an action or a fixed batch; call `browser_click`, `browser_fill`, or `browser_act`.
4. Inspect the returned delta and verify the outcome. If the page changed in an unexpected way, observe again rather than blindly retrying.
5. Have your harness decide the next step.

The default MCP profile provides 15 core browsing tools, including tenant-scoped `browser_pause` and `browser_resume`. These controls work only over authenticated HTTP; stdio-only clients cannot open the tenant-bound remote takeover panel. The expanded profile adds `browser_run_record`, which returns an inline redacted before/action/after diff and caller-supplied check without persisting it. Set `OPENWEBHANDS_TOOLS=all` to expose the complete tool surface; query `tools/list` for the exact schemas enabled by a server. See [API Reference](API.md) for the contracts and [Deployment Guide](DEPLOYMENT.md) for transports and authentication.

## Tested boundary

The repository’s browser-backed authored fixture suite exercises the MCP server against local Chromium, including Unicode target names/values, a multi-step page that reveals controls progressively, structured deltas and ambiguity refusal. This proves that interface path for those fixtures; it does not establish universal compatibility with every site, accessibility implementation, language, CAPTCHA or live web application.
