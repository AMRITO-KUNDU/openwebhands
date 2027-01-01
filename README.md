<div id="toc" align="center" style="margin-bottom: 0;">
  <h1>openwebhands</h1>
</div>

<p align="center">
  <strong>openwebhands is a browser for agents</strong><br>
  One Go binary. Local Chrome. No model, no key, no extension.
</p>

<p align="center">
  <a href="#install"><strong>Install</strong></a> ·
  <a href="#local-mcp-browser-tools-with-nothing-to-install"><strong>Quickstart</strong></a> ·
  <a href="https://github.com/AMRITO-KUNDU/openwebhands"><strong>⭐ Star this repo</strong></a>
</p>

<p align="center">
  <a href="LICENSE"><strong>Apache 2.0</strong></a> ·
  <a href="NOTICE"><strong>Notice</strong></a> ·
</p>

---

## Quick start: shell agents

```sh
openwebhands agent open https://example.com
openwebhands agent click @e1   # use the actual ref from the returned tree
openwebhands close
```

Open and observe in one command; click and observe the resulting change in one more. Add `--expect-text` or `--expect-url` to verify a specific condition without replaying the action. Start `openwebhands agent` as MCP for the same workflow in any MCP-capable agent. Legacy commands and `openwebhands mcp` still work.

To reuse your existing signed-in Chrome, enable Remote Debugging at `chrome://inspect/#remote-debugging` and approve Chrome's connection prompt:

```sh
openwebhands agent connect auto https://example.com
```

This opens a new tab in that browser without copying cookies. Close the agent session when finished; Chrome stays open.

[Universal agent setup and interaction contract →](docs/agent.md)

Read content as clean Markdown without changing the current tab:

```sh
openwebhands read https://example.com --markdown --main
```

The [reader plugin](docs/reuse.md) uses a mature native Go HTML-to-Markdown converter. Snapshots separately preserve live controls and stable refs.

One private browser session persists across commands. Read the compact native
accessibility tree, click by stable reference, and screenshot only when the task
needs visual evidence. Use `--session NAME` for independent browsers, `--json`
for machine-readable output, and `tab` to manage pages.

Agent mode requires v0.43.0 or newer. [Download the current release](https://github.com/AMRITO-KUNDU/openwebhands/releases/latest), or build from main if no matching asset is available:
```sh
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build -o openwebhands ./apps/cli
./openwebhands help
```

[Command reference →](docs/cli.md) · [MCP setup →](docs/mcp.md) · [Architecture →](docs/architecture.md)


## Give the agent only what it needs

On a dense page, an agent can request a focused observation with the nearby
price, rating and actionable reference. After clicking, it can verify the
expected change without repeating input.

```sh
openwebhands agent open https://www.amazon.in/ --observe-filter "Search Amazon.in"
openwebhands agent fill @e9 "best wifi dongle"   # use the live ref returned above
openwebhands agent press Enter --observe-filter "Archer T3U" --observe-context 6
# Use the product reference returned by that observation to click and verify.
```

### Reproducible comparison

A delayed-render fixture with 120 products, the same Chromium 159 browser, three fresh sessions per workflow in each of two hosted runs, and an independent exact-click audit. No model inference, accounts or screenshots. All 36 attempts passed.

| Workflow | Verified across both runs | Calls | Target response lines | Tag-run median time |
| --- | ---: | ---: | ---: | ---: |
| OpenWebHands focused | 6/6 | 2 | 7 | 2.756 s |
| Vercel agent-browser native batch | 6/6 | 2 | 729 | 1.980 s |
| Playwright MCP native find | 6/6 | 4 | 16 | 3.207 s |
| OpenWebHands full snapshot | 6/6 | 6 | 485 | 2.521 s |
| Vercel agent-browser full snapshot | 6/6 | 6 | 724 | 2.026 s |
| Playwright MCP full snapshot | 6/6 | 4 | 491 | 3.216 s |

Vercel batch was faster and tied OpenWebHands focused at two calls. OpenWebHands focused returned the smallest target observation (216 bytes, versus Vercel batch's 24,808 and Playwright find's 531). Both CLI engines also passed all 72 command checks in both hosted runs. Task times exclude MCP server setup, which is recorded separately. These are fixture measurements, not a claim of universal speed or accuracy.

[Hosted release benchmark (raw evidence)](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/53135566909) · [Independent main run](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/53135400014).

**[Run the benchmark yourself, see exact side-by-side output and limitations →](benchmarks/ab-runtime/FOCUSED.md)**

## One engine, replaceable plugins

Browser, perception, actions, visual capture and command capability providers
are composed through typed Go interfaces. The same engine serves CLI, HTTP,
MCP and SDK; strict actions are implemented once. No plugin runtime, AI model,
or language-specific driver is needed for the standard binary.

```sh
openwebhands plugin list
```

See [the plugin architecture](docs/architecture.md) for how to replace a provider
in a custom build. See [the command benchmark](benchmarks/ab-runtime/README.md)
for pinned, reproducible comparisons and measured limitations.

## AI that uses the browser like humans.

Sign in once, keep the session, and pull structured data out the other side.

```go
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/AMRITO-KUNDU/openwebhands/sdk"
)

type Invoice struct {
	Number string  `json:"number"`
	Amount float64 `json:"amount"`
	Paid   bool    `json:"paid"`
}

type Invoices struct {
	Invoices []Invoice `json:"invoices"`
}

func main() {
	ctx := context.Background()

	// Cookies persist in ./browser-data, so the next run starts already signed in
	browser, _ := openwebhands.LaunchLocalBrowser(ctx, &openwebhands.LocalBrowserLaunchOptions{
		Headless:    true,
		UserDataDir: "./browser-data",
	})
	defer browser.Close(ctx)

	client, _ := openwebhands.Create(ctx, openwebhands.CreateOptions{Browser: browser})
	defer client.Close(ctx)

	context, _ := browser.Context()
	pages, _ := context.Pages(ctx)
	page := pages[0]
	page.Goto(ctx, "https://app.example.com/login", nil)

	// observe returns real selectors, so credentials never reach a model
	findEmail := "find the email input"
	findPassword := "find the password input"
	email, _ := client.Observe(ctx, &findEmail, nil)
	password, _ := client.Observe(ctx, &findPassword, nil)
	page.Locator(email.Data[0].Selector).Fill(ctx, os.Getenv("APP_EMAIL"), nil)
	page.Locator(password.Data[0].Selector).Fill(ctx, os.Getenv("APP_PASSWORD"), nil)

	// act takes a sentence and answers from the page
	client.Act(ctx, openwebhands.ActInstruction("click the sign in button"), nil)
	client.Act(ctx, openwebhands.ActInstruction("open the billing page"), nil)

	// extract fills a schema from what the page says
	extracted, _ := openwebhands.Extract[Invoices](ctx, client, "extract every invoice in the table", nil)
	fmt.Println(extracted.Data.Invoices)
}
```

<details>
<summary><b>From an agent (MCP)</b></summary>

Three tools, over stdio. The instructions arrive in the handshake.

```bash
openwebhands mcp
```

```json
{"op":"goto","url":"https://app.example.com/login"}
```

</details>

<details>
<summary><b>Two ways to act: the small one by default, a script when the job needs it</b></summary>

Clicking by id is the default because it is small, reviewable, and cannot do
anything the page does not offer. `run` accepts `actions` with snapshot ids —
`click`, `fill`, `type`, `select`, `press`, `hover`, `check`, `uncheck`,
`scroll_to` — and those are always allowed.

Some work is not that shape: total a column, page through results until a row
appears, read the JSON out of a script tag. For that, `run` also accepts `code`:

```json
{ "code": "const rows = await page.locator('tbody tr').count();\nlet total = 0;\nfor (let i = 0; i < rows; i++) total += Number(await page.locator('tbody tr').nth(i).locator('td').nth(1).textContent());\nreturn { rows, total };" }
```

The script runs with a Playwright-shaped `page` in scope and returns a JSON value.
It runs inside the page, so its clicks are DOM events rather than trusted input,
and a navigation ends it: `page.goto` works only as the script's first action.

`allow_code` (or `OPENWEBHANDS_ALLOW_CODE=1`) turns it on and off.

</details>

## Four ways in

The same browser, reached four ways. Pick the interface your code already speaks.

**CLI, from an agent with a shell.** `openwebhands open <url>`, `snapshot -i`, `click <ref>`. The CLI starts an authenticated private daemon automatically.

**HTTP, from any language.** One process, one warm browser, authenticated JSON in and out:

```bash
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"  # keep private
openwebhands serve &                                        # 127.0.0.1:7373
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/goto -d '{"url":"https://example.com"}'
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/snapshot
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run  -d '{"instruction":"click the more information link"}'
```

**An SDK, if you would rather not write curl.** Dependency-free clients that start
the daemon for you:

```bash
pip install openwebhands
npm install openwebhands
```

```python
import openwebhands
browser = openwebhands.Browser()
browser.goto("https://example.com")
print(browser.snapshot())
```

```javascript
import { Browser } from "openwebhands";
const browser = new Browser();
await browser.goto("https://example.com");
console.log(await browser.snapshot());
```

**MCP, if the caller is an agent:**

```bash
claude mcp add openwebhands -- openwebhands mcp
```

All four share the same browser engine. Full docs:
[CLI](docs/cli.md) · [quickstart](docs/quickstart.md) · [HTTP API](docs/http-api.md) ·
[MCP](docs/mcp.md) · [Python](docs/sdk-python.md) ·
[JavaScript](docs/sdk-typescript.md).

## Install

Agent mode, focused observations and verified action receipts require v0.43.0 or newer. The installer below downloads the latest published release. If a matching v0.43.0+ asset is not available for your platform yet, build from source.

One line, no Go toolchain needed:

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
```

It picks the build for your platform from the latest release, checks the published
SHA-256, and puts the binary in `~/.local/bin` (`OPENWEBHANDS_BIN_DIR` to change
that). Linux and macOS amd64/arm64, and Windows amd64, are published. Windows ARM64 builds from source.

<details>
<summary><b>From source</b></summary>

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build -o ~/bin/openwebhands ./apps/cli
```

Go 1.25 or newer. `go build all` builds every module in the workspace.

</details>

<details>
<summary><b>Verify it</b></summary>

```bash
openwebhands doctor          # names the browser it found, and drives one page
openwebhands version
```

</details>

<details>
<summary><b>Using a coding agent? (Claude Code, Cursor, Codex)</b></summary>

Register the MCP server instead of calling the SDK:

```bash
claude mcp add openwebhands -- openwebhands mcp
```

Ready-made configs for Claude Code, Codex and Cursor are in
[integrations/](integrations/), and the [browse skill](skills/browse/SKILL.md)
tells an agent *when* to reach for the browser.

</details>

Local runs need [Chrome](https://www.google.com/chrome/) or Chromium installed.
Full walkthrough: [DEMO.md](DEMO.md).

## Why openwebhands

<table>
  <tr>
    <td><strong>No model inside</strong></td>
    <td>The agent calling us is already a model. Nothing to provision, nothing to bill, and the same call gives the same answer twice.</td>
  </tr>
  <tr>
    <td><strong>Familiar API</strong></td>
    <td><code>goto</code>, <code>locator</code>, <code>snapshot</code>, <code>act</code>, <code>observe</code>, <code>extract</code>, <code>screenshot</code> — the Playwright-shaped methods a caller already knows, and the same response JSON.</td>
  </tr>
  <tr>
    <td><strong>One binary</strong></td>
    <td>No Node, no <code>node_modules</code>, no extension to load, no browser download. Go 1.25 and the Chrome you already have.</td>
  </tr>
  <tr>
    <td><strong>Sees where forms live</strong></td>
    <td>Controls inside iframes — cross-origin included — and open shadow roots appear in the snapshot, nested under the frame they belong to.</td>
  </tr>
  <tr>
    <td><strong>Fails out loud</strong></td>
    <td>An ambiguous instruction returns <code>ErrNoMatch</code> naming what it could not find, instead of guessing and clicking something.</td>
  </tr>
  <tr>
    <td><strong>Replayable selectors</strong></td>
    <td>Agent IDs bind to Chrome's document and DOM node, so reordered controls keep their identity and replaced nodes fail instead of clicking the wrong target. Explicit SDK selectors remain replayable.</td>
  </tr>
</table>

<details>
<summary><b>How the pieces fit</b></summary>

```
contracts/               Action, Snapshot, Snapshotter, Runner, Browser, Tab
plugins/browser-cdp/     the Chrome driver: launch, tabs, input, frames
plugins/mapper-dom/      page → []Action in one script, absolute XPaths
plugins/protocol-mcp/    the three tools, and the instructions they ship with
plugins/protocol-http/   the daemon: sessions, routes, the JSON any language reads
sdk/                     the product: the API a caller uses
sdks/python/             the Python client, no dependencies
sdks/typescript/         the JavaScript client, no dependencies
apps/cli/                one binary: serve, mcp, doctor, init, version
apps/demo/               go run ./apps/demo — the two-minute demo
integrations/            configs for Claude Code, Codex, Cursor
skills/browse/           a Claude skill: when to reach for the browser
```

</details>

<details>
<summary><b>What is not here</b></summary>

No cloud browser, no extension transport, no model provider, no worker batches,
no framework integrations beyond the MCP configs above. The Python and JavaScript
clients are thin: they speak the HTTP API and nothing else, so there is no second
implementation of the browser to drift.

</details>

## Run it in a container

The image is a distroless build of the same binary, with no port to publish: the
process is healthy when it answers MCP on stdin.

```bash
docker build -t openwebhands .
docker run -i --rm --network host openwebhands
```

Chrome runs on the host or in a sidecar; point the container at it with
`OPENWEBHANDS_ARGS` and a profile directory, or run it with `--network host` as
above.

## Local MCP: browser tools with nothing to install

`openwebhands mcp` puts `run`, `snapshot` and `screenshot` in any MCP client, over
stdio, against the Chrome on this machine. No account, no key, no network.

```bash
claude mcp add openwebhands -- openwebhands mcp
```

<details>
<summary><b>Cursor, Codex, and other MCP clients</b></summary>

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

The server sends its instructions in the MCP handshake, so there is no prompt to
paste. Open with `run {"op":"goto","url":"https://example.com"}`, read with
`snapshot {}`, and act with `run {"op":"click","id":"1-42"}` using an ID actually
returned by the snapshot. Re-snapshot to verify; use screenshots for visual content. `openwebhands instructions` prints the same text for a `CLAUDE.md`.

</details>

## Behaving like a person

An agent browsing the way a human does needs to scroll, look, navigate and click —
and to see into the places a page hides its controls.

```go
page.GetByText("Sign in", nil).Click(ctx, nil)             // by the words on it
page.GetByRole("button", &openwebhands.GetByRoleOptions{Name: "Pay invoice"}).Click(ctx, nil)

// Narrow the way a person does: the button in the card that says Billing.
page.Locator(".card").Filter(&openwebhands.LocatorFilterOptions{HasText: "Billing"}).
    Locator("button").First().Click(ctx, nil)

page.Scroll(ctx, 0, 600)                                   // read further down
page.SetViewportSize(ctx, openwebhands.PageViewportSize{Width: 390, Height: 844})
page.DragAndDrop(ctx, "#card-3", "#done")                  // press, move, release
format := "A4"
pdf, _ := page.PDF(ctx, &openwebhands.PagePDFOptions{Format: &format})
```

Agent snapshots use Chrome's accessibility tree, with embedded frame controls
nested under their frame when Chrome exposes them. Unavailable frame contents
are marked explicitly. The SDK's original DOM snapshots and selectors remain
available for existing callers.

## Docs and resources

<table>
  <tr>
    <td><a href="DEMO.md">Demo</a></td>
    <td>Two minutes, one command, and what to say while it runs</td>
  </tr>
  <tr>
    <td><a href="AGENTS.md">Agents</a></td>
    <td>The rules for working on this repository</td>
  </tr>
  <tr>
    <td><a href="CONTRIBUTING.md">Contributing</a></td>
    <td>How to add a capability without breaking the surface</td>
  </tr>
  <tr>
    <td><a href="AGENT.md">Agent walkthrough</a></td>
    <td>Every input and output an agent sees, from a real run</td>
  </tr>
  <tr>
    <td><a href="RIVALS.md">Rivals</a></td>
    <td>What five browser tools hand an agent before it clicks</td>
  </tr>
  <tr>
    <td><a href="LOOKUP.md">Lookup</a></td>
    <td>What the agent sees before it clicks, against Playwright's</td>
  </tr>
  <tr>
    <td><a href="BENCHMARK.md">Benchmark</a></td>
    <td>Measured against the other Go/Python/TS browser SDK on the same machine</td>
  </tr>
  <tr>
    <td><a href="SECURITY.md">Security</a></td>
    <td>The trust model, including what <code>allow_code</code> means</td>
  </tr>
  <tr>
    <td><a href="NOTICE">Notice</a></td>
    <td>Where the API comes from, and what was written here</td>
  </tr>
</table>

## Join the community

openwebhands is built in the open, and the fastest way to shape it is to show up.

- **[⭐ Star this repo](https://github.com/AMRITO-KUNDU/openwebhands)** — it is how most people find it
- **[🐛 Open an issue](https://github.com/AMRITO-KUNDU/openwebhands/issues)** — bug reports are the most useful contribution
- **[💬 Ask in an issue](https://github.com/AMRITO-KUNDU/openwebhands/issues/new)** — questions are welcome there too, and they stay searchable

### Contributing

The surface is not ours to change: it follows a published API so that a caller
ported to it compiles. Bug fixes, a better failure message, a page that breaks the
mapper — those are the best way to start. For anything larger, open an issue first
so the shape can be agreed before the code is written.

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build all
go run ./apps/demo
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full setup.

## Acknowledgements

Built on the work of others: [go-rod](https://github.com/go-rod/rod) for the Chrome
DevTools Protocol, the [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk)
for the server side, and Chrome itself for everything that actually renders.

## License

Licensed under the Apache License 2.0. Copyright 2026 Amrito Kundu.

[NOTICE](NOTICE) carries the provenance of the API shape, as the licence it derives
from requires.
