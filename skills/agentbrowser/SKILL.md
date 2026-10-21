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

## The discipline — look, act, verify

**1. Look first.** One command shows you the page the way a person would see it:

```bash
agentbrowser look
```

It gives you the layout in reading order, what each element is, its state, and
what it will do — and it ends with the list of things you can act on:

```
Page: "Sign in" — http://localhost:8000/login.html
  heading "Sign in"
  form
    [4] textbox "Email" (required, empty)  -> type here
    [5] textbox "Password" (required, empty)  -> type here
    [3] button "Sign in"  -> click

Act on any of these by name — no ref needed:
  textbox "Email"
  textbox "Password"
  button "Sign in"
```

That is the whole page. You do not need `snapshot`, `map` and `read` separately,
and you do not need to remember a number between commands.

**2. Act by name.** Say what a person would say. The framework finds it:

```bash
agentbrowser fill --target "Email" --value "alice@example.com"
agentbrowser fill --target "Password" --value "hunter2"
agentbrowser click --target "Sign in"
```

**You never need a ref.** Refs exist for scripts, and they are stable within a
page — but nothing here requires one, so there is no number to lose when the page
re-renders.

**3. If a name is ambiguous, you will be told — nothing is clicked.** Two buttons
called "Submit" are a misclick waiting to happen, so the tool refuses and shows
you where each one lives:

```
error: "Submit" matches 2 elements, so I have not acted. Say which, by ref:
  [10] button "Submit" — in Newsletter
  [11] button "Submit" — in Feedback
```

Pick by context, then act. If you need to see where something sits, `look` shows
the structure. `find "<text>"` and `map` are still there when you want them.

**4. Read the delta, not the page.** Every action prints only **what changed**
(added / removed / changed elements, plus any URL change). You rarely need to
re-read the whole page — the framework already did.

**5. A click that produces a file.** Receipts, statements, exports and invoices do
not become a page — the click looks like it did nothing. Use `download` instead of
`click` for those, and you get the file:

```bash
agentbrowser download --target "Download receipt"
# downloaded receipt.txt (55 bytes) to /tmp/agentbrowser-downloads/receipt.txt
```

**6. A click that opens a new tab is followed for you.** Links with
`target="_blank"` — terms pages, external payments, a checkout that leaves the
site — used to strand you on the old page. The click now reports
`clicked — followed a new tab to <url>` and every later command acts on the new
page. Nothing to do; just carry on.

**7. Verify; do not assume.** An action returning "clicked" means the click was
delivered, not that it worked. Confirm the outcome:
```bash
agentbrowser assert "document.querySelector('#done') !== null"
```
It prints `PASS` or `FAIL`. If it fails, look again (`snapshot` / `map`) — do not
retry blindly.

**8. Wait; never sleep.** When a page is slow, do not guess a delay:
```bash
agentbrowser wait "document.querySelector('.results') !== null"
```
Pass a JS expression that becomes true when the page is ready. There is no reason
to sleep.

**9. Log in properly.** Sign in once, then persist it:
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

Seeing the page
```bash
agentbrowser look                  # the page as a person would describe it — start here
agentbrowser snapshot              # just the accessibility tree
agentbrowser map                   # just the interactive elements, with refs
agentbrowser read [--max-chars N] [--offset N] [--selector CSS]
agentbrowser find "<text>" [--by role|regex]
```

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

Acting — by name (preferred) or by ref
```bash
agentbrowser click --target "Sign in"
agentbrowser fill --target "Email" --value "you@example.com"
agentbrowser select --target "Country" --value "IN"
agentbrowser check --target "Remember me"
agentbrowser upload --target "Resume" --path ./cv.pdf
agentbrowser submit --target "Sign in"
agentbrowser download --target "Download receipt"   # a click that produces a file
agentbrowser click 3                       # by ref, if you already have one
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
