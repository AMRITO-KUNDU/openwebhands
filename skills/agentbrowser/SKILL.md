---
name: agentbrowser
description: Browse the live web from your agent — open pages, read them, fill forms, click through flows, log in, and verify what a site shows. Use when a task needs real websites rather than static files or an API.
---

# agentbrowser — browse the web the way a person does

`agentbrowser` runs as a daemon that owns a real browser session. You drive it
with simple commands. **You do not manage state, write selectors, or add sleeps.**
The framework keeps the session alive, resolves elements by role and accessible
name, waits for the page to be ready, re-resolves refs after a re-render, and
retries when an element is not yet actionable.

Read this before acting. It is short, and it will save you from the most common
mistake: guessing.

## Start the daemon (once per session)

```bash
agentbrowser serve &
```

The browser connects lazily on the first command, so the daemon starts even
before a browser is reachable. For a shared daemon many agents can use, serve MCP
over HTTP instead: `agentbrowser mcp-http --addr :8080`.

## The discipline — look, locate, act, verify

**1. Look before you act.** Never act on a page you have not read.
- `agentbrowser snapshot` — the accessibility tree (roles + names). This is how
  you understand a page. Start here.
- `agentbrowser map` — only the interactive elements, each with a `[ref]`. Use it
  when you intend to click or fill.
- `agentbrowser read` — the page's text, capped and pageable. Use it to read
  content, not to find controls.

**2. Locate; do not guess.** Never invent a selector or assume a ref.
- `agentbrowser find "<text>"` — locate elements by their visible text.
- `agentbrowser find "<pattern>" --by regex` — by pattern.
- `agentbrowser find "<role>" --by role` — by ARIA role (e.g. `button`).
It returns `[ref] role 'name'` lines. `find` reaches into iframes and shadow DOM,
so it sees controls that a plain page scan misses.

**3. Act by ref.** `click`, `fill`, `select`, `check`, `upload`, `submit` all take
the `[ref]` from `map` or `find`. Nothing else.

**4. Read the delta, not the page.** Every action prints only **what changed**
(added / removed / changed elements, plus any URL change). You rarely need to
re-read the whole page — the framework already did.

**5. Verify; do not assume.** An action returning "clicked" means the click was
delivered, not that it worked. Confirm the outcome:
```bash
agentbrowser assert "document.querySelector('#done') !== null"
```
It prints `PASS` or `FAIL`. If it fails, look again (`snapshot` / `map`) — do not
retry blindly.

**6. Wait; never sleep.** When a page is slow, do not guess a delay:
```bash
agentbrowser wait "document.querySelector('.results') !== null"
```
Pass a JS expression that becomes true when the page is ready. There is no reason
to sleep.

**7. Log in properly.** Sign in once, then persist it:
```bash
agentbrowser session save ~/.agentbrowser/session.json
# later, in a new daemon:
agentbrowser session load ~/.agentbrowser/session.json
agentbrowser open https://app.example.com/dashboard   # already signed in
```
For a 2FA code, `agentbrowser totp <base32-secret>` generates it. When only a
person can help — a CAPTCHA, a push approval — hand off:
```bash
agentbrowser ask "Approve the login on your phone, then press Enter"
```

## Commands

Navigation
```bash
agentbrowser open <url>            # alias: navigate
agentbrowser back | forward | reload | url
agentbrowser tabs [list|open|switch|close] [id]
```

Reading the page
```bash
agentbrowser snapshot [--max-chars N]
agentbrowser map
agentbrowser read [--max-chars N] [--offset N] [--selector CSS]
agentbrowser find "<text>" [--by role|regex]
```

Acting
```bash
agentbrowser click <ref>           agentbrowser fill <ref> <value>
agentbrowser select <ref> <value>  agentbrowser check <ref> [--uncheck]
agentbrowser upload <ref> <path>   agentbrowser submit <ref>
```

Waiting and verifying
```bash
agentbrowser wait "<js-condition>" [--timeout-ms N]
agentbrowser assert "<js-condition>"      # PASS or FAIL
agentbrowser eval "<js>"                  # run JS, print its value
agentbrowser extract '<json>'             # named fields by CSS selector -> JSON
```

Sessions and auth
```bash
agentbrowser session save <path> | session load <path>
agentbrowser totp <base32-secret>
agentbrowser ask "<question>"             # hand control to a person
```

Media, observation and control
```bash
agentbrowser screenshot [--full-page] [--out file.png]
agentbrowser pdf [--landscape] [--background] [--out file.pdf]
agentbrowser console | network | dialogs  # what the page did (the framework recorded it)
agentbrowser emulate [--width N --height N --mobile --timezone X --offline]
agentbrowser block "*.png,*/ads/*"        # drop requests, for deterministic runs
```

Other
```bash
agentbrowser run <recipe.json>     # replay a recorded workflow, PASS/FAIL
agentbrowser bench [dir]           # score every recipe in a directory
agentbrowser ping                  # is the daemon up?
agentbrowser version               # which build this is
agentbrowser help                  # the full list
```

## Refs are stable

Refs persist across commands: `map` once, then click the same refs after other
commands. Refs are scoped to a page — after navigating to a different page, map
again. If an element is gone, `map` or `find` again; the framework re-resolves on
re-render, but it cannot invent an element that no longer exists.

## The one rule

If you are unsure what is on the page, **look** — `snapshot`, `map` or `find`.
Guessing a selector, assuming a ref, or sleeping instead of waiting are the three
mistakes this tool exists to remove.
