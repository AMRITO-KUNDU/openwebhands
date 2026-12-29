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
| `read [url]` | Rendered visible text; URL opens a disposable tab and restores the active tab |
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
output path. Explicit frame selection and dialog management, CDP attach,
browser/provider integrations, advanced input modifiers, recording, HAR,
credential vault, plugins, and flow replay are not part of this core parity
release. Existing MCP and SDK surfaces remain available.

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
