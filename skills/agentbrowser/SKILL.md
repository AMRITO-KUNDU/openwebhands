---
name: agentbrowser
description: Browse the live web from your agent — open pages, read them, fill forms, click through flows, log in, and check what a site shows. Use when a task needs real websites rather than static files or an API.
---

# agentbrowser — browse the web like a human

`agentbrowser` runs as a daemon that owns a real browser session. You drive it
with simple commands. You do **not** manage state, write selectors, or add
sleeps — the framework keeps the session alive, resolves elements by role and
accessible name, waits for the page, and re-resolves refs after re-renders.

## Start the daemon (once per session)

```bash
agentbrowser serve &
```

The browser connects lazily on the first command, so the daemon starts even
before a browser is reachable.

## Commands

```bash
agentbrowser open <url>                         # go to a URL
agentbrowser snapshot                           # what's on the page: roles + names
agentbrowser map                                # interactive elements, each with a ref
agentbrowser read [--max-chars N] [--offset N]  # page text, capped and pageable
agentbrowser click <ref>
agentbrowser fill <ref> <value>
agentbrowser select <ref> <value>               # dropdown
agentbrowser check <ref> [--uncheck]
agentbrowser upload <ref> <path>
agentbrowser submit <ref>                       # submit the enclosing form
agentbrowser wait "<js-condition>"              # e.g. wait "document.querySelector('#done')"
agentbrowser back | forward | reload | url
agentbrowser tabs [list|open|switch|close] [id]
agentbrowser session save <path> | session load <path>
```

## How to work

1. `agentbrowser open <url>`
2. `agentbrowser snapshot` (or `map`) to see the page. Interactive elements are
   listed as `[ref] role 'name'`.
3. Act with `click`, `fill`, `select`, `check`, `submit` using those refs.
4. Each action prints **only what changed** (added/removed/changed elements and
   any URL change) — you rarely need to re-read the whole page.

Refs are **stable across commands**: `map` once, then click the same refs after
other commands. If an element is gone, `map` again.

## Logging in

Sessions persist. If you (or the user) sign in once, save it:

```bash
agentbrowser session save ~/.agentbrowser/session.json
# later, in a new daemon:
agentbrowser session load ~/.agentbrowser/session.json
agentbrowser open https://app.example.com/dashboard   # already signed in
```

## Notes

- Prefer `snapshot` to understand a page; prefer `map` when you intend to click.
- Use `wait` instead of guessing when a page is slow: pass a JS expression that
  becomes truthy when it is ready.
- Run `agentbrowser help` for the full list.
