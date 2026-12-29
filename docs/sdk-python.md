# Python SDK

```bash
pip install openwebhands
```

No dependencies — it is built on `urllib`, so installing it does not pull a
package tree in behind it. It needs the `openwebhands` binary on `PATH`, and it
starts the daemon for you when it is.

```python
import openwebhands

browser = openwebhands.Browser()          # starts `openwebhands serve` if needed
browser.goto("https://example.com")
print(browser.snapshot())
browser.act("click the more information link")
```

## The loop

```python
tree = browser.snapshot()                  # the page, one line per node
line = [l for l in tree.splitlines() if "Sign in" in l][0]
id = line[line.index("[") + 1:line.index("]")]

browser.click(id)                          # act on the id the tree gave you
browser.fill(id, "someone@example.com")    # or skip the tree entirely:
browser.act("fill the email with someone@example.com")
```

A sentence needs no snapshot. An id needs one, and raises rather than clicking
the wrong thing if the page moved under it.

## Reading data

```python
data = browser.extract(["invoice number", "total", "date"])
# {'invoice number': 'INV-002', 'total': '₹8,500'}

print(browser.text())                      # the page's visible text
print(browser.evaluate("document.title"))  # any expression
```

A field the page does not answer is omitted, not invented. A page that answers
nothing raises `NoMatchError`.

## Sessions

Sessions are separate browsers. Most code never names one.

```python
work = openwebhands.Browser(session="work")
work.goto("https://mail.example.com")
```

## Keeping a login

```python
browser = openwebhands.Browser()
browser.shutdown()                          # stop the daemon it started
```

Start the daemon yourself when you want a profile that survives restarts:

```bash
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"
openwebhands serve --user-data-dir ~/.owh/profile
```

## API

| Method | Returns |
|---|---|
| `goto(url, timeout_ms=None)` | `{url, title, status, status_text}` |
| `snapshot(format=None, full=False, max_depth=None, filter=None, compact=False)` | the tree as a string |
| `snapshot_details(..., with_ids=False)` | `{url, title, tree, ids?}` |
| `act(instruction)` | `{completed, url, action_description, message}` |
| `click/fill/type/press/hover/check/uncheck/scroll_to(id[, value])` | `{completed, url}` |
| `select(id, *values)` | `{completed, url}` |
| `run(actions)` | `{completed, url}` |
| `code(script)` | the script's value |
| `extract(fields, instruction="")` | a dict of the fields the page answered |
| `evaluate(expression)` | any JSON |
| `text()` | the visible text |
| `screenshot(path=None, full_page=False)` | PNG bytes |
| `pdf(path=None, format=None)` | PDF bytes |
| `health()` | `{status, product, version, sessions}` |
| `close()` / `shutdown()` | close the session / stop the daemon it started |

Errors: `OpenWebHandsError` (with `.status`), `NoMatchError` (422),
`ConnectionFailed` (no daemon and none could be started).

### HTTP authentication

The client generates a private bearer token when it starts its own daemon. To
connect to an existing secured daemon or share it across clients, set the same
`OPENWEBHANDS_HTTP_TOKEN` in the server and client environments, or pass `token`
to the Python constructor / JavaScript options. A 401 means the existing daemon
denied the credentials; the client will not replace it. Remote token-bearing
URLs require HTTPS. No model-provider key is required.
