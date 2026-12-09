<div align="center">

# openwebhands

**A browser for agents, in one Go binary.**

Open a page. Read it. Click what a person would click.

No model, no API key, no Node, no extension.

</div>

---

## What it is

An agent that can use a browser is a different kind of tool from one that can only
read text. It can check a price, fill a form, follow a login, and come back with
what the page actually said — which is usually the thing nobody put in an API.

openwebhands gives an agent that browser, on the machine it is already running on:

```go
browser, _ := stagehand.LaunchLocalBrowser(ctx, &stagehand.LocalBrowserLaunchOptions{Headless: true})
defer browser.Close(ctx)

client, _ := stagehand.Create(ctx, stagehand.CreateOptions{Browser: browser})
defer client.Close(ctx)

context, _ := browser.Context()
pages, _ := context.Pages(ctx)
page := pages[0]

response, _ := page.Goto(ctx, "https://example.com", nil)   // real status and headers
tree, _ := page.Snapshot(ctx, nil)
// [0-1] heading: Your order
// [0-2] textbox: you@example.com
// [0-3] button: Add to cart

page.Locator(tree.XPathMap["0-3"]).Click(ctx, nil)

observed, _ := client.Observe(ctx, nil, nil)               // what can be done here
result, _ := client.Act(ctx, stagehand.ActInstruction("fill the email with a@b.com"), nil)
```

Every result is `{data, metadata}`. The API follows the Stagehand SDK, so a caller
written against it compiles here unchanged and reads the same JSON — that is a
compatibility promise, and [NOTICE](NOTICE) says exactly how far it goes.

## The idea: the model stays with the agent

The agent calling us is already a model. Putting a second one inside the browser
buys nothing and costs a key, a bill, and a source of answers that cannot be
checked.

So there isn't one. Every answer comes from the page:

- **No key, no per-action cost, no provider to be down.** Nothing to provision.
- **The same call gives the same answer twice.** A demo you rehearse is the demo
  that runs.
- **An ambiguous instruction fails out loud.** `ErrNoMatch` names what it could not
  find instead of guessing and clicking something.
- **Selectors outlive the snapshot.** An id resolves to an absolute XPath, so a
  workflow can be recorded once and replayed with nothing in the loop.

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

## The three tools

| Tool | Does | Returns |
|---|---|---|
| `snapshot` | the page as a tree, one line per node | `[0-3] button: Sign in` |
| `run` | acts on those ids, or executes a Playwright-shaped script | `{completed, url}`, or the script's value |
| `screenshot` | the rendered page | a PNG |

`run` takes exactly one of `actions` or `code`. Actions are the default and cannot
do anything the page does not offer; code is the escape hatch for what a sequence
of clicks cannot express.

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

- its clicks are DOM events, not trusted input — a control that only listens for
  real pointer events wants an `actions` op instead, which goes through the
  browser's own input path;
- a navigation ends the script. `page.goto` works, but only as the first thing the
  script does: the driver navigates and re-runs it from the top, and a goto after
  any other action is refused rather than risking a double click;
- a script that never returns keeps the page busy; the call times out and the tab
  may need a reload.

`allow_code` (or `OPENWEBHANDS_ALLOW_CODE=1`) turns it on and off. It is on in the
shipped config, because an agent that gives up on a page it could have handled is
worse than one that can write four lines of JavaScript. See
[SECURITY.md](SECURITY.md) before you point it at a browser you are signed into.

## Behaving like a person

An agent browsing the way a human does needs to scroll, look, navigate and click —
and to see into the places a page hides its controls.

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
open shadow roots, because that is where sign-in and payment forms live. Frame
content is nested under its `iframe` line, and each control comes back with a
`deep:` selector that `Locator` resolves like any other.

## How it works

```
contracts/            Action, Snapshot, Snapshotter, Runner, Browser, Tab
kernel/               the plugin interface, the registry, the event bus
plugins/browser-cdp/  the Chrome driver: launch, tabs, input, frames
plugins/mapper-dom/   page → []Action in one script, absolute XPaths
plugins/actions/      one Action → done
plugins/protocol-mcp/ the three tools, and the instructions they ship with
sdk/                  the product: the API a caller uses
apps/cli/             one binary: mcp, doctor, instructions, version
apps/demo/            go run ./apps/demo — the two-minute demo
integrations/         configs for Claude Code, Codex, Cursor
skills/browse/        a Claude skill: when to reach for the browser
```

## Docs and resources

| | |
|---|---|
| [PARITY.md](PARITY.md) | the measured API diff, and what is deliberately out of scope |
| [DEMO.md](DEMO.md) | the two-minute demo and what to say |
| [AGENTS.md](AGENTS.md) | the rules for working on this repository |
| [NOTICE](NOTICE) | where the API comes from, and what was written here |
| [CONTRIBUTING.md](CONTRIBUTING.md) | how to add a capability |
| [SECURITY.md](SECURITY.md) | the trust model, including what `allow_code` means |

## What is not here

Named so nobody finds it by surprise: no cloud browser, no extension transport, no
model provider, no worker batches, no TypeScript or Python SDK, no framework
integrations beyond the MCP configs above. [PARITY.md](PARITY.md) lists each with
an estimate.

## Contributing

Issues and pull requests are welcome. Read [AGENTS.md](AGENTS.md) first — it is
short, and it explains why the surface is not ours to change.

## Acknowledgements

The API shape, the response fields, the snapshot format and the three-tool surface
follow [Stagehand](https://github.com/browserbase/stagehand) by Browserbase, MIT
licensed. [NOTICE](NOTICE) says exactly what was followed. The engine — the CDP
driver, the mapper, the action runner, the code-mode shim — is written here and
shares no code with it.

## License

Apache 2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
