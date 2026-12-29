# Quickstart

Two minutes, no key, no account, no model.

## 1. Install the binary

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDO/openwebhands/main/install.sh | sh
```

Windows:

```powershell
irm https://raw.githubusercontent.com/AMRITO-KUNDO/openwebhands/main/install.ps1 | iex
```

From source, if you already have Go 1.25:

```bash
go install github.com/AMRITO-KUNDO/openwebhands/apps/cli@latest
```

Check it, and check that it can find Chrome:

```bash
openwebhands version
openwebhands doctor
```

## 2. Pick one of four ways in

### CLI, for shell-based agents

The new CLI is available on main (build from source until its next release).
It starts a private persistent browser automatically.

```sh
openwebhands open https://example.com
openwebhands snapshot -i
openwebhands click @e2  # use the actual ref in the tree
openwebhands close
```

See the [complete CLI reference](cli.md) for isolated sessions, tabs, and JSON output.

### A. HTTP, from any language

```bash
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"  # keep private
openwebhands serve            # 127.0.0.1:7373, stays up, keeps the browser warm
```

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/goto -d '{"url":"https://example.com"}'
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/snapshot
```

The snapshot is the page as a tree, one line per node, and the bracketed id on a
line is what you act on:

```
[0-1] heading "Example Domain"
[0-2] link "More information..." 
```

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"op":"click","id":"0-2"}'
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"instruction":"click the more information link"}'
```

Full reference: [HTTP API](http-api.md).

### B. MCP, from an agent

```bash
claude mcp add openwebhands -- openwebhands mcp
```

Three tools — `run`, `snapshot`, `screenshot` — over stdio, against the Chrome on
this machine. See [MCP](mcp.md).

### C. An SDK

```bash
pip install openwebhands
npm install openwebhands
```

```python
import openwebhands

browser = openwebhands.Browser()        # starts the daemon if it is not running
browser.goto("https://example.com")
print(browser.snapshot())
browser.act("click the more information link")
```

```javascript
import { Browser } from "openwebhands";

const browser = new Browser();
await browser.goto("https://example.com");
console.log(await browser.snapshot());
await browser.act("click the more information link");
```

Both clients are dependency-free and start the daemon for you when the binary is
on `PATH`. Details: [Python](sdk-python.md), [JavaScript](sdk-typescript.md).

## 3. The loop

Every way in follows the same three steps, because that is what the browser
actually gives you:

1. **Navigate** — `goto`.
2. **Read** — `snapshot`, and take an id off a line, or skip straight to a
   sentence.
3. **Act** — by id (`{"op":"click","id":"0-2"}`) or by sentence
   (`{"instruction":"click the more information link"}`).

A sentence needs no snapshot. An id needs one, and fails loudly if the page moved
under it.

## Keeping a login

Set a profile directory and the cookies survive restarts:

```bash
openwebhands serve --user-data-dir ~/.openwebhands/profile
```

Sign in once in a headed browser (`--headed`), then run headless against the same
profile.
