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

**`Page.Snapshot`** — 654 chars, every node carries the id the agent clicks:

```
[0-1] banner
  [0-2] navigation
    [0-3] link: Home
    [0-4] link: Invoices
[0-8] main: Invoices
  [0-9] heading: Invoices
  [0-10] table: Recent invoices
    [0-11] button: View
    [0-12] button: Pay now
  [0-14] form
    [0-15] textbox: Billing email
    [0-16] textbox: 4242 4242 4242 4242
    [0-17] checkbox: Save this card
    [0-18] combobox: Starter Growth
    [0-21] button: Save changes
    [0-22] button: Cancel
```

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
| **openwebhands `Snapshot`** | **654** | **2137** | **164 / 534** | **no** | **yes — `[0-3]` ids** |
| openwebhands `Observe` | 1810 | 12093 | 453 / 3023 | no | yes — absolute XPath |

## What this means in practice

- **Ours is the cheapest lookup by 2.6× on a small page and 5.3× on a 100-row
  table**, and it is the only one that hands back something directly actionable:
  the id in the line is the id you click.
- **Playwright's aria snapshot scales with the content**: 11,426 chars for 100 rows,
  because every cell of every row is described. Ours stays at 2,137 because it
  describes only what can be acted on — 100 buttons, one line each.
- **`Observe` is the expensive one**: absolute XPaths are verbose, and at 100 rows it
  costs more than the aria snapshot (12,093 vs 11,426). Use `Snapshot` to decide
  what to click; `Observe` when you need a description or a stable path.

## The gap, stated plainly

**Our snapshot does not include page text.** The invoice amounts (`₹8,500`,
`Unpaid`) are in Playwright's aria snapshot and are *not* in ours — the tree lists
the table and its buttons, not its rows. An agent asked "what is INV-002's amount?"
cannot answer from our snapshot alone; it has to call `Extract` or run code.

That is a real difference and it cuts both ways: it is why our tree is small, and it
is why our tree alone is not enough to read a page. The reference format prints
action nodes; text nodes are a decision this build has not made.

Fix, if you want it: emit `text` nodes for elements that have text and no interactive
role, capped per container. It is a change to the formatter and its tests, not to
the protocol.
