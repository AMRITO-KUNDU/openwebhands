---
name: browse
description: Drive a real browser when the answer is on a page that needs JavaScript, a login, or a click — not when it can be fetched. Use when a site returns an empty shell, when a value is behind a form, or when the user asks you to check something on a site as a person would.
---

# Browsing with openwebhands

You have three tools: `snapshot`, `run`, `screenshot`. One persistent browser, on
this machine, signed into whatever this machine is signed into.

## Shell workflow

When a shell is available, use the direct CLI on current main:

```sh
openwebhands open https://example.com
openwebhands snapshot -i
openwebhands click @e1-2  # copy the actual ref
openwebhands snapshot
```

Use `fill <ref> <text>`, `press <key>`, `get text`, `tab list`, and
`screenshot <path.png>` when needed. Keep the same named session for related
commands; `openwebhands close` ends it. Use a plain snapshot when context is
missing and re-snapshot after page changes.

## MCP loop

1. **Open.** `run {"op":"goto","url":"https://example.com"}`.
2. **Look.** `snapshot`. It prints the page as a tree, a compact accessibility tree:
   `[1-42] button: Sign in`. Read it like a page, not like HTML.
3. **Act.** `run` with `actions: [{"op":"click","id":"0-3"}]` for the obvious
   controls, or `code` when the work is a loop — totalling a column, paging until a
   row appears, pulling JSON out of a script tag.
4. **Verify.** `snapshot` again, or `screenshot` when layout is the evidence.
5. **Report what the page said**, not what you expected it to say.

## Rules that save a round trip

- Ids belong to the latest snapshot. After anything that changes the page, snapshot
  again; a stale id is refused rather than guessed at.
- Code-mode clicks are DOM events, not trusted input. If a control ignores them, use
  an `actions` op — those go through the browser's real input path.
- The tree can omit passive text or unavailable frame content. If a target does
  not appear, inspect again, try full=true, or use visual evidence when needed. Do not retry the same call hoping for a
  different answer.
- One browser. Do not start another process, and do not shell out to `curl` for a
  page you are already driving.
