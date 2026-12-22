# openwebhands — Python client

A browser for agents, from Python. No model, no key, no account: this is a client
for the Chrome already on your machine.

```bash
pip install openwebhands
```

```python
import openwebhands

browser = openwebhands.Browser()        # starts the daemon if it is not running
browser.goto("https://example.com")
print(browser.snapshot())
browser.act("click the more information link")
```

No dependencies — built on `urllib`. Needs the `openwebhands` binary on `PATH`,
which it starts for you.

| Method | Returns |
|---|---|
| `goto(url)` | `{url, title, status, status_text}` |
| `snapshot()` | the page as a tree, one line per node, each with an id |
| `act("click sign in")` | `{completed, url, action_description, message}` |
| `click(id)`, `fill(id, value)`, `select(id, *values)`, … | `{completed, url}` |
| `extract(["total", "date"])` | the fields the page answered |
| `screenshot(path)`, `pdf(path)` | bytes, also written to path |
| `close()`, `shutdown()` | close the session / stop the daemon it started |

Docs: [Python SDK](https://github.com/AMRITO-KUNDO/openwebhands/blob/main/docs/sdk-python.md) ·
[HTTP API](https://github.com/AMRITO-KUNDO/openwebhands/blob/main/docs/http-api.md)
