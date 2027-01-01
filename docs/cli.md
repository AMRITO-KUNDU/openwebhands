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

A snapshot shows actionable references like `- button "Submit" [ref=e2]`
next to a Chrome-computed accessible role and name. Use `@e2` as the target
(the older document-sequence ref syntax is still accepted for migration). Use the **actual** reference from your snapshot:

```sh
openwebhands click @e2
openwebhands snapshot
openwebhands close
```

## Commands

Selectors are strict: a CSS or semantic locator must resolve to exactly one
node; duplicate matches fail instead of selecting an arbitrary first match.
`find first|last|nth` explicitly opts into positional choice. Refs returned
by snapshot bind to a live node and its semantic context.

| Command | Purpose |
| --- | --- |
| `open [url]` / `goto` / `navigate` | Start private daemon and navigate, or open blank |
| `snapshot [-i] [-c] [-d N] [-s CSS] [--delta] [--full]` | Native AX view, interactive/compact/depth/scope/delta options |
| `click <selector\|ref> [--button left\|right\|middle]` / `dblclick <selector\|ref>` | Real native pointer input |
| `fill <target> <text>` / `type <target> <text>` | Replace or append text on editable controls |
| `focus <target>` / `hover <target>` | Focus or hover safely |
| `press [target] <key>` / `keyboard type\|inserttext <text>` | Actual keyboard input |
| `check <target>` / `uncheck <target>` | Set and verify valid checkbox/switch state |
| `select <target> <value...> [--by value\|label]` | Choose exact values or labels; default tries value then label |
| `get text\|html\|value\|attr\|count\|box\|styles <target>` | Inspect an element; text without a target reads filtered page text |
| `get title\|url` / `is visible\|enabled\|checked <target>` | Metadata and state checks |
| `find role button click --name Submit` | Resolve a native semantic role/name and act |
| `find label\|text\|placeholder\|alt\|title\|testid <value> <action>` | Strict named or attribute selector |
| `find first\|last <CSS> <action>` / `find nth <index> <CSS> <action>` | Explicit positional choice |
| `scroll down\|up\|left\|right [pixels]` / `scrollintoview <target>` | Scroll page or bound control |
| `back` / `forward` / `reload` | Navigate history |
| `wait <ms\|target>` / `wait --url <pattern>` / `wait --text <text>` | Wait for condition; `--timeout MS` |
| `tab list` / `tab new [url]` / `tab <index>` / `tab close [id]` | Manage tabs (stable tab IDs also accepted) |
| `screenshot [--full] [path.png]` / `pdf <path>` | Capture PNG or PDF |
| `upload <target> <files...>` | Set local files on an actual enabled file input |
| `download <target> <path>` | Click and wait for a real download (up to 64 MiB) |
| `drag <source> <dest>` | Physical pointer drag between interactable nodes in the top document |
| `read [url] [--format text\|markdown] [--main]` | Read visible document text or clean Markdown; URL uses a disposable tab; `--main` prefers a unique visible main/article |
| `eval <expression>` | Evaluate JS only when permitted |
| `session [list\|info]` | List active local sessions or inspect one |
| `close [--all]` / `quit` / `exit` | Shut down a private session or all sessions in the configured state directory |

`snapshot -s` requires one exact top-level CSS root. References remain bound to
their document, real backend node and selected semantic container; a changed
or replaced target fails. Re-read after changes. Wrong control types, ambiguity,
disabled and covering elements fail instead of pretending the intended action
succeeded.

`snapshot --delta --json` sends `data.kind` = full, unchanged or delta.
A delta has `baseRevision`, `revision`, a single bounded `treeChange`
(`startLine`, `deleteCount`, `lines`) and reference changes. Large changes
and missing baselines use full output; `--delta --full` resets the baseline.
The state is per tab and snapshot option set. A bare `--full` includes all passive
text. This is a compact, versioned delta interface, not a claim of complete AB
wire-protocol conformance.

Example:

```sh
openwebhands fill '#query' -- '--literal text'
openwebhands find role button click --name Submit
openwebhands --json get title
# {"success":true,"data":{"title":"Example Domain","url":"https://example.com/"}}
```

JSON mode uses a stable success/data or error/code envelope. Refused
operations have a nonzero exit code. Rendered reads on a provided URL use a temporary browser tab, not an
HTTP Markdown-first fetch. Downloads are bounded and use the caller's explicit
output path. A growing subset of advanced agent-browser commands is implemented below. JavaScript dialog management, remote browser/provider integrations, video recording, HAR, credential vault, plugins, and flow replay are not yet implemented. This is not a claim of exact upstream parity. Existing MCP and SDK surfaces remain available.

## Advanced native commands

| Command | Purpose |
| --- | --- |
| `frame <selector|ref>` / `frame main` | Select one live iframe by identity; snapshot, find, get and eval operate there. A replaced frame is refused. |
| `wait --fn <expression>` / `wait --load load|domcontentloaded` | Bounded waits; custom JS requires code mode |
| `set viewport <w> <h>` / `set geo <lat> <lng>` | Native emulation on the active tab |
| `set offline [on|off]` / `set headers <json>` | Configure network behavior on the active tab |
| `set media dark|light [reduced-motion]` | Emulate display preferences |
| `mouse move <x> <y>` / `mouse down|up [button]` / `mouse wheel <dy> [dx]` | Native coordinate input |
| `keydown <key>` / `keyup <key>` | Hold and release a key |
| `cookies get [name]` / `cookies clear` / `cookies set <name> <value>` | Browser cookies; set accepts --url, --domain, --path, --secure, --http-only, --same-site, --expires |
| `storage local|session get [key]` / `set <key> <value>` / `remove <key>` / `clear` | Native storage for the selected origin |
| `state save <path>` / `state load <path>` | Save cookies plus current origin localStorage in a private JSON file; open the saved origin before loading. No partitioned cookies or multi-origin restore. |
| `console [--clear]` / `errors [--clear]` | Bounded native browser event logs |
| `network requests [--clear] [--filter substring]` | Bounded request history |
| `network route <pattern> --abort` / `network unroute [pattern]` | Native request interception on active tab; also accepts --body, --allow-origin and --resource-type. Resource type follows Chrome Fetch classification (Chromium may classify JavaScript fetch as XHR). |
| `highlight <selector|ref>` | Highlight a bound element via Chrome Overlay |
| `eval <javascript>` | Native page evaluation with promise resolution and errors, behind code policy |
| `connect [auto\|port\|local CDP URL] [page-url]` / `--cdp <port> snapshot` | Consent-gated local Chrome attach; closing the CLI leaves the existing browser running |
| `get cdp-url` | Get the local debugging endpoint; treat it like a credential |
| `batch "command ..." ... [--bail] [--omit-command]` | Sequential CLI operations using the same daemon; no shell substitution |
| `screenshot --if-changed [path]` / `--threshold 0..1` | Skip unchanged images using per-tab pixel history |
| `plugin list` / `plugin show <name>` | Inspect the compiled engine providers |
| `trace start\|stop [path]` / `profiler start\|stop [path]` | Native Chrome trace and CPU profile; explicit files, max 16 MiB. Trace is browser-wide; keep unrelated private tabs out of a traced attached browser. |

For agent workflows, `open URL --observe` returns the initial accessibility tree, and `click @eN --observe` returns the action receipt plus a compact diff. `OPENWEBHANDS_OBSERVE=1` enables this for supported actions by default. JSON mode includes `snapshot_observation` separately from the action result. An observation failure never replays the action.

For Chrome 144+, open `chrome://inspect/#remote-debugging`, enable Remote Debugging, and run `openwebhands connect auto` (or simply `openwebhands connect`). Approve the Chrome prompt if shown. Use `openwebhands connect auto https://example.com --observe` to connect, open a new tab and inspect it in one command. The command uses Chrome's local connection record, not copied cookies or a new profile. Existing tabs are discovered without attaching to every document; select the intended tab or create a new one explicitly. A timeout is not a successful click; inspect current state before retrying.

Cookie and state output can contain credentials. Treat state files as secrets. The browser is no longer forced to impersonate Rod's default desktop device; its actual installed UA is retained by default. Browser settings are per active tab and should not be mistaken for persistent browser-wide settings.

## Agent-first mode

Use the same commands through `openwebhands agent`. Opening returns the initial tree and actions return the diff by default. The existing CLI and `--observe` remain compatible.

```sh
openwebhands agent open https://example.com
openwebhands agent click @e1 --expect-text "Expected visible text"
openwebhands agent verify --expect-url /expected
```

Use the actual ref from the current tree. `--expect-text` and `--expect-url` are optional literal conditions (all supplied conditions must match), observed within a bounded four-second wait. JSON output includes a separate `verification` receipt; action dispatch success does not mean the condition was observed. A verification check never replays input. `openwebhands agent` with no command starts the agent-first MCP server.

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

Global flags can appear before or after the command, before a literal `--` boundary: `--session NAME`, `--headed`,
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
Unix). It never connects to an arbitrary server at a common port. The explicit authenticated `serve` and local `mcp` remain separate
entry points using the same engine.

Prefer the accessibility tree over screenshots for text and controls.
Use screenshots for layout, maps, charts, canvas, and other visual evidence.

Auto-discovered `config.yaml` is not trusted to set the browser executable, extra
launch arguments, profile directory, or proxy. Use an explicit `--config PATH`
for a file you trust, or set trusted environment variables. Code mode can be
disabled by project config; it cannot be enabled above the default or trusted
environment policy by an auto-discovered config.

`eval -b BASE64` and `eval --stdin` accept explicit script input. Use
`storage local key` as shorthand for `storage local get key`. A `tN` tab
alias is accepted alongside the native `tab-N` ID and legacy numeric index.
`diff snapshot` compares with the last ordinary, unfiltered snapshot using
the same versioned delta mechanism, not a second snapshot engine.


### Reading content vs choosing actions

```sh
openwebhands read https://example.com --markdown --main
openwebhands snapshot -i
```

The content reader converts visible rendered HTML with the upstream native Go
HTML-to-Markdown library. It preserves headings, lists, links, emphasis, code,
and tables (minimal padding, empty rows omitted), flattens Chrome-identified layout tables and explicitly marked presentation tables, excludes scripts, hidden/inert content and input values, and does
not download image resources. `--main` uses a unique visible main landmark,
else one article, else the body; JSON reports the chosen `scope`. It is not a
general-purpose article-extraction heuristic and does not carry action refs,
cross-frame content or canvas pixels. Use `snapshot` and `snapshot -i` for live
controls and semantic context. Hints are bounded evidence, not guessed names
or locator inputs. The default text format remains available.

The same reader is available as HTTP `POST /v1/read` with `{"format":"markdown","main":true}` and MCP `run` with `{"op":"read","format":"markdown","main":true}`. The SDK uses `Page.ReadContent` with `contracts.ReadOptions`.


### Navigation reliability

A successful pointer or keyboard activation follows a correlated new target
when the browser exposes it. The originating page is kept as a fallback if
the popup closes. If a new target is not reported, `get attr @eN href` and
`tab new URL` can recover through the exact observed link.

JSON action responses include an additive `observation` alongside the returned URL, describing
readiness, matching main-document HTTP status (when known) and an unverified
goal outcome. Plain CLI output reports observed URL changes, HTTP errors and
pending loads. `OK` means the command was dispatched, not that a booking,
purchase or other intended state was verified. Read again after any action.
Pointer hits on covered elements stay refused, with bounded identifying
information about the covering element when available; inspect the active
dialog and use ordinary keyboard navigation when appropriate. Site access
controls and human verification are never bypassed.
