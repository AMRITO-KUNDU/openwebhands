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
import http.server, json, os, queue, socketserver, subprocess, sys, threading, time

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


class FixtureServer(socketserver.TCPServer):
    allow_reuse_address = True


httpd = FixtureServer(("127.0.0.1", PORT), Handler)
threading.Thread(target=httpd.serve_forever, daemon=True).start()


# --- minimal MCP stdio client ------------------------------------------------
class MCP:
    def __init__(self, timeout=60):
        env = dict(os.environ)
        env.setdefault("OPENWEBHANDS_ALLOW_LOCALHOST", "true")
        # These authored regression flows intentionally exercise assertion,
        # tabs and extraction tools outside the default 13-tool profile.
        env["OPENWEBHANDS_TOOLS"] = "all"
        self.p = subprocess.Popen([BIN], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, text=True, bufsize=1, env=env)
        self.id = 0
        self.timeout = timeout
        self.lock = threading.Lock()
        self.responses = queue.Queue()
        threading.Thread(target=self._read_responses, daemon=True).start()

    def _read_responses(self):
        for line in self.p.stdout:
            self.responses.put(line)
        self.responses.put(None)

    def _rpc(self, method, params=None):
        with self.lock:
            self.id += 1
            msg = {"jsonrpc": "2.0", "method": method, "id": self.id}
            if params is not None:
                msg["params"] = params
            self.p.stdin.write(json.dumps(msg, ensure_ascii=False) + "\n")
            self.p.stdin.flush()
            deadline = time.time() + self.timeout
            while time.time() < deadline:
                try:
                    line = self.responses.get(timeout=max(0.01, deadline - time.time()))
                except queue.Empty:
                    return None
                if line is None:
                    return None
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
        self.p.stdin.write(json.dumps({"jsonrpc": "2.0", "method": "notifications/initialized"}, ensure_ascii=False) + "\n")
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


def t_multilingual_batch(m):
    # The harness sends visible names and values in the page's language, as a
    # structured MCP array. Each step resolves after the preceding step changes
    # which controls are visible, and every result carries the page delta.
    tools = m._rpc("tools/list", {})
    act = next((t for t in (tools or {}).get("result", {}).get("tools", [])
                if t.get("name") == "browser_act"), None)
    if not act or act.get("inputSchema", {}).get("properties", {}).get("steps", {}).get("type") != "array":
        return False, "browser_act should advertise structured step-array input"

    m.call("browser_navigate", {"url": f"{BASE}/multilingual.html"})
    steps = [
        {"action": "fill", "target": "お名前", "value": "山田花子 🏠"},
        {"action": "fill", "target": "住所", "value": "東京都渋谷区"},
        {"action": "click", "target": "次へ"},
        {"action": "fill", "target": "確認コード", "value": "確認済み"},
        {"action": "click", "target": "注文を確定"},
    ]
    reply = m._rpc("tools/call", {"name": "browser_act", "arguments": {"steps": steps}})
    result = (reply or {}).get("result", {})
    state = result.get("structuredContent", {})
    if result.get("isError") or state.get("status") != "completed" or state.get("steps_completed") != len(steps):
        return False, f"batch did not complete: {state or result}"
    if not any(step.get("delta") for step in state.get("results", [])):
        return False, "batch results omitted per-step page deltas"
    observed = {
        (element.get("name"), element.get("value"))
        for step in state.get("results", [])
        for bucket in ("added", "changed")
        for element in step.get("delta", {}).get(bucket, [])
    }
    expected = {
        ("お名前", "山田花子 🏠"),
        ("住所", "東京都渋谷区"),
        ("確認コード", "確認済み"),
    }
    if not expected.issubset(observed):
        return False, f"per-step deltas omitted filled values: {expected - observed}"

    checked, err = m.call("browser_assert", {
        "condition": "window.__ordered === true && window.__order.name === '山田花子 🏠' && window.__order.address === '東京都渋谷区' && window.__order.confirmation === '確認済み'"
    })
    readback, read_err = m.call("browser_read", {"max_chars": 600})
    ok = not err and not read_err and "PASS" in checked and "ご注文を受け付けました" in readback
    return ok, "Japanese labels/values, five sequential actions, structured deltas and localized completion readback"


def t_batch_ambiguity(m):
    m.call("browser_navigate", {"url": f"{BASE}/ambiguous.html"})
    reply = m._rpc("tools/call", {"name": "browser_act", "arguments": {
        "steps": [{"action": "click", "target": "Submit"},
                  {"action": "click", "target": "Submit"}]
    }})
    result = (reply or {}).get("result", {})
    state = result.get("structuredContent", {})
    unchanged, err = m.call("browser_assert", {"condition": "window.__submitted === undefined"})
    ok = (not err and state.get("status") == "stopped" and
          state.get("steps_completed") == 0 and state.get("failed_step") == 1 and
          "PASS" in unchanged)
    return ok, "ambiguous batch target stops at step 1 without clicking"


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
    _, nav_err = m.call("browser_navigate", {"url": f"{BASE}/popup.html"})
    click, click_err = m.call("browser_click", {"target": "Open the second page"})
    title, title_err = m.call("browser_assert", {
        "condition": "document.title === 'openwebhands second page' && location.pathname.endsWith('/popup-target.html')"
    })
    ok = not nav_err and not click_err and not title_err and "followed a new tab" in click and "PASS" in title
    return ok, f"new-tab click={click!r}; destination check={title!r}"


def t_extract(m):
    m.call("browser_navigate", {"url": f"{BASE}/login.html"})
    m.call("browser_fill", {"target": "Email", "value": "zoe@example.com"})
    txt, _ = m.call("browser_extract", {"fields": '{"email":"#username","heading":"h1"}'})
    return ("zoe@example.com" in txt and "Sign in" in txt), "deterministic extract by CSS selector"


TASKS = [
    ("login", t_login),
    ("wizard (multi-step)", t_wizard),
    ("multilingual batch (Japanese)", t_multilingual_batch),
    ("batch ambiguity refused", t_batch_ambiguity),
    ("quiz (choose + submit)", t_quiz),
    ("ambiguous target refused", t_ambiguous_refused),
    ("act through inert paint", t_occlusion_inert),
    ("refuse a real cover", t_occlusion_real),
    ("survive a re-render", t_rerender_heal),
    ("extract by selector", t_extract),
    ("open a new tab", t_new_tab),
]


def main():
    m = MCP()
    try:
        m.init()
        only = os.environ.get("TASK_ONLY", "").strip().lower()
        tasks = [(name, fn) for name, fn in TASKS if not only or only in name.lower()]
        if not tasks:
            print(f"no task name contains TASK_ONLY={only!r}")
            return 2
        passed = 0
        print(f"openwebhands task-success suite — {len(tasks)} authored tasks against fixtures\n")
        for name, fn in tasks:
            try:
                ok, detail = fn(m)
            except Exception as e:
                ok, detail = False, f"error: {type(e).__name__}: {e}"
            passed += ok
            print(f"  [{'PASS' if ok else 'FAIL'}] {name:28s} {detail}")
        pct = 100 * passed / len(tasks)
        print(f"\n{passed}/{len(tasks)} tasks passed ({pct:.0f}%)")
        print("Authored deterministic flows — not a WebVoyager-style LLM benchmark.")
        return 0 if passed == len(tasks) else 1
    except Exception as e:
        print(f"could not start {BIN}: {e}")
        return 1
    finally:
        m.close()


if __name__ == "__main__":
    sys.exit(main())
