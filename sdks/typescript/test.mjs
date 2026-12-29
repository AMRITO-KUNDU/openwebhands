/**
 * The JavaScript client's own test: no browser needed for the shape of it, and the
 * live half runs when OPENWEBHANDS_LIVE is set, the same way the Go tests do.
 *
 *   node test.mjs
 *   OPENWEBHANDS_LIVE=1 node test.mjs
 */

import assert from "node:assert/strict";
import { createServer } from "node:http";
import { fileURLToPath } from "node:url";
import path from "node:path";
import { Browser, NoMatchError, OpenWebHandsError, VERSION } from "./index.js";

let failures = 0;
async function check(name, fn) {
  try {
    await fn();
    console.log(`ok   ${name}`);
  } catch (error) {
    failures++;
    console.error(`FAIL ${name}: ${error.message}`);
  }
}

await check("the module exports a version and a client", () => {
  assert.match(VERSION, /^\d+\.\d+\.\d+$/);
  assert.equal(typeof Browser, "function");
  assert.equal(typeof NoMatchError, "function");
});

await check("a client can be built without a daemon running", () => {
  const browser = new Browser({ baseUrl: "http://127.0.0.1:1", start: false });
  assert.equal(browser.session, "default");
  assert.equal(browser.baseUrl, "http://127.0.0.1:1");
});

await check("an unreachable daemon raises ConnectionFailed, not a crash", async () => {
  const browser = new Browser({ baseUrl: "http://127.0.0.1:1", start: false, timeoutMs: 2000 });
  await assert.rejects(() => browser.health(), (error) => {
    assert.equal(error.name, "ConnectionFailed");
    assert.ok(error instanceof OpenWebHandsError);
    return true;
  });
});

await check("HTTP bearer is sent; authentication failure never launches a replacement daemon", async () => {
  const token = "x".repeat(64);
  const server = createServer((req, res) => {
    const authorized = req.headers.authorization === `Bearer ${token}`;
    res.writeHead(authorized ? 200 : 401, {"Content-Type":"application/json"});
    res.end(JSON.stringify(authorized ? {status:"ok"} : {error:"auth required"}));
  });
  await new Promise(resolve => server.listen(0,"127.0.0.1",resolve));
  try {
    const baseUrl = `http://127.0.0.1:${server.address().port}`;
    assert.equal((await new Browser({baseUrl, token, start:false}).health()).status,"ok");
    await assert.rejects(()=>new Browser({baseUrl, token:"wrong"}).health(),err=>err.status===401);
    assert.throws(()=>new Browser({baseUrl:"http://example.com",token}),/HTTPS/);
  } finally { await new Promise(resolve=>server.close(resolve)); }
});

if (process.env.OPENWEBHANDS_LIVE) {
  const fixture = path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    "..", "..", "fixtures", "login.html",
  );

  await check("live: navigate, read, act by sentence, act by id, extract", async () => {
    const browser = new Browser();
    try {
      const health = await browser.health();
      assert.equal(health.status, "ok");

      const navigated = await browser.goto(`file://${fixture}`);
      assert.equal(navigated.title, "openwebhands test login");

      const tree = await browser.snapshot();
      assert.ok(tree.length > 0, "snapshot is empty");

      await browser.act("fill the email with js@example.com");
      const value = await browser.evaluate("document.getElementById('username').value");
      assert.equal(value, "js@example.com");

      const line = tree.split("\n").find((candidate) => candidate.includes("button: Sign in"));
      assert.ok(line, "no Sign in line in the tree");
      const id = line.slice(line.indexOf("[") + 1, line.indexOf("]"));
      const clicked = await browser.click(id);
      assert.equal(clicked.completed, 1);

      const data = await browser.extract(["Email"]);
      assert.equal(data.Email, "js@example.com");

      const png = await browser.screenshot();
      assert.equal(png[0], 0x89);
      assert.equal(png[1], 0x50);
    } finally {
      await browser.close();
      browser.shutdown();
    }
  });
} else {
  console.log("skip live: set OPENWEBHANDS_LIVE=1 to drive a real browser");
}

if (failures > 0) {
  console.error(`\n${failures} failed`);
  process.exit(1);
}
console.log("\nall passed");
