# Command line

The CLI is a direct interface for shell-based agents such as Codex or Claude
Code: open a page, read its compact accessibility tree, act on a reference, and
verify the result. No model or API key is required.

The command-line workflow is available on main. Build from source until a
release containing it is published:

```sh
git clone https://github.com/AMRITO-KUNDU/openwebhands.git
cd openwebhands
go build -o openwebhands ./apps/cli
./openwebhands open https://example.com
./openwebhands snapshot -i
```

A snapshot shows actionable references like `[@e1-2]` next to a role and
accessible name. Use the **actual** reference from your snapshot:

```sh
openwebhands click @e1-2
openwebhands snapshot
openwebhands close
```

## Commands

| Command | Purpose |
| --- | --- |
| `open <url>` | Open a page, starting a private local daemon on demand |
| `snapshot [-i] [--full] [--filter TEXT] [--depth N]` | Read the tree; `-i` emphasizes controls and headings |
| `click <ref>` | Click the exact referenced node |
| `fill <ref> <value>` / `type <ref> <value>` | Replace or append text |
| `press [ref] <key>` | Send a key; omit the ref to use current focus |
| `hover <ref>` / `check <ref>` / `uncheck <ref>` | Interact with controls |
| `select <ref> <value>` | Select a visible option |
| `scroll up\|down\|left\|right [pixels]` | Scroll the page (default 500 pixels) |
| `scroll-to <ref>` | Bring a control into view |
| `back` / `forward` / `reload` | Navigate history |
| `get text\|title\|url` | Read page content or metadata |
| `wait <milliseconds>` / `wait --url <substring>` | Wait for time or a URL change (up to 30s for URL) |
| `tab list` / `tab new [url]` | List or open tabs |
| `tab select <id>` / `tab close [id]` | Select or close a stable tab ID |
| `screenshot [--full] <path.png>` | Save the actual rendered image |
| `eval <expression>` | Evaluate JavaScript, only when code mode is enabled |
| `close` | Close the browser, flush its profile, and stop its daemon |

References expire when their document or semantics change. Re-snapshot after
navigation or state changes. A moved element keeps its ID; a replaced element
does not. `snapshot -i` is deliberately action-focused; use plain `snapshot`
when nearby text matters, and `--full` when passive text was omitted.

## Sessions and flags

Commands share one browser until `close` or one hour idle. They do not launch
Chrome per invocation. Use independent sessions for different tasks:

```sh
openwebhands --session research open https://example.com
openwebhands --session research snapshot -i
openwebhands --session other --headed open https://example.org
openwebhands --session research close
openwebhands --session other close
```

Global flags go before the command: `--session NAME`, `--headed`,
`--config PATH`, `--json`. The last flag emits structured JSON instead of
human-readable output. For example:

```sh
openwebhands --json snapshot -i
```

`--headed` and `--config` configure a new session; close an existing session
before changing launch settings. Set `user_data_dir` in a config or
`OPENWEBHANDS_USER_DATA_DIR` if cookies should survive daemon shutdown. Do not
point multiple concurrent sessions at the same Chrome profile.
`OPENWEBHANDS_SESSION` selects a default session; `OPENWEBHANDS_STATE_DIR` can
override the per-user cache directory for tests.

The auto-started daemon binds an ephemeral loopback port and requires a
random bearer token stored in the session's private state file (mode 0600 on
Unix). It never connects to an arbitrary server at a common port. The existing
explicit `serve` and `mcp` commands are unchanged and use the same browser
engine.

Prefer the accessibility tree over screenshots for text and controls.
Use screenshots for layout, maps, charts, canvas, and other visual evidence.
