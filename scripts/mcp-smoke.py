#!/usr/bin/env python3
"""Smoke-test the MCP surface against a real browser.

    python3 scripts/mcp-smoke.py ./openwebhands

It starts the binary, speaks JSON-RPC over stdio, and drives the login fixture:
list the tools, open the page, observe it, fill the email, click Sign in, read the
value back, and check that every result carries Stagehand's {data, metadata}
envelope. Anything less does not prove the product works — the tools can all be
listed by a server that cannot see a page.

Exits non-zero on the first failure, printing what it expected and what it got.
"""

import json
import os
import re
import subprocess
import sys
import time

FIXTURE = os.path.join(
    os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "fixtures", "login.html"
)
EXPECTED_TOOLS = {
    "snapshot", "run", "act", "observe", "extract", "goto", "locator", "screenshot", "page",
}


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

    def send_raw(self, method, params=None, timeout=120):
        """Send and return the whole JSON-RPC object, error included."""
        self.next_id += 1
        msg = {"jsonrpc": "2.0", "method": method, "params": params, "id": self.next_id}
        self.proc.stdin.write(json.dumps(msg) + "\n")
        self.proc.stdin.flush()
        deadline = time.time() + timeout
        while time.time() < deadline:
            line = self.proc.stdout.readline()
            if not line:
                raise SystemExit("server closed the pipe\n" + self.proc.stderr.read())
            line = line.strip()
            if not line:
                continue
            obj = json.loads(line)
            if obj.get("id") == self.next_id:
                return obj
        raise SystemExit(f"timed out waiting for response {self.next_id}")

    def read(self, want_id, timeout=120):
        deadline = time.time() + timeout
        while time.time() < deadline:
            line = self.proc.stdout.readline()
            if not line:
                raise SystemExit("server closed the pipe\n" + self.proc.stderr.read())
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

    def call_text(self, name, args=None):
        """Call a tool whose result is plain text, not JSON."""
        result = self.send("tools/call", {"name": name, "arguments": args or {}})
        return "".join(
            block.get("text", "")
            for block in result.get("content", [])
            if block.get("type") == "text"
        )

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


def envelope(label, result):
    """Every Stagehand result is {data, metadata}, with a cache status."""
    check(
        label + " carries {data, metadata}",
        isinstance(result.get("data"), (dict, list))
        and result.get("metadata", {}).get("cache", {}).get("status") == "DISABLED",
        json.dumps(result)[:300],
    )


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
        check("tools/list has the seven tools", names == EXPECTED_TOOLS, f"got {sorted(names)}")

        page = client.call("goto", {"url": "file://" + FIXTURE})
        check("goto the login fixture", "login.html" in page.get("url", ""), page)

        # Stagehand's snapshot text: one line per node, bracketed id first.
        tree = client.call_text("snapshot")
        check(
            "snapshot prints Stagehand's tree",
            "[0-" in tree and "button: Sign in" in tree and "textbox: Email" in tree,
            tree[:400],
        )
        check(
            "every snapshot line starts with a bracketed id",
            all(
                re.match(r"^\s*\[\d+-\d+] ", line)
                for line in tree.splitlines()
                if line.strip()
            ),
            tree[:400],
        )

        email_id = next(
            (line.strip().split("]")[0].lstrip("[") for line in tree.splitlines() if "textbox: Email" in line),
            None,
        )
        check("the tree carries an id for the email field", email_id is not None, tree[:200])

        ran = client.call(
            "run",
            {"actions": [{"op": "fill", "id": email_id, "value": "hi@example.com"}]},
        )
        check(
            "run acts by snapshot id and reports completed + url",
            ran.get("completed") == 1 and "login.html" in ran.get("url", ""),
            ran,
        )
        value = client.call("locator", {"selector": "#username", "method": "value"})
        check("the id landed in the field", value.get("result") == "hi@example.com", value)

        stale = client.send_raw(
            "tools/call",
            {"name": "run", "arguments": {"actions": [{"op": "click", "id": "0-999"}]}},
        )
        check(
            "a stale id is refused in Stagehand's words",
            "stale or not actionable" in stale.get("error", {}).get("message", ""),
            json.dumps(stale)[:300],
        )

        found = client.call("observe", {"instruction": "the email field"})
        envelope("observe", found)
        check("observe finds the email field", bool(found.get("data")), found)
        first = found["data"][0]
        check(
            "observe returns an XPath and a method",
            first["selector"].startswith("/html") and first.get("method"),
            first,
        )

        filled = client.call("act", {"instruction": "fill the Email field with hi@example.com"})
        envelope("act", filled)
        check("act fills the email field", filled["data"]["success"] is True, filled)

        clicked = client.call("act", {"instruction": "click the Sign in button"})
        check("act clicks Sign in", clicked["data"]["success"] is True, clicked)

        extracted = client.call(
            "extract", {"instruction": "the email", "schema": {"Email": ""}}
        )
        envelope("extract", extracted)
        check(
            "extract reads the value back",
            extracted["data"].get("Email") == "hi@example.com",
            extracted,
        )

        value = client.call(
            "locator", {"selector": first["selector"], "method": "value"}
        )
        check("locator reads the same value", value.get("result") == "hi@example.com", value)

        missing = client.send_raw(
            "tools/call",
            {"name": "act", "arguments": {"instruction": "click the refund button"}},
        )
        check(
            "act reports a miss instead of guessing",
            "no matching element" in missing.get("error", {}).get("message", ""),
            json.dumps(missing)[:300],
        )

        centre = client.call(
            "locator", {"selector": first["selector"], "method": "centroid"}
        )
        check(
            "locator reports the element's centre",
            centre.get("result", {}).get("x", 0) > 0 and centre.get("result", {}).get("y", 0) > 0,
            centre,
        )

        scrolled = client.call("page", {"action": "scroll", "dx": 0, "dy": 200})
        check("page scrolls", scrolled.get("ok") is True, scrolled)

        pdf = client.call("page", {"action": "pdf", "format": "A4"})
        check(
            "page renders a PDF",
            pdf.get("bytes", 0) > 500 and pdf.get("pdf_base64", "").startswith("JVBERi"),
            {k: (v if k != "pdf_base64" else v[:16]) for k, v in pdf.items()},
        )

        # Code mode: allowed by default, and the escape hatch is the point.
        ran_code = client.call(
            "run",
            {
                "code": """
                    const rows = await page.locator("form input").count();
                    await page.locator("#username").fill("code@example.com");
                    return { rows, value: await page.locator("#username").inputValue() };
                """
            },
        )
        check(
            "run executes a script and returns its value",
            ran_code.get("value") == "code@example.com" and ran_code.get("rows", 0) >= 2,
            ran_code,
        )

        # ... and the policy that turns it off says how to turn it back on.
        locked = Client([binary, "mcp"], extra_env={"OPENWEBHANDS_ALLOW_CODE": "0"})
        try:
            locked.send(
                "initialize",
                {
                    "protocolVersion": "2025-06-18",
                    "capabilities": {},
                    "clientInfo": {"name": "mcp-smoke", "version": "1.0"},
                },
            )
            locked.send("notifications/initialized", notify=True)
            refused = locked.send_raw(
                "tools/call",
                {"name": "run", "arguments": {"code": "return 1;"}},
            )
            check(
                "code mode can be turned off, and says how to turn it on",
                "allow_code" in refused.get("error", {}).get("message", ""),
                json.dumps(refused)[:300],
            )
        finally:
            locked.close()

        print("\nall checks passed")
    finally:
        client.close()


if __name__ == "__main__":
    main()
