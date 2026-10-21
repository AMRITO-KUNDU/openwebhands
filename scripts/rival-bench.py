#!/usr/bin/env python3
"""
Measure same-lane rivals over MCP, in the same units we measure ourselves.

Every server here speaks MCP over stdio, which is the only thing they have in
common and therefore the only fair ground. For each one:

  - the size of tools/list, which is context a caller pays before doing anything
  - the size of the page description after a navigate, which is the thing this
    whole category exists to produce

Nothing here calls an LLM. These are tool servers; the caller owns the loop, so
the perception layer can be measured on its own.
"""
import json, os, subprocess, sys, threading, time

SERVERS = {
    "playwright-mcp":      ["node", "node_modules/@playwright/mcp/cli.js", "--headless", "--isolated",
                            "--executable-path", "/usr/local/bin/chromium"],
    "chrome-devtools-mcp": ["node", "node_modules/chrome-devtools-mcp/build/src/bin/chrome-devtools-mcp.js",
                            "--headless", "--executablePath", "/usr/local/bin/chromium"],
    "public-browser":      ["node", "node_modules/public-browser/build/index.js"],
    "bb-browser":          ["node", "node_modules/bb-browser/dist/cli.js", "mcp"],
}

PAGE = sys.argv[1] if len(sys.argv) > 1 else "https://example.com/"


class StdioMCP:
    def __init__(self, cmd, timeout=90):
        self.p = subprocess.Popen(cmd, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, text=True, bufsize=1)
        self.id = 0
        self.timeout = timeout
        self.lock = threading.Lock()

    def send(self, method, params=None):
        with self.lock:
            self.id += 1
            msg = {"jsonrpc": "2.0", "method": method, "id": self.id}
            if params is not None:
                msg["params"] = params
            try:
                self.p.stdin.write(json.dumps(msg) + "\n")
                self.p.stdin.flush()
            except Exception:
                return None
            deadline = time.time() + self.timeout
            while time.time() < deadline:
                line = self.p.stdout.readline()
                if not line:
                    time.sleep(0.05)
                    continue
                line = line.strip()
                if not line:
                    continue
                try:
                    j = json.loads(line)
                except Exception:
                    continue
                if j.get("id") == self.id:
                    return j
            return None

    def notify(self, method, params=None):
        msg = {"jsonrpc": "2.0", "method": method}
        if params is not None:
            msg["params"] = params
        try:
            self.p.stdin.write(json.dumps(msg) + "\n")
            self.p.stdin.flush()
        except Exception:
            pass

    def close(self):
        try:
            self.p.terminate()
            self.p.wait(timeout=5)
        except Exception:
            try:
                self.p.kill()
            except Exception:
                pass


def text_of(result):
    if not result:
        return ""
    out = []
    for c in result.get("content", []) or []:
        if c.get("type") == "text":
            out.append(c.get("text", ""))
        elif c.get("type") == "image":
            out.append("<image %d bytes>" % len(c.get("data", "")))
    return "\n".join(out)


def find_tool(tools, *wanted):
    for t in tools:
        n = t["name"].lower()
        for w in wanted:
            if n == w:
                return t["name"]
    for t in tools:
        n = t["name"].lower()
        for w in wanted:
            if w in n:
                return t["name"]
    return None


def measure(name, cmd):
    print(f"\n=== {name} ===")
    m = StdioMCP(cmd)
    try:
        r = m.send("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                                  "clientInfo": {"name": "rivalbench", "version": "1"}})
        if not r or "result" not in r:
            print("  no initialize response")
            return None
        m.notify("notifications/initialized", {})
        tl = m.send("tools/list", {})
        if not tl or "result" not in tl:
            print("  no tools/list response")
            return None
        tools = tl["result"]["tools"]
        raw_tools = json.dumps(tl["result"])
        print(f"  tools          : {len(tools)}")
        print(f"  tools/list     : {len(raw_tools):,} chars  ~{len(raw_tools)//4:,} tokens")

        nav = find_tool(tools, "browser_navigate", "navigate", "goto", "open_url", "open")
        # Each server names its page description differently. These are the real
        # names, read off each server's own tools/list rather than guessed.
        snap = find_tool(tools, "browser_snapshot", "take_snapshot", "view_page",
                         "snapshot", "page_content", "read_page")
        print(f"  navigate tool  : {nav}")
        print(f"  snapshot tool  : {snap}")

        if nav:
            t0 = time.time()
            rn = m.send("tools/call", {"name": nav, "arguments": {"url": PAGE}})
            dt = time.time() - t0
            body = text_of(rn.get("result") if rn else None)
            print(f"  navigate reply : {len(body):,} chars  {dt:.1f}s")

        if snap:
            args = {}
            for key in ("level", "interactive", "pageIdx", "full", "format"):
                pass
            t0 = time.time()
            rs = m.send("tools/call", {"name": snap, "arguments": args})
            dt = time.time() - t0
            body = text_of(rs.get("result") if rs else None)
            print(f"  PAGE DESCRIPTION: {len(body):,} chars  ~{len(body)//4:,} tokens  {dt:.1f}s")
            return {"name": name, "tools": len(tools), "tools_chars": len(raw_tools),
                    "snapshot_chars": len(body), "seconds": dt}
        return {"name": name, "tools": len(tools), "tools_chars": len(raw_tools),
                "snapshot_chars": None, "seconds": None}
    except Exception as e:
        print(f"  ERROR: {type(e).__name__}: {str(e)[:120]}")
        return None
    finally:
        m.close()


if __name__ == "__main__":
    only = os.environ.get("ONLY")
    print(f"page: {PAGE}", flush=True)
    results = []
    for name, cmd in SERVERS.items():
        if only and only != name:
            continue
        try:
            r = measure(name, cmd)
            if r:
                results.append(r)
        except Exception as e:
            print(f"\n=== {name} ===\n  failed to start: {str(e)[:120]}")
    print("\n" + "=" * 74)
    print(f"{'server':22s} {'tools':>6s} {'tools chars':>12s} {'page desc':>12s}")
    for r in results:
        sd = f"{r['snapshot_chars']:,}" if r["snapshot_chars"] else "-"
        print(f"{r['name']:22s} {r['tools']:>6d} {r['tools_chars']:>12,} {sd:>12s}")
