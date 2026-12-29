# JavaScript SDK

```bash
npm install openwebhands
```

Zero dependencies, Node 18+ (it uses the built-in `fetch`). It needs the
`openwebhands` binary on `PATH` and starts the daemon for you when it is.

```javascript
import { Browser } from "openwebhands";

const browser = new Browser();
await browser.goto("https://example.com");
console.log(await browser.snapshot());
await browser.act("click the more information link");
```

## The loop

```javascript
const tree = await browser.snapshot();
const line = tree.split("\n").find((l) => l.includes("Sign in"));
const id = line.slice(line.indexOf("[") + 1, line.indexOf("]"));

await browser.click(id);
await browser.fill(id, "someone@example.com");
```

## Reading data

```javascript
const data = await browser.extract(["invoice number", "total"]);
// { "invoice number": "INV-002", total: "₹8,500" }

await browser.text();
await browser.evaluate("document.title");
```

## Captures

```javascript
await browser.screenshot("page.png", { fullPage: true });
await browser.pdf("page.pdf", { format: "A4" });
```

## Sessions and cleanup

```javascript
const work = new Browser({ session: "work" });

await browser.close();      // close the session's browser
browser.shutdown();         // stop the daemon this client started
```

## API

| Method | Returns |
|---|---|
| `goto(url, timeoutMs?)` | `{url, title, status, status_text}` |
| `snapshot(options?)` | the tree as a string |
| `snapshotDetails(options?)` | `{url, title, tree, ids?}` |
| `act(instruction)` | `{completed, url, action_description, message}` |
| `click/fill/type/press/hover/check/uncheck/scrollTo(id[, value])` | `{completed, url}` |
| `select(id, ...values)` | `{completed, url}` |
| `run(actions)` | `{completed, url}` |
| `code(script)` | the script's value |
| `extract(fields, instruction?)` | an object of the fields the page answered |
| `evaluate(expression)` | any JSON |
| `text()` | the visible text |
| `screenshot(path?, {fullPage})` | `Uint8Array` |
| `pdf(path?, {format})` | `Uint8Array` |
| `health()` | `{status, product, version, sessions}` |
| `close()` / `shutdown()` | close the session / stop the daemon it started |

Errors: `OpenWebHandsError` (with `.status`), `NoMatchError` (422),
`ConnectionFailed` (no daemon and none could be started).

TypeScript types ship with the package (`index.d.ts`); there is no build step and
no `@types` to install.

### HTTP authentication

The client generates a private bearer token when it starts its own daemon. To
connect to an existing secured daemon or share it across clients, set the same
`OPENWEBHANDS_HTTP_TOKEN` in the server and client environments, or pass `token`
to the Python constructor / JavaScript options. A 401 means the existing daemon
denied the credentials; the client will not replace it. Remote token-bearing
URLs require HTTPS. No model-provider key is required.
