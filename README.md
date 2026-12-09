<div align="center">

# openwebhands

**A browser for agents. Stagehand's surface, in Go.**

One static binary. No model, no key, no Node, no extension.

</div>

---

## AI that uses the browser the way a person does


An agent should be able to open a page, read it, click what a person would click,
and come back with an answer — without you standing up a cloud browser, a queue, or
a model account for it.

openwebhands is that browser, with **Stagehand's API and Stagehand's responses**:

```go
browser, _ := stagehand.LaunchLocalBrowser(ctx, &stagehand.LocalBrowserLaunchOptions{Headless: true})
client, _ := stagehand.Create(ctx, stagehand.CreateOptions{Browser: browser})
pages, _ := browser.Context().Pages(ctx)      // note: Context() returns (ctx, error)
page := pages[0]

page.Goto(ctx, "https://example.com", nil)     // (*Response, error) — real status and headers

tree, _ := page.Snapshot(ctx, nil)             // their text format
// [0-1] heading: Your order
// [0-2] textbox: you@example.com
// [0-3] button: Add to cart

page.Locator(tree.XPathMap["0-3"]).Click(ctx, nil)

observed, _ := client.Observe(ctx, nil, nil)   // Action[] — what can be done here
result, _ := client.Act(ctx, stagehand.ActInstruction("fill the email with a@b.com"), nil)
```

Every result is `{data, metadata}`, field for field what their SDK returns. A caller
ported from Stagehand compiles and reads identical JSON.

## Install


```bash
git clone https://github.com/AMRITO-KUNDO/openwebhands.git
cd openwebhands
go build -o ~/bin/openwebhands ./apps/cli
openwebhands doctor          # names the browser it found, and drives one page
```

Requires Go 1.25 and Chrome or Chromium. Nothing else — no npm, no Python, no
browser download.

## Run it against an agent


```bash
openwebhands mcp             # MCP over stdio: run, snapshot, screenshot
```

Point Claude Code, Codex or Cursor at it; ready-made configs are in
[integrations/](integrations/). The instructions travel in the MCP handshake, so
there is no prompt to paste.

## Why this instead of Stagehand


**There is no model in the process.** Stagehand calls an LLM inside `act`,
`observe` and `extract`. Here the agent that is already talking to you is the model,
and every answer comes from the page:

- no API key, no per-action cost, no provider to be down;
- the same call gives the same answer twice, which is what makes a demo repeatable;
- an ambiguous instruction fails with `ErrNoMatch` and says what it could not find,
  instead of guessing and clicking something;
- selectors outlive the snapshot: an id resolves to an absolute XPath, so a workflow
  can be recorded once and replayed with no model in the loop.

What that costs is on the table in [PARITY.md](PARITY.md), next to what is identical.

## The three tools


| Tool | Does | Returns |
|---|---|---|
| `snapshot` | the page as a tree, one line per node | `[0-3] button: Sign in` |
| `run` | acts on those ids, or executes a Playwright-shaped script | `{completed, url}`, or the script's value |
| `screenshot` | the rendered page | a PNG |

`run` takes exactly one of `actions` or `code`. Actions are the default and cannot
do anything the page does not offer; code is the escape hatch for what a sequence of
clicks cannot express. Both are documented in [README](README.md#two-ways-to-act-the-small-one-by-default-a-script-when-the-job-needs-it).

## Two ways to act: the small one by default, a script when the job needs it


Clicking by id is the default because it is small, reviewable, and cannot do
anything the page does not offer. `run` accepts `actions` with snapshot ids —
`click`, `fill`, `type`, `select`, `press`, `hover`, `check`, `uncheck`,
`scroll_to` — and those are always allowed.

Some work is not that shape: total a column, page through results until a row
appears, read the JSON out of a script tag. For that, `run` also accepts `code`:

```json
{ "code": "const rows = await page.locator('tbody tr').count();
let total = 0;
for (let i = 0; i < rows; i++) total += Number(await page.locator('tbody tr').nth(i).locator('td').nth(1).textContent());
return { rows, total };" }
```

The script runs with a Playwright-shaped `page` in scope — `locator().click()`,
`.fill()`, `.textContent()`, `.count()`, `.nth()`, `.locator()` to go deeper,
`waitForSelector`, `waitForTimeout`, `evaluate` — and returns a JSON value.

What it is not: **Playwright**. It runs inside the page, so:

- its clicks are DOM events, not trusted input — a page that only listens for real
  pointer events needs the `locator` tool instead;
- it cannot navigate: `page.goto` refuses, because a navigation destroys the
  document the script is running in. Call the `goto` tool, then run again;
- a script that never returns keeps the page busy; the call times out and the tab
  may need a reload.

`allow_code` (or `OPENWEBHANDS_ALLOW_CODE=1`) turns it on and off. It is on in the
shipped config, because an agent that gives up on a page it could have handled is
worse than one that can write four lines of JavaScript. See
[SECURITY.md](SECURITY.md) before you point it at a browser you are signed into.

## Behaving like a person


An agent browsing the way a human does needs to scroll, look, navigate and click
— and to see into the places a page hides its controls.

```go
page.GetByText("Sign in", nil).Click(ctx, nil)             // by the words on it
page.GetByRole("button", &stagehand.GetByRoleOptions{Name: "Pay invoice"}).Click(ctx, nil)
page.GetByRole("checkbox", &stagehand.GetByRoleOptions{Name: "I agree", Checked: ptr(true)}).Click(ctx, nil)

// Narrow the way a person does: the button in the card that says Billing.
page.Locator(".card").Filter(&stagehand.LocatorFilterOptions{HasText: "Billing"}).
    Locator("button").First().Click(ctx, nil)

page.Scroll(ctx, 0, 600)                                   // read further down
page.SetViewportSize(ctx, stagehand.PageViewportSize{Width: 390, Height: 844}) // as a phone
page.WaitForFunction(ctx, "document.querySelector('#rows').children.length > 20", nil)

observed, _ := client.Observe(ctx, nil, nil)               // everything you can act on
page.Locator(observed.Data[0].Selector).Highlight(ctx)     // show a person what is next
page.Locator("#agree").ScrollTo(ctx, nil)
page.DragAndDrop(ctx, "#card-3", "#done")                  // press, move, release

pdf, _ := page.PDF(ctx, &stagehand.PagePDFOptions{Format: ptr("A4")})
```

A snapshot includes controls inside iframes — cross-origin ones included — and
open shadow roots, because that is where sign-in and payment forms live. Those
come back with a `deep:` selector that `Locator` resolves like any other.

## How it works



```
contracts/            Action, Snapshot, Snapshotter, Runner, Browser, Tab
kernel/               the plugin interface, the registry, the event bus
plugins/browser-cdp/  the Chrome driver: launch, tabs, input, frames
plugins/mapper-dom/   page → []Action in one script, absolute XPaths
plugins/actions/      one Action → done
plugins/protocol-mcp/ the three tools, and the instructions they ship with
sdk/                  the product: Stagehand's surface
apps/cli/             one binary: mcp, doctor, instructions, version
apps/demo/            go run ./apps/demo — the two-minute demo
integrations/         configs for Claude Code, Codex, Cursor
skills/browse/        a Claude skill: when to reach for the browser
apps/cli/             the binary: config, doctor, init, mcp
```

## Docs and resources


| | |
|---|---|
| [PARITY.md](PARITY.md) | the measured diff against their Go SDK: 69 of 69 methods, and what is not a clone |
| [DEMO.md](DEMO.md) | the two-minute demo and what to say |
| [AGENTS.md](AGENTS.md) | the rules for working on this repository |
| [NOTICE](NOTICE) | what was mirrored from Stagehand (MIT) and what was not |
| [CONTRIBUTING.md](CONTRIBUTING.md) | how to add a capability |
| [SECURITY.md](SECURITY.md) | the trust model, including what `allow_code` means |

## What is not here


Named so nobody finds it by surprise: no Browserbase, no extension transport, no
model provider, no worker batches, no TypeScript or Python SDK, no framework
integrations beyond the MCP configs above. Those are a platform; this is a browser.
[PARITY.md](PARITY.md) lists each with an estimate.

## Contributing


Issues and pull requests are welcome. Read [AGENTS.md](AGENTS.md) first — it is short,
and it explains why the surface is not ours to change.

## Acknowledgements


The API, the response shapes, the snapshot format and the three-tool surface come
from [Stagehand](https://github.com/browserbase/stagehand) by Browserbase, MIT
licensed. [NOTICE](NOTICE) says exactly what was mirrored. The engine — CDP driver,
mapper, action runner, code-mode shim — is written here and shares no code with it.

## License


Apache 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
