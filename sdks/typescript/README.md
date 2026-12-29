# openwebhands — JavaScript client

A browser for agents, from JavaScript. No model, no key, no account: this is a
client for the Chrome already on your machine.

```bash
npm install openwebhands
```

```javascript
import { Browser } from "openwebhands";

const browser = new Browser();          // starts the daemon if it is not running
await browser.goto("https://example.com");
console.log(await browser.snapshot());
await browser.act("click the more information link");
```

Zero dependencies, Node 18+, types included. Needs the `openwebhands` binary on
`PATH`, which it starts for you.

| Method | Returns |
|---|---|
| `goto(url)` | `{url, title, status, status_text}` |
| `snapshot()` | the page as a tree, one line per node, each with an id |
| `act("click sign in")` | `{completed, url, action_description, message}` |
| `click(id)`, `fill(id, value)`, `select(id, ...values)`, … | `{completed, url}` |
| `extract(["total", "date"])` | the fields the page answered |
| `screenshot(path)`, `pdf(path)` | `Uint8Array`, also written to path |
| `close()`, `shutdown()` | close the session / stop the daemon it started |

Docs: [JavaScript SDK](https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/sdk-typescript.md) ·
[HTTP API](https://github.com/AMRITO-KUNDU/openwebhands/blob/main/docs/http-api.md)

### HTTP authentication

The client generates a private bearer token when it starts its own daemon. To
connect to an existing secured daemon or share it across clients, set the same
`OPENWEBHANDS_HTTP_TOKEN` in the server and client environments, or pass `token`
to the Python constructor / JavaScript options. A 401 means the existing daemon
denied the credentials; the client will not replace it. Remote token-bearing
URLs require HTTPS. No model-provider key is required.
