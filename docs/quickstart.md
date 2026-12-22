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

## 2. Give it to an agent

```bash
claude mcp add openwebhands -- openwebhands mcp
```

Three tools — `run`, `snapshot`, `screenshot` — over stdio, against the Chrome on
this machine. No port, no daemon, no key. See [MCP](mcp.md).

In Go, the same engine is a library:

```go
browser, _ := openwebhands.LaunchLocalBrowser(ctx, nil)
client, _ := openwebhands.Create(ctx, openwebhands.CreateOptions{Browser: browser})
pages, _ := browser.Context().Pages(ctx)
pages[0].Goto(ctx, "https://example.com", nil)
snapshot, _ := pages[0].Snapshot(ctx, nil)
fmt.Println(snapshot.FormattedTree)
```

## 3. The loop

Every call follows the same three steps, because that is what the browser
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

```yaml
# config.yaml
user_data_dir: ~/.openwebhands/profile
headless: false   # sign in once with a window, then set this back to true
```

Sign in once with a headed browser, then run headless against the same profile.
