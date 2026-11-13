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
the framework's own repeatable success rate on authored browser flows: log in,
fill a multi-step form, refuse and recover from ambiguity, survive a re-render,
verify a redacted run record, and more. It reports verified completion and recovery
separately; every attempt uses local fixtures, not a live website.

    python3 scripts/task-success.py            # 3 repeats; serves fixtures/ locally
    WORKFLOW_REPEATS=1 TASK_ONLY=login python3 scripts/task-success.py
    WORKFLOW_RESULTS_JSON=/tmp/results.json python3 scripts/task-success.py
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
        # tabs and extraction tools outside the default core-tool profile.
        env["OPENWEBHANDS_TOOLS"] = "all"
        self.p = subprocess.Popen([BIN], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                  stderr=subprocess.DEVNULL, text=True, encoding="utf-8", bufsize=1, env=env)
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

    def call(self, tool, args=None, allow_error=False):
        """Return text and error status; fail a workflow on unexpected tool errors."""
        r = self._rpc("tools/call", {"name": tool, "arguments": args or {}})
        if not r or "result" not in r:
            if allow_error:
                return "", True
            raise RuntimeError(f"{tool} returned no MCP result")
        res = r["result"]
        txt = "\n".join(c.get("text", "") for c in res.get("content", []) if c.get("type") == "text")
        is_error = bool(res.get("isError"))
        if is_error and not allow_error:
            raise RuntimeError(f"{tool} failed: {txt[:240]}")
        return txt, is_error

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
    txt, err = m.call("browser_click", {"target": "Submit"}, allow_error=True)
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
    txt, err = m.call("browser_click", {"target": "Blocked"}, allow_error=True)
    txt2, _ = m.call("browser_assert", {"condition": "window.__blockedClicked === undefined"})
    refused = err or "cover" in txt.lower() or "block" in txt.lower() or "refus" in txt.lower()
    return (refused and "PASS" in txt2), "refuse a button under a real cover"


def t_rerender_heal(m):
    m.call("browser_navigate", {"url": f"{BASE}/rerender.html"})
    found, _ = m.call("browser_find", {"query": "Continue"})
    ref = found.split("]", 1)[0].strip().lstrip("[") if "]" in found else ""
    if not ref:
        return False, "could not capture the pre-render Continue handle"
    m.call("browser_click", {"target": "Shuffle"})
    clicked, click_err = m.call("browser_click", {"handle": ref})
    txt, _ = m.call("browser_assert", {"condition": "window.__continued === true"})
    recovered = "re-found" in clicked.lower()
    return (not click_err and recovered and "PASS" in txt), "stale handle is re-found after re-render and page state is verified"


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


def t_batch_recovery(m):
    m.call("browser_navigate", {"url": f"{BASE}/ambiguous.html"})
    refused = m._rpc("tools/call", {"name": "browser_act", "arguments": {
        "steps": [{"action": "click", "target": "Submit"}]
    }})
    result = (refused or {}).get("result", {})
    state = result.get("structuredContent", {})
    unchanged, _ = m.call("browser_assert", {"condition": "window.__submitted === undefined"})
    if result.get("isError") or state.get("status") != "stopped" or state.get("steps_completed") != 0:
        return False, "ambiguous action was not safely stopped before recovery"
    objects, _ = m.call("browser_objects", {"targets_only": True})
    page = json.loads(objects)
    target = next((node for node in page.get("nodes", [])
                   if node.get("role") == "button" and node.get("name") == "Submit"
                   and "Newsletter" in node.get("attrs", {}).get("context", "")), None)
    if not target or not target.get("handle"):
        return False, "could not identify the newsletter Submit by its form context"
    clicked, click_err = m.call("browser_click", {"handle": target["handle"]})
    verified, _ = m.call("browser_assert", {"condition": "window.__submitted === 'newsletter'"})
    ok = "PASS" in unchanged and not click_err and "PASS" in verified
    return ok, "ambiguity refused, caller chose Newsletter by context, and final page state was verified"


def t_run_record(m):
    m.call("browser_navigate", {"url": f"{BASE}/login.html"})
    email = "run-record-email-sentinel@example.test"
    password = "run-record-password-sentinel"
    condition = "window.__loggedIn === true && document.title !== 'run-record-condition-sentinel'"
    reply = m._rpc("tools/call", {"name": "browser_run_record", "arguments": {
        "steps": [
            {"action": "fill", "target": "Email", "value": email},
            {"action": "fill", "target": "Password", "value": password},
            {"action": "click", "target": "Sign in"},
        ],
        "condition": condition,
    }})
    result = (reply or {}).get("result", {})
    record = result.get("structuredContent", {})
    body = json.dumps(record, ensure_ascii=False)
    if result.get("isError"):
        return False, "run-record tool returned an MCP error"
    if any(secret in body for secret in (email, password, "run-record-condition-sentinel")):
        return False, "run record exposed an action value or assertion source"
    changed = record.get("diff", {}).get("changed", [])
    ok = (
        record.get("version") == 1 and record.get("status") == "PASS"
        and record.get("check", {}).get("status") == "PASS"
        and len(record.get("actions", [])) == 3
        and len(record.get("action_results", [])) == 3
        and record.get("before", {}).get("url", "").endswith("/login.html")
        and bool(record.get("after", {}).get("targets"))
        and any("value_changed" in change.get("fields", []) for change in changed)
        and len(record.get("digest_sha256", "")) == 64
    )
    return ok, "versioned before/action/after diff/check record, redaction, and digest verified"


TASKS = [
    ("login", t_login),
    ("wizard (multi-step)", t_wizard),
    ("multilingual batch (Japanese)", t_multilingual_batch),
    ("batch ambiguity refused", t_batch_ambiguity),
    ("ambiguity then explicit recovery", t_batch_recovery),
    ("quiz (choose + submit)", t_quiz),
    ("ambiguous target refused", t_ambiguous_refused),
    ("act through inert paint", t_occlusion_inert),
    ("refuse a real cover", t_occlusion_real),
    ("survive a re-render", t_rerender_heal),
    ("extract by selector", t_extract),
    ("verifiable run record", t_run_record),
    ("open a new tab", t_new_tab),
]

RECOVERY_TASKS = {"ambiguity then explicit recovery", "survive a re-render"}


def main():
    try:
        repeats = int(os.environ.get("WORKFLOW_REPEATS", "3"))
    except ValueError:
        print("WORKFLOW_REPEATS must be an integer between 1 and 20")
        return 2
    if repeats < 1 or repeats > 20:
        print("WORKFLOW_REPEATS must be between 1 and 20")
        return 2
    only = os.environ.get("TASK_ONLY", "").strip().lower()
    tasks = [(name, fn) for name, fn in TASKS if not only or only in name.lower()]
    if not tasks:
        print(f"no task name contains TASK_ONLY={only!r}")
        return 2

    attempts = []
    print(f"openwebhands workflow suite — {len(tasks)} authored tasks × {repeats} repeats against local fixtures")
    print("Each repeat starts a new MCP process/tab; tasks share that tab within the repeat. Browser-profile cookies are not isolated by this harness.\n")
    try:
        for repeat in range(1, repeats + 1):
            m = MCP()
            try:
                m.init()
                print(f"Repeat {repeat}/{repeats}")
                for name, fn in tasks:
                    started = time.monotonic()
                    try:
                        ok, detail = fn(m)
                    except Exception as e:
                        ok, detail = False, f"error: {type(e).__name__}: {e}"
                    elapsed = time.monotonic() - started
                    recovery = name in RECOVERY_TASKS
                    attempts.append({
                        "task": name,
                        "repeat": repeat,
                        "verified_completion": bool(ok),
                        "elapsed_seconds": round(elapsed, 3),
                        "recovery_attempt": recovery,
                        "recovery_succeeded": bool(ok) if recovery else None,
                        "failure_class": None if ok else "workflow_or_verification_failure",
                        "detail": detail,
                    })
                    print(f"  [{'PASS' if ok else 'FAIL'}] {name:34s} {elapsed:6.2f}s  {detail}")
            finally:
                m.close()

        completed = sum(1 for row in attempts if row["verified_completion"])
        recovery_rows = [row for row in attempts if row["recovery_attempt"]]
        recovery_passed = sum(1 for row in recovery_rows if row["recovery_succeeded"])
        summary = {
            "repeats": repeats,
            "tasks_per_repeat": len(tasks),
            "attempted": len(attempts),
            "verified_completed": completed,
            "completion_rate": completed / len(attempts) if attempts else 0,
            "recovery_attempts": len(recovery_rows),
            "recovery_succeeded": recovery_passed,
            "recovery_rate": recovery_passed / len(recovery_rows) if recovery_rows else None,
            "environment": "local fixture pages; new MCP process/tab per repeat; tasks share a tab within a repeat; browser-profile cookies are not isolated",
        }
        print(f"\nVerified completion: {completed}/{len(attempts)} ({100 * summary['completion_rate']:.0f}%)")
        if recovery_rows:
            print(f"Recovery workflows: {recovery_passed}/{len(recovery_rows)} ({100 * summary['recovery_rate']:.0f}%)")
        print("Authored deterministic browser flows — not a live-site or WebVoyager-style LLM benchmark.")
        output = {"summary": summary, "attempts": attempts}
        rendered = json.dumps(output, ensure_ascii=False, indent=2)
        results_path = os.environ.get("WORKFLOW_RESULTS_JSON", "").strip()
        if results_path:
            parent = os.path.dirname(os.path.abspath(results_path))
            os.makedirs(parent, exist_ok=True)
            with open(results_path, "w", encoding="utf-8") as f:
                f.write(rendered + "\n")
            print(f"Machine-readable results: {results_path}")
        print("\nRESULTS_JSON=" + json.dumps(output, ensure_ascii=False, separators=(",", ":")))
        return 0 if completed == len(attempts) else 1
    except Exception as e:
        print(f"could not start {BIN}: {e}")
        return 1


if __name__ == "__main__":
    sys.exit(main())
