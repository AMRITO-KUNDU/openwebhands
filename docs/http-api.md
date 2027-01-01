# HTTP API

```bash
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"  # keep private
openwebhands serve                 # http://127.0.0.1:7373
openwebhands serve --addr 127.0.0.1:9000 --headed --user-data-dir ~/.owh
```

One browser, kept alive, reached by any language that can send JSON. Every
response is the SDK's own result, so what you read here is what Go reads.

## The default session

A call that names no session uses **`default`**, launched on the first request and
kept until you close it. After starting the authenticated server, the first call launches the browser:

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/goto -d '{"url":"https://example.com"}'
```

Named sessions exist for running several browsers side by side. Pass
`?session=name` or `"session": "name"` in the body; a new name launches a new
browser.

## Errors

JSON, with the status code repeated in the body:

```json
{"error": "no matching element: nothing on the page answers [\"invoice total\"]", "code": 422}
```

| Status | Meaning |
|---|---|
| 401 | missing or incorrect bearer token |
| 403 | code mode disabled |
| 400 | the request is malformed or incomplete |
| 404 | no such session or route |
| 422 | the page answered nothing (`ErrNoMatch`) |
| 500 | the browser failed |

422 is separate from 400 on purpose: the request was fine, the page had no answer,
and rewording is the fix rather than repairing the call.

## Endpoints

### `GET /health`

```json
{"status":"ok","product":"openwebhands","version":"0.43.0","sessions":0}
```

No browser is launched to answer this, so it is safe to poll.

### `GET /`

Every endpoint, with a one-line description. This is the documentation a caller
finds by accident.

### `POST /v1/goto`

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/goto -d '{"url":"https://example.com","timeout_ms":30000}'
```

```json
{"url":"https://example.com/","title":"Example Domain","status":200,"status_text":"OK"}
```

### `GET /v1/snapshot`

The page as a tree, one line per node, in document order. Each actionable line
carries a bracketed id; that id is what `run` takes.

| Query | What it does |
|---|---|
| `format` | `tree` (default), `cli` (box characters), `markdown` (the page as a document, ids kept) |
| `full` | keep all passive text as well as controls |
| `max_depth` | keep lines at this depth or shallower |
| `filter` | keep lines matching a substring, or `/regexp/` |
| `compact` | drop lines nothing can act on |
| `ids` | also return the id → live reference map (not a replayable XPath) |

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" 'localhost:7373/v1/snapshot?compact=true'
```

```json
{"url":"https://example.com/","title":"Example Domain","tree":"[0-1] heading \"Example Domain\"\n[0-2] link \"More information...\""}
```

IDs bind to a document and a real Chrome node, not its DOM position. After a
replacement or navigation (even to the same URL), an old ID fails; take a fresh
snapshot. Text and grouping lines are not action references.

### `POST /v1/run`

Four shapes, easiest first.

```bash
# a sentence — no snapshot, no id
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"instruction":"fill the email with a@b.com"}'

# one action
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"op":"click","id":"0-2"}'

# several, in order
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"actions":[{"op":"fill","id":"0-3","value":"a@b.com"},{"op":"click","id":"0-4"}]}'

# a script, when a sequence of clicks cannot express it (needs --allow-code)
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/run -d '{"code":"return document.title"}'
```

Ops: `click`, `fill`, `type`, `press`, `hover`, `check`, `uncheck`, `select`,
`scroll_to`.

A sentence is resolved by the deterministic matcher against the page it is on. It
does not guess: when nothing scores, the call fails with 422 and names what it
could not find.

### `POST /v1/extract`

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/extract -d '{"fields":["invoice number","total","date"]}'
```

```json
{"data":{"invoice number":"INV-002","total":"₹8,500"},"metadata":{...}}
```

Fields the page does not answer are omitted rather than invented. `{"schema":
{"total":"number"}}` works too — the keys are the fields.

### `POST /v1/evaluate`

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/evaluate -d '{"expression":"document.title"}'
```

Returns the expression's own JSON.

### `GET /v1/text`

The page's visible text: `{"url": "...", "text": "..."}`.

### `GET /v1/screenshot`, `GET /v1/pdf`

Bytes, not JSON. `?full_page=true` for the whole scrollable page; `?format=jpeg`
for the screenshot, `?format=A4` for the PDF.

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" 'localhost:7373/v1/screenshot?full_page=true' -o page.png
```

### Sessions

```bash
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" -X POST localhost:7373/v1/sessions -d '{"name":"work"}'
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" localhost:7373/v1/sessions
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" -X DELETE localhost:7373/v1/sessions/work
curl -s -H "Authorization: Bearer $OPENWEBHANDS_HTTP_TOKEN" -X POST localhost:7373/v1/close -d '{"session":"default"}'
```

## Security

`serve` accepts only loopback binds. Every route, including health and discovery,
requires `Authorization: Bearer <token>` by default. Set a private random token
of at least 32 printable non-space ASCII characters in `OPENWEBHANDS_HTTP_TOKEN`.
Use an authenticated TLS reverse proxy or SSH tunnel for remote clients; never
publish the plain HTTP browser port. Legacy anonymous access requires explicitly
unsetting the token and passing `--insecure-local-http` (loopback only). It gives
any local process control of the browser; do not use it with sensitive profiles.
Both `/v1/run` script mode and `/v1/evaluate` are denied when code mode is off.

### Browser navigation, tabs and metadata

`GET /v1/page` returns the active page URL and title without taking a snapshot.
`GET /v1/tabs` lists stable page IDs and the active page. `POST /v1/tabs` accepts
`{"op":"new","url":"https://example.com"}`, `{"op":"select","id":"tab-1"}`,
or `{"op":"close","id":"tab-1"}`. Read actual IDs from the list.

Page-level `POST /v1/run` accepts `{"op":"press","value":"Enter"}`,
`{"op":"scroll","dx":0,"dy":500}`, `{"op":"back"}`, `{"op":"forward"}`,
`{"op":"reload"}`, and `{"op":"wait-url","value":"example.com"}` without a
snapshot or script. The usual per-reference operations still work unchanged.


### Agent selectors and inspection

`POST /v1/run` accepts either a live snapshot `id` or a strict `selector`
(CSS), never both. Optional `kind` accepts role, label, text, placeholder, alt,
title, testid, first/last/nth; `name` narrows a role and `index` selects nth.
`POST /v1/inspect` takes the same target plus `property`
(text, html, value, attr, visible, enabled, checked, box, styles, count).
`attribute` is required for attr inspection. The implementation uses fixed
operations, not user-supplied JavaScript. Ambiguity is refused. Native refs
bind to browser document and backend node identity.

`POST /v1/read` accepts optional `url` and returns visible rendered text.
An explicit URL is opened in a temporary tab that is closed afterward.
`POST /v1/download` accepts a strict target, waits for the actual Chrome
download event (bounded to 25 seconds and 64 MiB), and returns binary bytes.
`POST /v1/drag` takes `source` and `dest` strict target objects and
performs a physical pointer drag in the top-level page.

### Verify a condition

`POST /v1/verify` with `{"expect":{"text":"Saved","url_contains":"/settings"}}` returns a read-only receipt (`state`, `matched`, and the individual condition results). Either or both conditions may be supplied. A mismatch does not replay or infer the success of any action.
