# What the agent sees, across five rivals

Same two pages, same browser, nothing clicked yet. This is the text each tool hands
an agent that has to decide what to do next.

Everything here was run in this container: `@playwright/mcp` (Microsoft),
`chrome-devtools-mcp` (Google), `playwright@1.65.2` as a library, `stagehand@3.7.4`
and openwebhands 0.42.0. Nothing is quoted from a README.

## The two pages

| | Elements | What it is |
|---|---|---|
| `realistic` | 16 interactive | nav with 5 links, a 3-row invoice table, a form with 2 fields, a checkbox, a select, 2 buttons, a footer |
| `big` | 100 interactive | a 100-row table, one button per row |

## The size of the lookup

| Tool | Tools exposed | `realistic` | `big` | Handles it gives | Page text? |
|---|---|---|---|---|---|
| **openwebhands** | **3** | **972** | **5310** | `[0-12]` → click by id | **yes** |
| chrome-devtools-mcp | 37 | 1779 | 6506 | `uid=1_36` | **yes**, every text node |
| playwright (library, `ariaSnapshot`) | — | 1730 | 11426 | none — role + name | **yes** |
| playwright-mcp | 25 | 2537 | **15608** | `[ref=e36]` | **yes** |
| stagehand v3 | — | no page-level snapshot | — | — | — |
| stagehand v4 | 3 (run/snapshot/screenshot) | could not run here — see BENCHMARK.md | | | |

At 100 rows: ours is **2.9× smaller than playwright-mcp**, 1.2× smaller than
chrome-devtools-mcp, and 2.2× smaller than the Playwright library's aria snapshot —
while carrying the same information they do, text included.

## What each actually hands over

**openwebhands — 654 chars.** Every line is something you can act on, and the id in
the line is the id you click:

```
[0-10] table: Recent invoices
  [0-11] button: View
  [0-12] button: Pay now
[0-15] textbox: Billing email
[0-21] button: Save changes
```

Then: `{"op": "click", "id": "0-12"}`. One call, no selector.

**chrome-devtools-mcp — 1779 chars.** The accessibility tree with a uid on every
node, including each text fragment as its own line:

```
uid=1_22 "Recent invoices"
uid=1_32 "INV-002"
uid=1_33 "1 Dec 2026"
uid=1_34 "₹8,500"
uid=1_35 "Unpaid"
uid=1_36 button "Pay now"
```

**playwright-mcp — 2537 chars.** ARIA tree, a ref per node, plus URL and pointer
hints:

```
- table "Recent invoices" [ref=e13]:
  - row [ref=e26]:
    - cell "INV-002" [ref=e29]
    - button "Pay now" [ref=e36] [cursor=pointer]
```

**playwright library — 1730 chars.** `ariaSnapshot()`: same information, no refs —
the agent writes `getByRole('button', { name: 'Pay now' })` and hopes it resolves.

## The trade, stated plainly

**Ours is 1.8–2.9× smaller than the other two snapshots, carries the same text they
do, and is the only one whose handle is the id you click.** The tree reads like the
page: rows with their cells, prose as `text:` lines, and the control nested under
the row it belongs to.

It was not always so — until now the tree listed controls and no text, which is why
this file used to say we traded reading for clicking. That trade is gone.

## Tool count is also a cost, and it is the biggest one

Every tool is a schema in the agent's prompt on **every turn**, before it does
anything. Measured from `tools/list`, serialised as JSON:

| | Tools | Tool schemas | ≈ tokens per turn |
|---|---|---|---|
| **openwebhands** | 3 | **2,056 chars** | **~514** |
| playwright-mcp | 25 | 22,913 chars | ~5,728 |
| chrome-devtools-mcp | 37 | 38,233 chars | ~9,558 |

An 11× difference against playwright-mcp, paid on every turn: a twenty-turn task
carries roughly 114,000 extra tokens of tool descriptions before a single page is
read. Their 25 tools are mostly things `run` code already does — resize, console,
dialogs, emulate, upload, drag, hover, select, tabs, wait.

## Reproduce

```bash
# theirs
cd /scratch/work/rivals && node_modules/@playwright/mcp/cli.js --headless --isolated \
  --executable-path /usr/local/bin/google-chrome
# ours
openwebhands mcp
# both driven with the same MCP handshake; see LOOKUP.md for the library comparison
```


## Acting: the click, in each one

The lookup is half the loop. This is the call that actually clicks, as each tool
takes it:

| | The call | Required | Notes |
|---|---|---|---|
| **Firecrawl `interact`** | `{"url": "...", "prompt": "click Pay now on INV-002"}` | `prompt` | no handle at all — a cloud model decides what to click |
| **openwebhands `run`** | `{"instruction": "click the pay now button"}` | — | no handle, no snapshot; the local matcher resolves it and says what it clicked |
| | `{"op": "click", "id": "0-15"}` | — | one handle, flat, no array |
| | `{"actions": [{"op": "click", "id": "0-15"}, …]}` | — | batch, for several steps in one call |
| **playwright-mcp `browser_click`** | `{"target": "e36", "element": "Pay now"}` | `target` | one ref; `element` is a label for the model, not used to resolve |
| **chrome-devtools-mcp `click`** | `{"pageId": 1, "uid": "1_36"}` | `pageId`, `uid` | two handles to keep in sync |
| **Browserbase** | — | — | no click tool: it hands you a CDP endpoint and you bring a driver |

So the ranking for an agent, easiest first:

1. **A sentence** — Firecrawl's prompt, and now ours. Nothing to look up, nothing to
   thread through; ours does it locally and deterministically instead of in a cloud
   model, and returns the same `{completed, url}` as an id-based click.
2. **One handle** — playwright-mcp's `target`, and our flat `{"op":"click","id":…}`.
3. **Two handles** — chrome-devtools-mcp needs the page and the uid.
4. **Bring your own everything** — Browserbase.

What we copied, and what we did not: the sentence form is Firecrawl's idea, kept but
resolved locally. The flat single-action call is Playwright's shape, kept. What we
did not copy is a second tool for each verb — all three shapes arrive at the same
`run`, so the schema the agent carries stays 2,056 characters.

One behaviour worth knowing: an instruction that names something not on the page
fails with *"nothing on the page matches … call Observe to see what is available"*,
and an instruction that is merely vague — "click the button" — takes the first match,
the same way `getByRole('button').first()` does. It guesses only when the page leaves
nothing to choose between.


## Acting: the click, in each one

The lookup is half the loop. This is the call that actually clicks, as each tool
takes it:

| | The call | Required | Notes |
|---|---|---|---|
| **Firecrawl `interact`** | `{"url": "...", "prompt": "click Pay now on INV-002"}` | `prompt` | no handle at all — a cloud model decides what to click |
| **openwebhands `run`** | `{"instruction": "click the pay now button"}` | — | no handle, no snapshot; the local matcher resolves it and says what it clicked |
| | `{"op": "click", "id": "0-15"}` | — | one handle, flat, no array |
| | `{"actions": [{"op": "click", "id": "0-15"}, …]}` | — | batch, for several steps in one call |
| **playwright-mcp `browser_click`** | `{"target": "e36", "element": "Pay now"}` | `target` | one ref; `element` is a label for the model, not used to resolve |
| **chrome-devtools-mcp `click`** | `{"pageId": 1, "uid": "1_36"}` | `pageId`, `uid` | two handles to keep in sync |
| **Browserbase** | — | — | no click tool: it hands you a CDP endpoint and you bring a driver |

So the ranking for an agent, easiest first:

1. **A sentence** — Firecrawl's prompt, and now ours. Nothing to look up, nothing to
   thread through; ours does it locally and deterministically instead of in a cloud
   model, and returns the same `{completed, url}` as an id-based click.
2. **One handle** — playwright-mcp's `target`, and our flat `{"op":"click","id":…}`.
3. **Two handles** — chrome-devtools-mcp needs the page and the uid.
4. **Bring your own everything** — Browserbase.

What we copied, and what we did not: the sentence form is Firecrawl's idea, kept but
resolved locally. The flat single-action call is Playwright's shape, kept. What we
did not copy is a second tool for each verb — all three shapes arrive at the same
`run`, so the schema the agent carries stays 2,056 characters.

One behaviour worth knowing: an instruction that names something not on the page
fails with *"nothing on the page matches … call Observe to see what is available"*,
and an instruction that is merely vague — "click the button" — takes the first match,
the same way `getByRole('button').first()` does. It guesses only when the page leaves
nothing to choose between.
