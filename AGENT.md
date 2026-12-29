# Historical walkthrough (v0.42.0)

This is a recorded historical run, not the current CLI or snapshot format. For the current interface see [CLI](docs/cli.md) and [architecture](docs/architecture.md).

Every call below was made against a real Chrome, on the page in
`fixtures/agent-walkthrough.html`, and the outputs are copied from that run. If you
want to see it again: `python3 scripts/agent-walkthrough.py`.

The page is an invoice screen: a nav with three links, a two-row table with a
button per row, and a form with a text field, a select, a checkbox, two radios and
two buttons (one disabled).

## 1. Connecting

The agent sends `initialize` and gets back the server's name, version, and **1,561
characters of instructions** — so it knows the order to call the three tools in
without anyone pasting a prompt:

```
openwebhands 0.42.0

Browser tool surface: openwebhands — three tools over a local Chrome.

You control one persistent browser through exactly three tools:

- snapshot: print the active page as a tree, one line per node, each with a
  bracketed id ("[0-3] button: Sign in"). Call it after every navigation or page
  change, before acting.
- run: either act on those ids (actions: [{op, id, value}], ops click, fill, type,
  select, press, hover, check, uncheck, scroll_to) and get {completed, url}, or
  execute a JavaScript body with a Playwright-shaped page in scope…
```

Then `tools/list` — **three tools, 2,056 characters of schema in total**:

| tool | arguments |
|---|---|
| `run` | `instruction`, `actions`, `op`, `id`, `value`, `code` |
| `snapshot` | `format`, `full`, `filter`, `maxDepth`, `compact`, `includeIframes` |
| `screenshot` | `full_page` |

## 2. Opening a page

```json
run {"code": "await page.goto('http://…/page.html'); return await page.title();"}
→ "Acme Billing"
```

## 3. Looking: four ways to see the same page

**Default tree** — every node, and every actionable one carrying what a screenshot
would have shown:

```
[0-1] banner
  [0-2] navigation
    [0-3] link: Home · 39×17@8,8
    [0-4] link: Invoices · 54×17@51,8
    [0-5] link: Settings · 52×17@109,8
[0-6] main: Invoices
  [0-7] heading: Invoices
  [0-8] text: Showing 2 invoices for Acme Corp.
  [0-9] table: Recent invoices
    [0-10] row: INV-001 · 1 Nov 2026 · ₹12,000 · Paid
      [0-11] button: View · 45×21@259,161
    [0-12] row: INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid
      [0-13] button: Pay now · 67×21@259,187
  [0-14] form
    [0-15] textbox: Billing email = billing@acme.test · 177×21@92,213
    [0-16] combobox: Plan = Growth · 65×19@301,214
      [0-17] option: Starter
      [0-18] option: Growth [selected]
    [0-19] checkbox: Save this card · 13×13@374,215
    [0-20] radio: Basic · 13×13@493,215
    [0-21] radio: Pro · 13×13@558,215
    [0-22] button: Save changes · 100×21@604,213
    [0-23] button: Cancel [disabled] · 58×21@708,213
```

Read it as a person reads the page: *INV-002 is unpaid for ₹8,500 and `0-13` pays
it; the email field already holds a value; Cancel is disabled.*

**`{"format": "markdown"}`** — the page as a document, ids kept:

```markdown
[Home](id:0-3) · [Invoices](id:0-4) · [Settings](id:0-5)

## Invoices

Showing 2 invoices for Acme Corp.

**Recent invoices**

- INV-001 · 1 Nov 2026 · ₹12,000 · Paid — [View](id:0-11)
- INV-002 · 1 Dec 2026 · ₹8,500 · Unpaid — [Pay now](id:0-13)

`textbox` Billing email
`combobox` Plan
`checkbox` Save this card
`radio` Basic
`radio` Pro
[Save changes](id:0-22) [Cancel](id:0-23)
```

**`{"format": "cli"}`** — the same tree drawn like `tree`:

```
├─ [0-1] banner
│  └─ [0-2] navigation
│     ├─ [0-3] link: Home · 39×17@8,8
└─ [0-6] main: Invoices
   ├─ [0-9] table: Recent invoices
   │  ├─ [0-10] row: INV-001 · 1 Nov 2026 · ₹12,000 · Paid
   │  │  └─ [0-11] button: View · 45×21@259,161
```

**Narrowing it**, for a long page:

```json
{"filter": "Pay"}    → main, table, row INV-002, button Pay now (ancestors kept)
{"maxDepth": 0}      → [0-1] banner, [0-6] main: Invoices
{"compact": true}    → drops the lines nothing can be done with
{"full": true}       → no caps at all: no 400-element limit, no 600-node tree
                       limit, no name truncated, no text cut
```

## 4. Acting: four shapes, easiest first

**A sentence** — no snapshot, no id:

```json
run {"instruction": "click the pay now button"}
→ {
    "action_description": "Clicked button \"Pay now\"",
    "completed": 1,
    "message": "Successfully clicked button \"Pay now\"",
    "url": "http://…/page.html"
  }
```

**One action, flat:**

```json
run {"op": "check", "id": "0-19"}
→ {"completed": 1, "url": "http://…/page.html"}
```

**Several actions, in order:**

```json
run {"actions": [{"op": "fill", "id": "0-15", "value": "new@acme.test"},
                 {"op": "click", "id": "0-22"}]}
→ {"completed": 2, "url": "http://…/page.html"}
```

**A script**, for what a sequence of clicks cannot express:

```json
run {"code": "const rows = await page.locator('tbody tr').count(); return {rows};"}
→ {"rows": 2}
```

Every op, as run in the walkthrough:

| op | input | result |
|---|---|---|
| `click` | `{"op":"click","id":"0-13"}` | `{"completed":1,"url":…}` |
| `fill` | `{"op":"fill","id":"0-15","value":"new@acme.test"}` | `{"completed":1,…}` |
| `type` | same as fill, key by key | `{"completed":1,…}` |
| `select` | `{"op":"select","id":"0-16","value":"Starter"}` | `{"completed":1,…}` |
| `press` | `{"op":"press","id":"0-15","value":"Tab"}` | `{"completed":1,…}` |
| `hover` | `{"op":"hover","id":"0-11"}` | `{"completed":1,…}` |
| `check` | `{"op":"check","id":"0-19"}` | `{"completed":1,…}` |
| `uncheck` | `{"op":"uncheck","id":"0-19"}` | `{"completed":1,…}` |
| `scroll_to` | `{"op":"scroll_to","id":"0-23"}` | `{"completed":1,…}` |

## 5. When it goes wrong

The four errors an agent will actually hit, verbatim:

```
stale id          → Snapshot ID "0-999" is stale or not actionable; call snapshot again.
nothing passed    → run: pass exactly one of code or actions
no match          → no matching element: nothing on the page matches "click the purple
                    elephant" — call Observe to see what is available
script threw      → run code: boom
```

Each says what to do next. That is the difference between a tool an agent can
recover from and one it retries blindly.

## 6. Seeing pixels, when pixels are the answer

```json
screenshot {"fullPage": false}
→ "screenshot of http://…/page.html" [+ image/png]
```

Needed for a chart, a canvas, or a colour cue. Not needed to know what is on the
page — that is what the tree is for.
