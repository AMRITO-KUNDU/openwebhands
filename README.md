# openwebhands

A browser for agents: **Stagehand's surface, Stagehand's responses, in Go.**

The API is the one in [`browserbase/stagehand/packages/sdk-go`](https://github.com/browserbase/stagehand/blob/v4-go/packages/sdk-go/README.md):
`LaunchLocalBrowser`, `Create`, `Browser.Context().Pages()`, `Page.Goto`,
`Page.Locator`, `Act`, `Observe`, `Extract`, `Close`. The results are the same
structs with the same JSON — `{data, metadata}`, `action_description`,
`input_tokens`, `cache.status` and all.

One thing is not Stagehand's, and it is the reason this exists:

> **There is no model in this process.** Stagehand sends the page and the
> instruction to an LLM. Here the caller already is one — Claude Code, opencode,
> Cursor, a Go service with its own client — so `act` and `observe` match
> deterministically against the words the page itself uses, and `extract` fills
> what the page shows and omits the rest. `ModelConfig` is carried for
> compatibility and never read.

One static binary. No Node, no npm, no Python. Chrome or Chromium is the only
dependency.

## Same surface, same output

```go
browser, err := stagehand.LaunchLocalBrowser(ctx, &stagehand.LocalBrowserLaunchOptions{Headless: true})
client, err := stagehand.Create(ctx, stagehand.CreateOptions{Browser: browser})

bctx, _ := browser.Context()
pages, _ := bctx.Pages(ctx)
page := pages[0]

page.Goto(ctx, "https://example.com/login", nil)

// Observe reports what is actionable, with real selectors.
observed, _ := client.Observe(ctx, ptr("find the email input"), nil)
page.Locator(observed.Data[0].Selector).Fill(ctx, "hi@example.com", nil)

// Act takes an instruction, or an Action that Observe returned.
client.Act(ctx, stagehand.ActInstruction("click the sign in button"), nil)

// Extract returns schema-validated data, or the same data decoded into a type.
result, _ := stagehand.Extract[contact](ctx, client, "the account email", nil)
fmt.Println(result.Data.Email)
```

`Act` returns exactly this JSON:

```json
{
  "data": {
    "action_description": "Clicked button \"Sign in\"",
    "actions": [
      { "description": "button \"Sign in\"", "method": "click", "selector": "/html[1]/body[1]/button[1]" }
    ],
    "message": "Successfully clicked button \"Sign in\"",
    "success": true
  },
  "metadata": { "cache": { "status": "DISABLED" }, "usage": {} }
}
```

`metadata.usage` is `{}` and `cache.status` is `DISABLED` for the same reason in
both projects: no inference ran. `TestActResultMatchesStagehandShape` compares
those bytes against the expected string, so the shape cannot drift quietly.

## Use it from an agent (MCP)

```json
{
  "mcpServers": {
    "openwebhands": {
      "command": "openwebhands",
      "args": ["mcp"]
    }
  }
}
```

Nine tools. Two of them are Stagehand's own agent surface — `snapshot` and `run`
— and the rest are direct calls into the SDK:

| Tool | Calls | Returns |
|---|---|---|
| `snapshot` | `Page.SnapshotTree` | the page as text: `[0-3] button: Sign in` |
| `run` | `PageLocator.*` by snapshot id | `{completed, url}` |
| `act` | `Stagehand.Act` | `ActResult` |
| `observe` | `Stagehand.Observe` | `ObserveResult` |
| `extract` | `Stagehand.Extract` | `ExtractResult` |
| `goto` | `Page.Goto` | `{url, status, status_text}` |
| `locator` | `PageLocator.*` | `{ok, result}` |
| `screenshot` | `Page.Screenshot` | PNG |
| `page` | `BrowserContext` / `Page` | `{url, title, page_id}` |

Stagehand has no MCP server, so this adapter is ours — but it adds no vocabulary:
the result bodies are the SDK's structs marshalled as they are.

`snapshot` prints the tree in their format, and `run` acts on the ids it printed,
so an agent written against their facade reads and drives ours without a
translator:

```
[0-1] main: Checkout
  [0-2] region: Payment
    [0-3] textbox: Card number
    [0-4] button: Pay now
```

`run {"actions":[{"op":"fill","id":"0-3","value":"4242…"}]}` returns
`{"completed":1,"url":"…"}`. The recovery messages are theirs word for word —
`No hydrated snapshot exists for the active page; call snapshot first.`,
`The active page navigated after its snapshot; call snapshot again.`,
`Snapshot ID "0-9" is stale or not actionable; call snapshot again.` — because an
agent that learned to recover from one should not have to learn a second dialect.
Code mode is refused by name: this build has no JavaScript execution surface.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
openwebhands init      # writes config.yaml
openwebhands doctor    # launches the browser and drives a real page
```

## What is the same, and what is not

| | Stagehand (Go SDK) | openwebhands |
|---|---|---|
| `LaunchLocalBrowser` / `Create` / `Close` | ✓ | same names, same option structs |
| `Browser.Context().Pages()` | ✓ | same |
| `Page.Goto/Reload/GoBack/GoForward` | ✓ | same, `(*Response, error)` with real status, headers and body |
| `Page.Locator(sel)` | ✓ | same, CSS or absolute XPath |
| `page.pdf`, `set_viewport_size`, `add_init_script`, `set_extra_http_headers` | ✓ | same |
| `page.drag_and_drop`, `page.scroll`, `wait_for_function` | ✓ | same, with real mouse events for the drag |
| cookies (`context.cookies/add/clear`) | ✓ | same |
| locator `inner_html`, `text_content`, `is_checked`, `set_input_files`, `highlight`, `centroid`, `scroll_to` | ✓ | same |
| `getByRole`, `getByText` | ✓ | same names; role+name from the browser's accessibility tree, text from the smallest matching element |
| `getByRole` state filters (`checked`, `pressed`, `selected`, `expanded`, `disabled`, `level`) | ✓ | same, read from the accessibility tree |
| locator chaining, `first()`, `nth()`, `filter({hasText, hasNotText})` | ✓ | same; a filter belongs to the step it was set on |
| `sendClickEvent()` | ✓ | same: a DOM click with no pointer, for a control behind an overlay |
| `onConsole`, `onResponse`, `on("console")` | ✓ | same, with a subscription handle |
| `tools()`, `onToolsAdded`, `onToolsRemoved` | ✓ | same; the change events poll once a second, since this driver has no registration event |
| `experimentalBatch()` | 🟡 | the callback and its page exist; the worker hop it optimises does not, because there is none here |
| snapshot into iframes (cross-origin) and open shadow roots | ✓ | same, via the driver's deep scan |
| `Act` / `Observe` / `Extract` / `Extract[T]` | ✓ | same signatures, same results |
| `Action{selector, description, method, arguments}` | ✓ | same struct, same tags |
| `{data, metadata}` envelopes | ✓ | same, byte for byte |
| Model calls | inside the SDK | **none**; `ModelConfig` is inert |
| `BROWSERBASE` factories, batches, WebMCP, clipboard, extension transport | ✓ | not implemented — refused or absent |
| `LocalBrowserLaunchOptions` fields this build cannot honour | — | refused by name at launch |
| Response headers and bodies | ✓ | same, from the browser's own network layer |

Where a feature is missing it fails loudly: the cloud factories do not exist,
`Cache.Enabled` is refused at `Create`, and `Devtools`, `HasTouch`,
`DeviceScaleFactor`, `DownloadsPath`, `AcceptDownloads`, `IgnoreDefaultArgs` and
`PreserveUserDataDir` are refused at launch with their names in the message.

## See it run

```bash
go run ./apps/demo          # a real browser, a page it serves itself, every step printed
```

[PARITY.md](PARITY.md) is the measured diff against their Go SDK — 69 of 69 methods,
and an honest list of what is not a clone.

[DEMO.md](DEMO.md) has the two-minute version, the parity table and what to check
before presenting. `./openwebhands mcp -surface facade` presents exactly Stagehand's
three tools (`run`, `snapshot`, `screenshot`) if you want the facade and nothing
else.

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
plugins/protocol-mcp/ the seven tools, over stdio
sdk/                  the product: Stagehand's surface
apps/cli/             the binary: config, doctor, init, mcp
```

Adding a capability is adding a module behind a `contracts` interface and
registering it in `sdk/browser.go`; see `AGENTS.md`.

## Status

Verified against a real Chromium in CI and here: the snapshot finds controls and
their XPaths, a `Locator` clicks and fills and the change is visible in the page,
`select` works, `Observe` ranks by the page's own words, `Act` returns the exact
`ActResult` above, `Extract[T]` decodes into a Go type, `Goto` returns a real
status, pages open and close, and the MCP smoke test drives `fixtures/login.html`
end to end.

Known limits, stated rather than discovered later: no model, so an ambiguous
instruction ("the one on the right") fails with `ErrNoMatch` instead of guessing;
no cloud browser, clipboard, domain policy or extension transport. Locator
chaining stays inside one document — to act inside an iframe, use the `deep:`
selector that `observe` returns.

## Building

```bash
make check     # gofmt, vet, lint, tests — the gate CI runs
make test      # unit and browser tests, per module (browser tests skip without Chrome)
make smoke     # build, then drive fixtures/login.html over MCP
```

The workspace root is a `go.work` over eight modules, so `go build ./...` and
`go vet ./...` find nothing there; both are run per module.

## Licence and attribution

Apache-2.0 for this code (see `LICENSE`). The API and the response models mirror
[Stagehand](https://github.com/browserbase/stagehand), MIT, by Browserbase — the
`Action`, `ActResult`, `ObserveResult`, `ExtractResult`, `StagehandResultMetadata`
and `StagehandMetrics` shapes and their JSON field names come from their v4
protocol schema. No Stagehand source is vendored: this is an independent Go
implementation of a compatible surface, and the attribution stays.
