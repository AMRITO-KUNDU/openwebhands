# openwebhands

A browser for agents, in **Stagehand's shape**, written in Go.

The surface is Stagehand's: `init`, `act`, `observe`, `extract`, `agent`, with
`Action` and `ActResult` in the same fields, over the same XPath-selector model.
What is different is one thing, stated up front:

> **There is no model inside.** Stagehand calls an LLM in `observe`, `extract`
> and `agent`. Here the caller already is one — Claude Code, opencode, Cursor, a
> Go service with its own client — so the browser is the hands and the agent is
> the brain. Every method answers deterministically from the page. Inject a
> `Model` and they route through it instead.

One static binary. No Node, no npm, no Python. Chrome or Chromium is the only
dependency.

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
openwebhands init        # writes config.yaml
openwebhands doctor      # launches the browser and reads a real page
```

## Use it from an agent (MCP)

Add it to your MCP client — Claude Code, opencode, Cursor, anything that speaks
the protocol:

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

Six tools. That is the whole surface, because an agent does not need thirty verbs
to click a button:

| Tool | Does | Returns |
|---|---|---|
| `act` | one action, from a plain-language instruction or a deterministic `Action` | `{success, message, actionDescription, actions}` |
| `observe` | what can be done to the page, best match first | `Action[]` |
| `extract` | data off the page, against a schema | `{data, missing, material, url, title}` |
| `agent` | a multi-step task, run step by step | `{success, message, plan, actions, steps}` |
| `page` | `goto`, `back`, `forward`, `reload`, `url`, `title` | `{url, title}` |
| `screenshot` | the page as PNG | image |

An `Action` is `{selector, description, method, arguments}` — `selector` is an
absolute XPath, so it can be stored, logged, sent over a wire and replayed later:

```json
{ "selector": "/html[1]/body[1]/form[1]/button[1]",
  "description": "button \"Sign in\"",
  "method": "click",
  "arguments": [] }
```

## Use it from Go

```go
package main

import (
    "context"
    "fmt"

    stagehand "openwebhands/sdk"
)

func main() {
    ctx := context.Background()
    sh := stagehand.New(stagehand.WithHeadless(false))
    if err := sh.Init(ctx); err != nil {
        panic(err)
    }
    defer sh.Close(ctx)

    if err := sh.Page().Goto(ctx, "https://example.com/login"); err != nil {
        panic(err)
    }

    // Deterministic: the page says what it offers, the instruction picks one.
    if res, _ := sh.Act(ctx, "fill the Email field with hi@example.com"); !res.Success {
        fmt.Println(res.Message)
    }
    sh.Act(ctx, "click the Sign in button")

    // Or take the actions and decide yourself.
    actions, _ := sh.Observe(ctx, "the password field")
    actions[0].Method = "fill"
    actions[0].Arguments = []string{"secret"}
    sh.ActAction(ctx, actions[0])

    data, _ := sh.Extract(ctx, "the account email", map[string]any{"email": ""})
    fmt.Println(data.Data, data.Missing)
}
```

`New` takes options: `WithHeadless`, `WithMode("launch"|"attach")`,
`WithCDPURL`, `WithUserDataDir` (persistent logins), `WithProxy`,
`WithUserAgent`, `WithExecPath`, `WithBrowserArgs`, `WithMaxElements`,
`WithTimeout`, `WithModel`.

## How it differs from Stagehand

| | Stagehand (TypeScript) | openwebhands (Go) |
|---|---|---|
| Model calls | inside `observe`, `extract`, `agent` | **none**; optional via `WithModel` |
| Language | TypeScript / Python | Go, single static binary |
| Transport | library | library **and** MCP over stdio |
| Selectors | XPath | XPath (same) |
| `Action` / `ActResult` | — | same fields |
| `env` | `LOCAL`, `BROWSERBASE` | `LOCAL` (BROWSERBASE refused by name) |
| `agent` modes | CUA, DOM, Hybrid | DOM (the other two refused by name) |
| Browser | Playwright/Puppeteer/Patchright | Chrome/Chromium over CDP |
| `variables` (`%name%`) | yes | yes, substituted locally |
| `observe` ranking | model | deterministic score over the page's own words |
| `extract` | model fills the schema | label matching, plus `material` for your model |

Without a model, `act` and `observe` are exact when the instruction names
something the page says ("click Sign in", "the email field"). They are honest
when it does not: `act` returns `success: false` with the reason rather than
clicking something plausible. `extract` never invents a value — unmatched fields
come back in `missing`.

## Plugins

Everything below the surface is a plugin behind a `contracts` interface, started
by `kernel.Registry` in order and stopped in reverse. `openwebhands doctor`
prints the list.

```
contracts/            the interfaces: Browser, Tab, Actable, Action, Snapshot,
                      Snapshotter, Runner, Manifest
kernel/               the plugin interface, the registry, the event bus
plugins/mapper-dom/   page → []Action, one script, absolute XPaths
plugins/actions/      one Action → done (click, fill, select, press, hover, …)
plugins/browser-cdp/  the Chrome driver: launch, attach, tabs, input, frames
plugins/protocol-mcp/ the six tools, a thin adapter over the SDK
sdk/                  the product: New, Init, Act, Observe, Extract, Agent
apps/cli/             the binary: config, doctor, init, mcp
```

Adding a capability is adding a module:

1. Put the interface in `contracts/` (keep it small).
2. Write a module under `plugins/` with its own `go.mod`, a `replace` in
   `go.work` and in `sdk/go.mod`, implementing `kernel.Plugin`
   (`Name`, `Manifest`, `Init`, `Start`, `Stop`).
3. Register it in `sdk/stagehand.go` where the registry is built.
4. Expose it as a tool in `plugins/protocol-mcp` **only** if it belongs on the
   agent surface — the surface is deliberately six tools.
5. Test it without a browser where you can, and against `fixtures/` where you
   cannot.

## Status

Verified in CI against a real Chromium: the snapshot finds controls and their
XPaths, `act` clicks and fills and the change is visible in the page, `select`
works, `extract` reads back a typed value and reports what is missing, `agent`
runs a two-step task, and the MCP smoke test drives the login fixture end to end.

Known limits, stated rather than discovered later:

- **`BROWSERBASE` is not implemented.** `env: BROWSERBASE` fails at `Init` with a
  clear message; it does not silently run locally.
- **CUA and HYBRID agent modes are not implemented.** They need a vision model
  and coordinate actions; both are refused by name.
- **The snapshot does not walk into iframes or shadow roots.** Elements inside
  them are invisible to `observe` and unreachable by `act`. The driver can reach
  them (`DeepScan`); the mapper does not use it yet.
- **No model provider ships here.** `WithModel` is an interface for you to fill.

## Building

```bash
make check     # gofmt, vet, lint, tests — the gate CI runs
make test      # unit and browser tests, per module (browser tests skip without Chrome)
make smoke     # build, then drive fixtures/login.html over MCP
make build     # ./openwebhands
```

The workspace root is a `go.work` over eight modules, so `go build ./...` and
`go vet ./...` find nothing there; both are run per module.

## Licence and attribution

Apache-2.0 (see `LICENSE`). The API surface deliberately mirrors
[Stagehand](https://github.com/browserbase/stagehand) by Browserbase, so that a
caller porting from it keeps its vocabulary. No Stagehand source is included or
copied: this is an independent Go implementation of a compatible surface. If you
build on it, keep that attribution.
