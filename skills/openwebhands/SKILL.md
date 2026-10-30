---
name: openwebhands
description: Browse the live web from your agent — open pages, read them, fill forms, click through flows, log in, and verify what a site shows. Use when a task needs real websites rather than static files or an API.
---

# openwebhands — browse the web the way a person does

`openwebhands` runs as a daemon that owns a real browser session. You drive it
with simple commands. **You do not manage state, write selectors, or add sleeps.**
The framework keeps the session alive, resolves elements by role and accessible
name, waits for the page to be ready, re-resolves refs after a re-render, and
retries when an element is not yet actionable.

Read this before acting. It is short, and it will save you from the most common
mistake: guessing.

## Start the daemon (once per session)

```bash
openwebhands serve &
```

The browser connects lazily on the first command, so the daemon starts even
before a browser is reachable. For a shared daemon many agents can use, serve MCP
over HTTP instead: `openwebhands mcp-http --addr :8080`.

## The discipline — look, act, verify

**1. Look first.** One command shows you the page the way a person would see it:

```bash
openwebhands look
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

That is the whole page. You do not need several commands,
and you do not need to remember a number between commands.

**2. Act by name.** Say what a person would say. The framework finds it:

```bash
openwebhands fill --target "Email" --value "alice@example.com"
openwebhands fill --target "Password" --value "hunter2"
openwebhands click --target "Sign in"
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
openwebhands download --target "Download receipt"
# downloaded receipt.txt (55 bytes) to /tmp/openwebhands-downloads/receipt.txt
```

**6. A click that opens a new tab is followed for you.** Links with
`target="_blank"` — terms pages, external payments, a checkout that leaves the
site — used to strand you on the old page. The click now reports
`clicked — followed a new tab to <url>` and every later command acts on the new
page. Nothing to do; just carry on.

**7. Verify; do not assume.** An action returning "clicked" means the click was
delivered, not that it worked. Confirm the outcome:
```bash
openwebhands assert "document.querySelector('#done') !== null"
```
It prints `PASS` or `FAIL`. If it fails, look again — do not
retry blindly.

**8. Wait; never sleep.** When a page is slow, do not guess a delay:
```bash
openwebhands wait "document.querySelector('.results') !== null"
```
Pass a JS expression that becomes true when the page is ready. There is no reason
to sleep.

**9. Log in properly.** Sign in once, then persist it:
```bash
openwebhands session save ~/.openwebhands/session.json
# later, in a new daemon:
openwebhands session load ~/.openwebhands/session.json
openwebhands open https://app.example.com/dashboard   # already signed in
```
For a 2FA code, `openwebhands totp <base32-secret>` generates it. When only a
person can help — a CAPTCHA, a push approval — hand off:
```bash
openwebhands ask "Approve the login on your phone, then press Enter"
```

## Commands

Seeing the page
```bash
openwebhands look                  # the page as a person would describe it — start here
openwebhands look --mode compact   # only the things you can act on, cheapest — no structure
openwebhands snapshot              # full accessibility outline
openwebhands map                   # interactive elements with stable refs
openwebhands read [--max-chars N] [--offset N] [--selector CSS]
openwebhands find "<text>" [--by role|regex]
```

Navigation
```bash
openwebhands open <url>            # alias: navigate
openwebhands back | forward | reload | url
openwebhands tabs [list|open|switch|close] [id]
```

Reading the page
```bash
openwebhands read [--max-chars N] [--offset N] [--selector CSS]
openwebhands find "<text>" [--by role|regex]
```

Acting — by name (preferred) or by ref
```bash
openwebhands click --target "Sign in"
openwebhands fill --target "Email" --value "you@example.com"
openwebhands drag --target "Volume" --dx -40 --dy 0    # sliders, handles, drag-and-drop
openwebhands hover --target "Products"                  # menus and hover-only submenus
openwebhands keys "Enter"                               # keyboard: Enter, Escape, Tab, Control+A
openwebhands scroll 800                                 # reach what is below the fold
openwebhands webmcp                                     # the tools this page offers agents
openwebhands record start /tmp/run1                     # record the session to a file
openwebhands ask                                        # a page waiting on a person
openwebhands ask "482913"                               # give it the answer
openwebhands look --query "pay submit"                  # ask a smaller question
openwebhands select --target "Country" --value "IN"
openwebhands check --target "Remember me"
openwebhands upload --target "Resume" --path ./cv.pdf
openwebhands submit --target "Sign in"
openwebhands download --target "Download receipt"   # a click that produces a file
openwebhands click 3                       # by ref, if you already have one
```

Waiting and verifying
```bash
openwebhands wait "<js-condition>" [--timeout-ms N]
openwebhands assert "<js-condition>"      # PASS or FAIL
openwebhands eval "<js>"                  # run JS, print its value
openwebhands extract '<json>'             # named fields by CSS selector -> JSON
```

Sessions and auth
```bash
openwebhands session save <path> | session load <path>
openwebhands totp <base32-secret>
openwebhands ask "<question>"             # hand control to a person
openwebhands captcha               # detect, and with a solver key, answer a challenge
```

Media, observation and control
```bash
openwebhands screenshot [--full-page] [--out file.png]
openwebhands pdf [--landscape] [--background] [--out file.pdf]
openwebhands console | network | dialogs  # what the page did (the framework recorded it)
openwebhands emulate [--width N --height N --mobile --timezone X --offline]
openwebhands block "*.png,*/ads/*"        # drop requests, for deterministic runs
```

Other
```bash
openwebhands run <recipe.json>     # replay a recorded workflow, PASS/FAIL
openwebhands bench [dir]           # score every recipe in a directory
openwebhands ping                  # is the daemon up?
openwebhands version               # which build this is
openwebhands help                  # the full list
```

## Human checks and challenges

The browser is stealthy by default, so the ordinary tells that mark a headless
browser do not block you. If a page still puts a human-verification challenge in
front of you:

```bash
openwebhands captcha               # detects the challenge; answers it if the operator
                                   #   set OPENWEBHANDS_CAPTCHA_KEY, else says so
openwebhands ask "clear the check" # hand it to a person through the live view
```

`captcha` never pretends to be a person to a site that asked for one: it uses the
operator's own solver account, or it asks a human. A Cloudflare interstitial is
handed to a person either way — it has no token to solve.

## Pause for a human on authenticated HTTP

When connected over authenticated HTTP, the MCP tools `browser_pause` and
`browser_resume` pause new agent calls and release that pause. After pausing, open
the tenant-authenticated `/takeover` page to view and operate the same workspace.
The panel supports explicit actions on accessible named controls; it does not
provide arbitrary pixel control for canvas-only or unnamed targets. A pause expires
after 15 minutes, and the tenant must stay on the same replica. These controls are
not available to stdio-only MCP or CLI sessions.

With `OPENWEBHANDS_TOOLS=all`, `browser_run_record` runs only the steps and check
you supplied, then returns an inline before/action/after diff and PASS/FAIL record.
It does not persist the record, and it omits submitted values, scripts, assertion
source, and URL query/fragment data. Visible page labels and target names still
appear, so treat the record as page-derived information.

## Refs are stable

Refs persist across commands: `map` once, then click the same refs after other
commands. Refs are scoped to a page — after navigating to a different page, map
again. If an element is gone, `map` or `find` again; the framework re-resolves on
re-render, but it cannot invent an element that no longer exists.

## The one rule

If you are unsure what is on the page, **look** or **find**.
Guessing a selector, assuming a ref, or sleeping instead of waiting are the three
mistakes this tool exists to remove.
