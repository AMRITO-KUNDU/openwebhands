---
name: browse
description: Drive a real browser when the answer is on a page that needs JavaScript, a login, or a click — not when it can be fetched. Use when a site returns an empty shell, when a value is behind a form, or when the user asks you to check something on a site as a person would.
---

# Browsing with openwebhands

You have three tools: `snapshot`, `run`, `screenshot`. One persistent browser, on
this machine, signed into whatever this machine is signed into.

## The loop

1. **Open.** `run` with code: `await page.goto("https://…"); return await page.title();`
   A script may navigate, but only as its first action.
2. **Look.** `snapshot`. It prints the page as a tree, one line per node:
   `[0-3] button: Sign in`. Read it like a page, not like HTML.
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
- Nothing is inferred. If the snapshot has no line for what you want, the page does
  not have it; look again or say so. Do not retry the same call hoping for a
  different answer.
- One browser. Do not start another process, and do not shell out to `curl` for a
  page you are already driving.
