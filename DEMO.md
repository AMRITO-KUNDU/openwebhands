# Demo — two minutes, one command

Everything below runs on the laptop you are standing at. No account, no API key,
no network: the demo serves its own page and drives the Chrome already installed.

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build all
go run ./apps/demo          # add -show to watch the window
```

You should see, in this order:

```
LAUNCH — one static binary, no Node, no extension
GOTO — Page.Goto returns the real response
   status 200 OK · 4 headers · X-Demo: openwebhands
SNAPSHOT — Page.SnapshotTree prints Stagehand's tree
   [0-1] heading: Your order
   [0-2] textbox: you@example.com
   [0-3] button: Add to cart
RUN — act by the id the snapshot printed
   id 0-3 resolves to /html[1]/body[1]/button[1]
   cart is now 1
OBSERVE — Stagehand.Observe returns Action[]
   { "data": [ … ], "metadata": { "cache": { "status": "DISABLED" }, "usage": {} } }
ACT — Stagehand.Act takes a sentence
CODE — a script, for what a sequence of clicks cannot express
   { "rows": 3, "total": 51 }
EXTRACT — Stagehand.Extract reads a schema off the page
PDF — Page.PDF, because a browser is more than clicks
done — every step above ran against a real browser on this machine.
```

## The thirty-second version, for an agent

The same thing over MCP, with Stagehand's own three-tool surface:

```bash
go build -o openwebhands ./apps/cli
./openwebhands mcp -surface facade        # tools/list: run, snapshot, screenshot
```

`-surface full` (the default) adds `act`, `observe`, `extract`, `goto`, `locator`
and `page`. `scripts/mcp-smoke.py` drives the whole flow and prints a line per
check — run it before you present, it takes about forty seconds:

```bash
python3 scripts/mcp-smoke.py ./openwebhands
```

## What is identical, and what is not

Say this before anyone asks.

| | Identical | Not identical |
|---|---|---|
| **Go API** | `LaunchLocalBrowser`, `Create`, `Browser.Context().Pages()`, `Page.Goto/Locator/PDF/SnapshotTree`, `Act`, `Observe`, `Extract`, `Close` — same names, same option structs | Their SDK also has `LaunchBrowserbase`, batches, clipboard, WebMCP events across frames |
| **Responses** | `{data, metadata}`, `action_description`, `input_tokens`, `cache.status` — byte-identical to their generated models, asserted in `sdk/models_test.go` | Token counts are zero: no inference runs here |
| **Snapshot** | `[0-3] button: Add to cart`, two spaces per level, `[selected]`/`[checked]`, plus `xpathMap`/`urlMap` | Theirs includes iframe subtrees inline; ours lists frame controls in `Observe` with `deep:` selectors |
| **MCP facade** | `run`, `snapshot`, `screenshot`; `{completed, url}`; the exact recovery strings ("call snapshot again") | Their `run` code executes in their extension worker; ours runs in the page |
| **Model** | — | **There is none.** Stagehand calls an LLM inside `act`/`observe`/`extract`; here the caller is the agent and the answer comes from the page |

The last row is the whole architecture, and it is worth one sentence on stage:
*"We kept their surface and their responses; the model stayed where it belongs, in
the agent that is already talking to us."*

## Three questions you will get

**"Is it a fork of Stagehand?"** No. It is a Go implementation of their public
surface, written against their published protocol schema and Go SDK — MIT, with
attribution in the README.

**"What happens when the instruction is ambiguous?"** It fails with `ErrNoMatch`
and says what it could not find, rather than guessing and clicking something. That
is the honest answer, and it is also the safe one.

**"Why Go?"** One static binary. No Node, no `node_modules`, no extension to load,
no browser download — the demo you just watched had nothing installed for it.

## If something breaks

- **`no browser found`** — install Chrome or Chromium; `./openwebhands doctor`
  names what it found and what it could not.
- **`chromium exited` in a container** — set
  `OPENWEBHANDS_ARGS="no-sandbox disable-dev-shm-usage"`.
- **The page will not scroll or click** — that is the one thing worth rehearsing:
  `scripts/mcp-smoke.py` covers scroll, PDF, snapshot, run-by-id and code mode, so
  if it passes, the demo will.
