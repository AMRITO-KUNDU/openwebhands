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
