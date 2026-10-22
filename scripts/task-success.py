#!/usr/bin/env python3
"""
Deterministic task-success suite for openwebhands.

This measures the thing the agent-benchmark leaderboards (WebVoyager,
Online-Mind2Web, WebArena) measure — whether a multi-step task completes — but
without an LLM in the loop, because openwebhands owns no control loop: a model
would be scoring the model, not the browser. So each task here is an *authored*
sequence of real steps against real fixtures, and success is a deterministic
signal the page itself sets (`window.__loggedIn`, a visible `#done`, and so on).

It is not comparable to a WebVoyager number, and it does not claim to be. It is
the framework's own success rate on the flows it exists to make reliable: log in,
fill a multi-step form, submit, refuse an ambiguous click, act through inert
paint, refuse a real cover, survive a re-render, open a new tab, extract a field.

    python3 scripts/task-success.py            # serves fixtures/ locally
    OPENWEBHANDS_BIN=./openwebhands python3 scripts/task-success.py
"""
import http.server, json, os, socketserver, subprocess, sys, threading, time

HERE = os.path.dirname(os.path.abspath(__file__))
FIXTURES = os.path.normpath(os.path.join(HERE, "..", "fixtures"))
BIN = os.environ.get("OPENWEBHANDS_BIN", "./openwebhands")
PORT = int(os.environ.get("TASK_PORT", "8077"))
BASE = f"http://127.0.0.1:{PORT}"


# --- serve the fixtures ------------------------------------------------------
class Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a):
        pass


Handler = lambda *a, **k: Quiet(*a, directory=FIXTURES, **k)
httpd = socketserver.TCPServer(("127.0.0.1", PORT), Handler)
httpd.allow_reuse_address = True
threading.Thread(target=httpd.serve_forever, daemon=True).start()


# --- minimal MCP stdio client ------------------------------------------------
class MCP:
    def __init__(self, timeout=60):
        env = dict(os.environ)
        env.setdefault("OPENWEBHANDS_ALLOW_LOCALHOST", "true")
        self.p = subprocess.Popen([BIN], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, text=True, bufsize=1, env=env)
        self.id = 0
        self.timeout = timeout
        self.lock = threading.Lock()

    def _rpc(self, method, params=None):
        with self.lock:
            self.id += 1
            msg = {"jsonrpc": "2.0", "method": method, "id": self.id}
            if params is not None:
                msg["params"] = params
            self.p.stdin.write(json.dumps(msg) + "\n")
            self.p.stdin.flush()
            deadline = time.time() + self.timeout
            while time.time() < deadline:
                line = self.p.stdout.readline()
                if not line:
                    if self.p.poll() is not None:
                        return None
                    time.sleep(0.05)
                    continue
                try:
                    j = json.loads(line)
                except Exception:
                    continue
                if j.get("id") == self.id:
                    return j
            return None

    def init(self):
        self._rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                                 "clientInfo": {"name": "task-success", "version": "1"}})
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}) + "\n")
        self.p.stdin.flush()

    def call(self, tool, args=None):
        """Return (text, is_error)."""
        r = self._rpc("tools/call", {"name": tool, "arguments": args or {}})
        if not r or "result" not in r:
            return "", True
        res = r["result"]
        txt = "\n".join(c.get("text", "") for c in res.get("content", []) if c.get("type") == "text")
        return txt, bool(res.get("isError"))

    def close(self):
        try:
            self.p.terminate(); self.p.wait(timeout=5)
        except Exception:
            try: self.p.kill()
            except Exception: pass


# --- the tasks ---------------------------------------------------------------
# Each returns (ok, detail). A task is a real sequence of steps; the pass signal
# is set by the fixture page, never guessed.

def t_login(m):
    m.call("browser_navigate", {"url": f"{BASE}/login.html"})
    m.call("browser_fill", {"target": "Email", "value": "alice@example.com"})
    m.call("browser_fill", {"target": "Password", "value": "hunter2"})
    m.call("browser_click", {"target": "Sign in"})
    txt, _ = m.call("browser_assert", {"condition": "window.__loggedIn === true"})
    return ("PASS" in txt), "sign in with two fields"


def t_wizard(m):
    m.call("browser_navigate", {"url": f"{BASE}/wizard.html"})
    m.call("browser_fill", {"target": "Address", "value": "12 Test Street"})
    m.call("browser_click", {"target": "Next"})
    m.call("browser_fill", {"target": "Card", "value": "4242 4242 4242 4242"})
    m.call("browser_click", {"target": "Next"})
    m.call("browser_click", {"target": "Place order"})
    txt, _ = m.call("browser_assert", {"condition": "window.__ordered === true"})
    return ("PASS" in txt), "three-step checkout across a re-rendered form"


def t_quiz(m):
    m.call("browser_navigate", {"url": f"{BASE}/quiz.html"})
    m.call("browser_click", {"target": "Blink"})
    m.call("browser_click", {"target": "display"})
    m.call("browser_click", {"target": "Submit answers"})
    txt, _ = m.call("browser_assert", {"condition": "window.__score === 2"})
    return ("PASS" in txt), "choose options, submit, read the score"


def t_ambiguous_refused(m):
    m.call("browser_navigate", {"url": f"{BASE}/ambiguous.html"})
    txt, err = m.call("browser_click", {"target": "Submit"})
    # Two buttons say "Submit". The right outcome is a refusal, not a coin flip.
    txt2, _ = m.call("browser_assert", {"condition": "window.__submitted === undefined"})
    refused = err or "ambig" in txt.lower() or "more than one" in txt.lower() or "refus" in txt.lower()
    return (refused and "PASS" in txt2), "two identical 'Submit' buttons — refuse, do not guess"


def t_occlusion_inert(m):
    m.call("browser_navigate", {"url": f"{BASE}/occluded.html"})
    m.call("browser_click", {"target": "Publish"})
    txt, _ = m.call("browser_assert", {"condition": "window.__published === true"})
    return ("PASS" in txt), "act through inert paint that means nothing"


def t_occlusion_real(m):
    m.call("browser_navigate", {"url": f"{BASE}/occluded.html"})
    txt, err = m.call("browser_click", {"target": "Blocked"})
    txt2, _ = m.call("browser_assert", {"condition": "window.__blockedClicked === undefined"})
    refused = err or "cover" in txt.lower() or "block" in txt.lower() or "refus" in txt.lower()
    return (refused and "PASS" in txt2), "refuse a button under a real cover"


def t_rerender_heal(m):
    m.call("browser_navigate", {"url": f"{BASE}/rerender.html"})
    m.call("browser_look")
    m.call("browser_click", {"target": "Shuffle"})
    m.call("browser_click", {"target": "Continue"})
    txt, _ = m.call("browser_assert", {"condition": "window.__continued === true"})
    return ("PASS" in txt), "act on a button whose handle died in a re-render"


def t_new_tab(m):
    m.call("browser_navigate", {"url": f"{BASE}/popup.html"})
    m.call("browser_click", {"target": "Open the second page"})
    txt, _ = m.call("browser_tabs", {"action": "list"})
    # A second tab is the signal; tab ids are opaque, so count them.
    return (txt.count("tab-") >= 2), "a link that opens a new tab"


def t_extract(m):
    m.call("browser_navigate", {"url": f"{BASE}/login.html"})
    m.call("browser_fill", {"target": "Email", "value": "zoe@example.com"})
    txt, _ = m.call("browser_extract", {"fields": '{"email":"#username","heading":"h1"}'})
    return ("zoe@example.com" in txt and "Sign in" in txt), "deterministic extract by CSS selector"


TASKS = [
    ("login", t_login),
    ("wizard (multi-step)", t_wizard),
    ("quiz (choose + submit)", t_quiz),
    ("ambiguous target refused", t_ambiguous_refused),
    ("act through inert paint", t_occlusion_inert),
    ("refuse a real cover", t_occlusion_real),
    ("survive a re-render", t_rerender_heal),
    ("open a new tab", t_new_tab),
    ("extract by selector", t_extract),
]


def main():
    m = MCP()
    try:
        m.init()
    except Exception as e:
        print(f"could not start {BIN}: {e}")
        return 1
    passed = 0
    print(f"openwebhands task-success suite — {len(TASKS)} authored tasks against fixtures\n")
    for name, fn in TASKS:
        try:
            ok, detail = fn(m)
        except Exception as e:
            ok, detail = False, f"error: {type(e).__name__}: {e}"
        passed += ok
        print(f"  [{'PASS' if ok else 'FAIL'}] {name:28s} {detail}")
    m.close()
    pct = 100 * passed / len(TASKS)
    print(f"\n{passed}/{len(TASKS)} tasks passed ({pct:.0f}%)")
    print("Authored deterministic flows — not a WebVoyager-style LLM benchmark.")
    return 0 if passed == len(TASKS) else 1


if __name__ == "__main__":
    sys.exit(main())
