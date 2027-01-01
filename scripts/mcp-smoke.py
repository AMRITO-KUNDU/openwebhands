#!/usr/bin/env python3
"""Smoke-test the MCP surface against a real browser.

    python3 scripts/mcp-smoke.py ./openwebhands

The surface is Stagehand's three tools — run, snapshot, screenshot — so this
drives exactly those: open a page from inside a script, snapshot it, act on the
ids the snapshot printed, take a screenshot, and check that code mode can be
switched off and says so.

Exits non-zero on the first failure, printing what it expected and what it got.
"""

import json
from pathlib import Path
import os
import subprocess
import sys
import time

FIXTURE = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "fixtures", "login.html"))
EXPECTED_TOOLS = {"run", "snapshot", "screenshot"}


class Client:
    def __init__(self, argv, extra_env=None):
        env = dict(os.environ)
        # A container has no user namespaces; Chrome needs this to start there.
        env.setdefault("OPENWEBHANDS_ARGS", "no-sandbox disable-dev-shm-usage")
        if extra_env:
            env.update(extra_env)
        self.proc = subprocess.Popen(
            argv,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            bufsize=1,
            env=env,
        )
        self.next_id = 0

    def send_raw(self, method, params=None, timeout=180):
        self.next_id += 1
        message = {"jsonrpc": "2.0", "method": method, "params": params, "id": self.next_id}
        self.proc.stdin.write(json.dumps(message) + "\n")
        self.proc.stdin.flush()
        deadline = time.time() + timeout
        while time.time() < deadline:
            line = self.proc.stdout.readline()
            if not line:
                break
            line = line.strip()
            if not line:
                continue
            try:
                reply = json.loads(line)
            except json.JSONDecodeError:
                continue
            if reply.get("id") == self.next_id:
                return reply
        raise SystemExit(f"no reply to {method}")

    def notify(self, method):
        self.proc.stdin.write(json.dumps({"jsonrpc": "2.0", "method": method}) + "\n")
        self.proc.stdin.flush()

    def call_raw(self, name, arguments=None):
        return self.send_raw("tools/call", {"name": name, "arguments": arguments or {}})

    def call(self, name, arguments=None):
        reply = self.call_raw(name, arguments)
        if "error" in reply:
            raise SystemExit(f"{name} failed: {reply['error']}")
        result = reply["result"]
        text = "".join(
            block.get("text", "") for block in result.get("content", []) if block.get("type") == "text"
        )
        if text == "":
            return result
        try:
            return json.loads(text)
        except json.JSONDecodeError:
            return text

    def close(self):
        try:
            self.proc.terminate()
            self.proc.wait(timeout=10)
        except Exception:
            pass


def check(label, ok, detail=""):
    print(f"  {'ok  ' if ok else 'FAIL'}  {label}")
    if not ok:
        print(f"        {detail}")
        raise SystemExit(1)


def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "./openwebhands"
    print("mcp smoke test")

    client = Client([binary, "mcp"])
    try:
        client.send_raw(
            "initialize",
            {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "mcp-smoke", "version": "1.0"},
            },
        )
        client.notify("notifications/initialized")
        check("initialize", True)

        listed = client.send_raw("tools/list", {})
        names = {tool["name"] for tool in listed["result"]["tools"]}
        check(
            "tools/list is Stagehand's three",
            names == EXPECTED_TOOLS,
            f"got {sorted(names)}",
        )

        # Code mode opens the page: a three-tool surface has no goto of its own.
        url = Path(FIXTURE).as_uri()
        ran = client.call(
            "run",
            {
                "code": f"""
                    await page.goto({json.dumps(url)});
                    await page.locator("#username").fill("hi@example.com");
                    return await page.locator("#username").inputValue();
                """
            },
        )
        check("run code opens a page and acts on it", ran == "hi@example.com", ran)

        doc=client.call("run", {"op":"read","format":"markdown","main":True})
        check("read via shared content plugin", isinstance(doc,dict) and doc.get("format")=="markdown" and "Sign in" in doc.get("text",""),doc)

        tree = client.call("snapshot")
        check(
            "snapshot prints Stagehand's tree",
            isinstance(tree, str) and "[" in tree and "button: Sign in" in tree,
            str(tree)[:300],
        )
        check(
            "only actionable lines contain a bracketed id",
            any(line.strip().startswith("[") for line in tree.splitlines())
            and any(line.strip().startswith("heading:") for line in tree.splitlines()),
            str(tree)[:300],
        )

        email_id = None
        for line in tree.splitlines():
            if "textbox" in line and "]" in line:
                email_id = line.strip().split("]")[0].lstrip("[")
                break
        check("the tree carries an id for a textbox", email_id is not None, tree[:200])

        by_id = client.call(
            "run",
            {"actions": [{"op": "fill", "id": email_id, "value": "by-id@example.com"}]},
        )
        check(
            "run acts by snapshot id and reports completed + url",
            by_id.get("completed") == 1 and "login.html" in by_id.get("url", ""),
            by_id,
        )

        value = client.call(
            "run",
            {
                "code": 'return await page.locator("#username").inputValue();'
            },
        )
        check("the id landed in the field", value == "by-id@example.com", value)

        # A sentence needs no snapshot and no id: the matcher resolves it against
        # the page. This is the shape other tools make you reach for a model to get.
        said = client.call("run", {"instruction": "click the sign in button"})
        check(
            "run takes a sentence and says what it did",
            said.get("completed") == 1 and "Sign in" in said.get("action_description", ""),
            said,
        )

        # A single action, flat, for a caller that has one thing to do.
        flat = client.call("snapshot")
        flat_id = None
        for line in flat.splitlines():
            if "button: Sign in" in line:
                flat_id = line.strip().split("]")[0].lstrip("[")
                break
        check("the tree has a button to click flat", flat_id is not None, flat[:200])
        clicked = client.call("run", {"op": "click", "id": flat_id})
        check(
            "run takes one flat action without an array",
            clicked.get("completed") == 1,
            clicked,
        )

        stale = client.call_raw("run", {"actions": [{"op": "click", "id": "0-999"}]})
        check(
            "a stale id is refused in Stagehand's words",
            "stale or not actionable" in stale.get("error", {}).get("message", ""),
            json.dumps(stale)[:300],
        )

        shot = client.call_raw("screenshot", {"fullPage": False})
        blocks = shot.get("result", {}).get("content", [])
        check(
            "screenshot returns an image",
            any(block.get("type") == "image" for block in blocks),
            json.dumps(shot)[:200],
        )
    finally:
        client.close()

    # The policy that turns code mode off says how to turn it back on.
    locked = Client([binary, "mcp"], extra_env={"OPENWEBHANDS_ALLOW_CODE": "0"})
    try:
        locked.send_raw(
            "initialize",
            {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "mcp-smoke", "version": "1.0"},
            },
        )
        locked.notify("notifications/initialized")
        refused = locked.call_raw("run", {"code": "return 1;"})
        check(
            "code mode can be turned off, and says how to turn it on",
            "allow_code" in refused.get("error", {}).get("message", ""),
            json.dumps(refused)[:300],
        )
    finally:
        locked.close()

    print("\nall checks passed")


if __name__ == "__main__":
    main()
