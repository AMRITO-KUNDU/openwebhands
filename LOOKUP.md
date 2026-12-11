# What the agent sees before it clicks

Same page, same browser, same moment: the page is loaded and nothing has been
clicked yet. This is the text each library hands an agent that has to decide what
to do next.

Measured on `playwright@1.65.2` and openwebhands 0.42.0, Chrome headless, one run
each, `chars` are bytes of UTF-8.

## The page

An invoice page: a nav with five links, a table of three invoices, a form with two
fields, a checkbox, a select and two buttons, a footer. 16 interactive elements.

## What Playwright gives

**`page.locator('body').ariaSnapshot()`** — 1730 chars:

```
- banner:
  - navigation:
    - link "Home":
      - /url: /
    - link "Invoices":
      - /url: /invoices
    ...
- main:
  - heading "Invoices" [level=1]
  - paragraph:
    - text: Showing 3 of 3 invoices for
    - strong: Acme Corp
  - table "Recent invoices":
    - row "INV-002 1 Dec 2026 ₹8,500 Unpaid Pay now":
      - cell "INV-002"
      - cell "₹8,500"
      - cell "Unpaid"
      - cell "Pay now":
        - button "Pay now"
  - textbox "Billing email": billing@acme.test
  - checkbox "Save this card"
  - combobox:
    - option "Growth" [selected]
  - button "Save changes"
```

**`page.content()`** — 1442 chars of HTML. **`innerText()`** — 355 chars of prose
with no structure and nothing clickable named.

To act, the agent writes a selector from the role and name it just read:
`getByRole('button', { name: 'Pay now' })`.

## What openwebhands gives

**`Page.Snapshot`** — 972 chars, and it reads like the page: each row carries its
cells, and the control sits under the row it belongs to.

```
[0-8] main: Invoices
  [0-9] heading: Invoices
  [0-10] text: Showing 3 of 3 invoices for Acme Corp.
  [0-11] table: Recent invoices
    [0-12] row: Number · Date · Amount · Status
    [0-13] row: INV-001 · 1 Nov 2026 · ₹12,000 · Paid
      [0-14] button: View
    [0-15] row: INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid
      [0-16] button: Pay now
    [0-17] row: INV-003 · 8 Dec 2026 · ₹3,200 · Unpaid
      [0-18] button: Pay now
  [0-19] form
    [0-20] textbox: Billing email
```

Three identical "Pay now" buttons are now three distinguishable ones, and the
invoice amounts are in the tree — an agent does not need a screenshot to know which
row it is paying.

The agent then sends `{"op": "click", "id": "0-12"}` — one call, no selector.

**`Observe`** — 1810 chars, 16 actions, each with a description and an absolute
XPath:

```json
[{"description":"button \"Pay now\"","method":"click",
  "selector":"/html[1]/body[1]/main[1]/table[1]/tbody[1]/tr[2]/td[5]/button[1]"}]
```

## The sizes

| Representation | 16-element page | 100-row table | ≈ tokens (chars/4) | Carries page text? | Carries a stable handle? |
|---|---|---|---|---|---|
| Playwright `page.content()` | 1442 | 6781 | 361 / 1695 | yes, as markup | no |
| Playwright `ariaSnapshot()` | 1730 | **11426** | 433 / **2857** | **yes** | no — role + name |
| Playwright `innerText()` | 355 | 1586 | 89 / 397 | yes, no structure | no |
| **openwebhands `Snapshot`** | 972 | **5310** | 243 / 1328 | **yes** | **yes — `[0-3]` ids** |
| openwebhands `Observe` | 1810 | 12093 | 453 / 3023 | no | yes — absolute XPath |

## What this means in practice

- **Ours is the cheapest lookup that still carries the page's text**: 2.6× smaller
  than Playwright's aria snapshot on a small page, 2.9× smaller than playwright-mcp
  on a 100-row table — and the only one whose id is the handle you click.
- **Playwright's aria snapshot scales with the content**: 11,426 chars for 100 rows,
  because every cell of every row is described. Ours stays at 2,137 because it
  describes only what can be acted on — 100 buttons, one line each.
- **`Observe` is the expensive one**: absolute XPaths are verbose, and at 100 rows it
  costs more than the aria snapshot (12,093 vs 11,426). Use `Snapshot` to decide
  what to click; `Observe` when you need a description or a stable path.

## The gap, closed

An earlier version of this tree listed controls and no text: three identical
"Pay now" buttons, no amounts. Reading a page from it was impossible, and an agent
would screenshot to find out what it was looking at.

Rows now carry their cells, list items their text, and prose appears as `text:`
lines. The cost is +50% on a normal page and +2.5× on a 100-row table — and the
result is smaller than every rival that carries the same information.


## The same page as a document

`Page.Snapshot` prints an outline; `Markdown(tree)` prints the page. Same ids, so it
can be read *and* acted on — 552 chars against 905 for the tree:

```markdown
[Home](id:0-3) · [Invoices](id:0-4) · [Settings](id:0-5) · [Help](id:0-6) · [Sign out](id:0-7)

## Invoices

Showing 3 of 3 invoices for Acme Corp.

**Recent invoices**

- INV-001 · 1 Nov 2026 · ₹12,000 · Paid — [View](id:0-13)
- INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid — [Pay now](id:0-15)
- INV-003 · 8 Dec 2026 · ₹3,200 · Unpaid — [Pay now](id:0-17)

`textbox` Billing email
`textbox` 4242 4242 4242 4242
`checkbox` Save this card
`combobox` Starter Growth
[Save changes](id:0-25) [Cancel](id:0-26)
```

Ask for it with `snapshot {"format": "markdown"}`; the tree stays the default.

## Against Firecrawl

Firecrawl's `scrape` returns markdown too, and it is genuinely clean — but it is a
*reading* format. The same selenium form page, scraped:

```
# Web form

Text input
Password
Textarea
Disabled input
Readonly input

Dropdown (select)
Open this select menuOneTwoThreeDropdown (datalist)
File input

Checked checkbox
```

Every label is there and nothing can be clicked: no ids, no roles, and the select's
options are run together. Its `interact` path does act — but its lookup is a
Playwright ARIA snapshot with `[ref=e3]`, which is the same family as playwright-mcp,
not the same shape as its own markdown.

Ours keeps both halves in one output: the document reads like the page, and each
control carries `(id:0-15)` so the next call acts on it directly.


## Nothing cut

Every cap above exists to keep a page affordable, and each one is a thing an agent
cannot see. `snapshot {"full": true}` lifts all of them: no element cap, no tree
cap, no name sliced at 80 characters, no text cut at 4,000.

A 1,000-row table, measured:

| format | capped | full |
|---|---|---|
| tree | 600 lines · 16,112 chars | **2,002 lines · 55,670 chars** |
| cli | 600 lines · 18,809 chars | **2,002 lines · 64,676 chars** |
| markdown | 303 lines · 10,464 chars | **1,004 lines · 36,202 chars** |

The capped tree stops at the 600th node, which on that page is row 298 of 1,000.
That is the trade in one line: 16k characters of a page, or all of it.

## Three ways to print it

```
snapshot                          the indented tree, ids in brackets
snapshot {"format": "cli"}        the same, drawn like the tree command
snapshot {"format": "markdown"}   the page as a document
snapshot {"full": true}           any of the above, with nothing cut
```

The CLI form, which is the one that reads like a terminal:

```
├─ [0-1] heading: Orders
├─ [0-2] text: Three hundred rows.
└─ [0-3] table: Orders
   ├─ [0-4] row: Item 0 · 0
   │  └─ [0-5] button: Buy
   ├─ [0-6] row: Item 1 · 7
   │  └─ [0-7] button: Buy
```

Every id still acts. The drawing is not decoration — it is the same tree, so
`{"op":"click","id":"0-5"}` works on it exactly as before.
## Why a screenshot stops being necessary

A picture answers four questions an outline cannot: **where** is it, **how big**,
**what state**, and **what is on top of it**. Those are the four reasons an agent
takes a screenshot and then throws the tree away.

So every actionable line now carries them:

```
[0-4] link: Home · 40×19@0,0 · covered by div.banner
[0-13] button: Pay now · 67×21@187,255
[0-15] textbox: Billing email [required] = billing@acme.test · 177×21@101,280
[0-16] checkbox: Save this card [checked] · 13×13@285,282
[0-21] button: Cancel [disabled] · 58×21@568,280
```

Read that as a person would look at the page: the nav is **under a cookie banner**
and cannot be clicked until it is dismissed; *Cancel* is disabled; the email field
already holds `billing@acme.test` and is required; *Pay now* sits at y=255, below
*View* at y=230.

Every fact a screenshot would have given, in 871 characters, and each id still
clicks.

### What it costs

| | chars |
|---|---|
| the same page, tree without geometry | 905 |
| **with geometry, state, value and coverage** | **871** |

It is *smaller* than before: the flags were being printed twice, and a checkbox was
printing the meaningless value `on`. Fixing that paid for the new columns.

### What it still cannot say

- **What an image looks like.** `[0-7] img: Chart of revenue` is the alt text; the
  pixels are the pixels. A screenshot is still right for that, and for canvas.
- **Colour and typography.** "Red" as an error cue is not in the tree; `[invalid]`
  is.
- **Anything behind a scroll** beyond what the page has rendered — the tree says
  where a node is, not what a lazy list has not built yet.
