#!/usr/bin/env python3
"""Smoke-test the MCP surface against a real browser.

    python3 scripts/mcp-smoke.py ./openwebhands

It starts the binary, speaks JSON-RPC over stdio, and drives the login fixture:
list the tools, open the page, find the email field, fill it, click Sign in, and
read the value back. Anything less does not prove the product works — the tools
can all be listed by a server that cannot see a page.

Exits non-zero on the first failure, printing what it expected and what it got.
"""

import json
import os
import subprocess
import sys
import time

FIXTURE = os.path.join(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "fixtures", "login.html"
)
EXPECTED_TOOLS = {"act", "observe", "extract", "agent", "page", "screenshot"}


class Client:
    def __init__(self, argv):
        env = dict(os.environ)
        # A container has no user namespaces; Chrome needs this to start there.
        env.setdefault("OPENWEBHANDS_BROWSER_ARGS", "no-sandbox")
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

    def send(self, method, params=None, notify=False):
        msg = {"jsonrpc": "2.0", "method": method}
        if params is not None:
            msg["params"] = params
        if not notify:
            self.next_id += 1
            msg["id"] = self.next_id
        self.proc.stdin.write(json.dumps(msg) + "\n")
        self.proc.stdin.flush()
        if notify:
            return None
        return self.read(self.next_id)

    def read(self, want_id, timeout=90):
        deadline = time.time() + timeout
        while time.time() < deadline:
            line = self.proc.stdout.readline()
            if not line:
                err = self.proc.stderr.read()
                raise SystemExit(f"server closed the pipe\n{err}")
            line = line.strip()
            if not line:
                continue
            try:
                msg = json.loads(line)
            except json.JSONDecodeError:
                # A stray log line on stdout would break a real client too.
                raise SystemExit(f"non-JSON on stdout: {line!r}")
            if msg.get("id") == want_id:
                if "error" in msg:
                    raise SystemExit(f"{msg['error']}")
                return msg.get("result", {})
        raise SystemExit(f"timed out waiting for response {want_id}")

    def call(self, name, args):
        result = self.send("tools/call", {"name": name, "arguments": args})
        text = "".join(
            block.get("text", "")
            for block in result.get("content", [])
            if block.get("type") == "text"
        )
        try:
            return json.loads(text) if text else {}
        except json.JSONDecodeError:
            return {"_text": text}

    def close(self):
        try:
            self.proc.stdin.close()
        except Exception:
            pass
        try:
            self.proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            self.proc.kill()


def check(label, condition, detail=""):
    if condition:
        print(f"  ok    {label}")
        return
    print(f"  FAIL  {label}\n        {detail}")
    raise SystemExit(1)


def main():
    if len(sys.argv) < 2:
        raise SystemExit("usage: mcp-smoke.py ./openwebhands")
    binary = sys.argv[1]
    if not os.path.exists(binary):
        raise SystemExit(f"no binary at {binary}")

    client = Client([binary, "mcp"])
    try:
        print("mcp smoke test")
        init = client.send(
            "initialize",
            {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "mcp-smoke", "version": "1.0"},
            },
        )
        check(
            "initialize",
            init.get("serverInfo", {}).get("name") == "openwebhands",
            json.dumps(init)[:300],
        )
        client.send("notifications/initialized", notify=True)

        tools = client.send("tools/list", {}).get("tools", [])
        names = {t["name"] for t in tools}
        check("tools/list has the six tools", names == EXPECTED_TOOLS, f"got {sorted(names)}")

        page = client.call("page", {"action": "goto", "url": "file://" + FIXTURE})
        check("page goto the login fixture", "login.html" in page.get("url", ""), page)

        found = client.call("observe", {"instruction": "the email field"})
        check("observe finds the email field", bool(found), found)
        check(
            "observe returns an XPath and a method",
            found[0]["selector"].startswith("/html") and found[0].get("method"),
            found[0],
        )

        filled = client.call("act", {"instruction": "fill the Email field with hi@example.com"})
        check("act fills the email field", filled.get("success") is True, filled)

        clicked = client.call("act", {"instruction": "click the Sign in button"})
        check("act clicks Sign in", clicked.get("success") is True, clicked)

        data = client.call("extract", {"instruction": "the email", "schema": {"Email": ""}})
        check("extract reads the value back", data.get("data", {}).get("Email") == "hi@example.com", data)

        print("\nall checks passed")
    finally:
        client.close()


if __name__ == "__main__":
    main()
