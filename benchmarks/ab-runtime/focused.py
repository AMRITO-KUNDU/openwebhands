#!/usr/bin/env python3
"""Reproducible delayed shopping task: native CLI and optional MCP workflows.

Every invocation and reply is logged. A local HTTP fixture independently records
which buttons actually received a click. No model inference, public sites, or
browser bypasses are used. Compare named workflows, not overall engine speed.
"""
import argparse
import hashlib
import http.server
import json
import os
from pathlib import Path
import platform
import queue
import re
import shlex
import statistics
import subprocess
import tempfile
import threading
import time
from urllib.parse import urlparse

TARGET = "Target dongle"
RECEIPT = "Opened " + TARGET
FIXTURE = """<!doctype html><meta charset=utf-8><title>Delayed shopping results</title>
<main><h1>Search results</h1><ul id="results"></ul><output id="receipt" role="status"></output></main>
<script>
const run=location.pathname.split("/").pop();
const mark=(event,data)=>fetch("/record/"+run,{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({event,...data})});
mark("environment",{width:innerWidth,height:innerHeight,dpr:devicePixelRatio,ua:navigator.userAgent});
setTimeout(()=>{for(let i=0;i<120;i++){
  const name=i===67?"Target dongle":"Item "+i;
  const item=document.createElement("li"), title=document.createElement("h2");
  title.textContent=name;item.append(title);
  const detail=document.createElement("p");
  detail.textContent=i===67?"4.3 stars | 1799 rupees":"3.9 stars | "+(999+i)+" rupees";
  item.append(detail);
  const button=document.createElement("button");button.textContent="Inspect "+name;
  button.addEventListener("click",()=>{
    mark("click",{name,index:i,receipt:"Opened "+name}).then(response=>{
      if(response.ok) document.querySelector("#receipt").textContent="Opened "+name;
    });
  });
  item.append(button);document.querySelector("#results").append(item);
}},1400);
</script>"""


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--owh", required=True, type=Path)
    ap.add_argument("--ab", type=Path, help="agent-browser 0.45.1 executable")
    ap.add_argument("--playwright-mcp", type=Path, help="Pinned @playwright/mcp 0.0.88 cli.js")
    ap.add_argument("--chrome", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--repeat", type=int, default=3)
    ap.add_argument("--no-sandbox", action="store_true", help="Opt-in only for a restricted test host")
    ap.add_argument("--require-pass", action="store_true")
    a = ap.parse_args()
    if not 1 <= a.repeat <= 20:
        ap.error("--repeat must be 1..20")
    out = a.out.resolve()
    out.mkdir(parents=True, exist_ok=False)
    raw = out / "raw"
    raw.mkdir()
    (out / "fixture.html").write_text(FIXTURE, encoding="utf-8")

    events = {}
    lock = threading.Lock()

    class Fixture(http.server.BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_GET(self):
            if not urlparse(self.path).path.startswith("/fixture/"):
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Type", "text/html; charset=utf-8")
            self.end_headers()
            self.wfile.write(FIXTURE.encode())

        def do_POST(self):
            path = urlparse(self.path).path
            if not path.startswith("/record/"):
                self.send_error(404)
                return
            n = int(self.headers.get("Content-Length", 0))
            if n > 16384:
                self.send_error(413)
                return
            event = json.loads(self.rfile.read(n))
            with lock:
                events.setdefault(path.rsplit("/", 1)[1], []).append(event)
            self.send_response(204)
            self.end_headers()

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Fixture)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    base = f"http://127.0.0.1:{server.server_port}/fixture/"
    commands = []
    trials = []
    switches = ["--disable-dev-shm-usage", "--window-size=1280,800"]
    if a.no_sandbox:
        switches.append("--no-sandbox")

    def log(mode, run, name, request, reply, stderr, rc, ms, phase="task"):
        i = len(commands)
        (raw / f"{i:04d}.stdout").write_bytes(reply)
        (raw / f"{i:04d}.stderr").write_bytes(stderr)
        row = dict(id=i, mode=mode, run=run, name=name, phase=phase,
                   request=request, exit=rc, elapsed_ms=round(ms, 3),
                   stdout_bytes=len(reply), stderr_bytes=len(stderr))
        commands.append(row)
        with (out / "commands.jsonl").open("a", encoding="utf-8") as f:
            f.write(json.dumps(row) + "\n")
        print(mode, run, name, rc, round(ms), flush=True)
        return reply.decode("utf-8", "replace"), rc

    def exec_cli(mode, run, name, argv, env, home, phase="task"):
        start = time.perf_counter()
        try:
            p = subprocess.run(argv, cwd=home, env=env, capture_output=True, timeout=45)
            reply, stderr, rc = p.stdout, p.stderr, p.returncode
        except subprocess.TimeoutExpired as ex:
            reply, stderr, rc = ex.stdout or b"", ex.stderr or b"", "timeout"
        except OSError as ex:
            reply, stderr, rc = b"", str(ex).encode(), "spawn-error"
        text, rc = log(mode, run, name, argv, reply, stderr, rc,
                       (time.perf_counter() - start) * 1000, phase)
        if rc != 0:
            raise RuntimeError(f"{name}: {rc}: {(text + stderr.decode(errors='replace'))[:500]}")
        return text

    def details(text):
        # Derive the target reference from the returned control, never from a
        # guessed ordinal or a CSS selector from the fixture source.
        m = re.search(r'(?im)^\s*[-*]?\s*button\s+"?Inspect Target dongle"?\s+\[ref=(e\d+)\]', text)
        if not m:
            raise ValueError("target action reference not observed")
        if "4.3 stars" not in text or "1799 rupees" not in text:
            raise ValueError("target price/rating evidence not observed")
        return "@" + m.group(1)

    def json_tree(text, observation=False):
        obj = json.loads(text)
        if not obj.get("success"):
            raise RuntimeError(f"tool reported failure: {obj}")
        d = obj["data"]
        if observation:
            return d["snapshot_observation"]["tree"], d
        return d["snapshot"], d

    def execute(mode, run, home, env):
        url = base + run
        session = ["--session", run]
        binary = str((a.ab if mode.startswith("ab-") else a.owh).resolve())

        def call(name, argv, phase="task"):
            prefix = [binary] + (["agent"] if mode == "owh-focused" else []) + session
            if mode.startswith("owh-"):
                prefix.append("--json")
            additions = []
            if mode.startswith("ab-") and name == "open":
                additions = ["--args", "\n".join(switches)]
            return exec_cli(mode, run, name, prefix + additions + argv, env, home, phase)

        observation = ""
        tool_start = time.perf_counter()
        try:
            if mode == "owh-focused":
                output = call("open+focus", ["open", url, "--observe-filter", TARGET,
                              "--observe-context", "12", "--observe-wait-ms", "10000"])
                observation, _ = json_tree(output, observation=True)
                ref = details(observation)
                receipt_text, d = json_tree(call("click+verify", ["click", ref,
                    "--expect-text", RECEIPT, "--observe-filter", RECEIPT,
                    "--observe-context", "0", "--observe-wait-ms", "10000"]), observation=True)
                proof = d.get("verification", {}).get("matched") is True and RECEIPT in receipt_text
            elif mode == "owh-full":
                call("open", ["open", url])
                call("wait", ["wait", "--text", TARGET, "--timeout", "10000"])
                observation, _ = json_tree(call("snapshot", ["snapshot"]))
                ref = details(observation)
                call("click", ["click", ref])
                call("wait receipt", ["wait", "--text", RECEIPT, "--timeout", "10000"])
                receipt_text, _ = json_tree(call("snapshot receipt", ["snapshot"]))
                proof = RECEIPT in receipt_text
            elif mode == "ab-full":
                call("open", ["open", url])
                call("wait", ["wait", "--text", TARGET])
                observation = call("snapshot", ["snapshot"])
                ref = details(observation)
                call("click", ["click", ref])
                call("wait receipt", ["wait", "--text", RECEIPT])
                receipt_text = call("snapshot receipt", ["snapshot"])
                proof = RECEIPT in receipt_text
            elif mode == "ab-batch":
                # Native batching removes model-facing round trips, while the
                # internal actions are still explicit and reviewable.
                observation = call("open", ["batch", shlex.join(["open", url]),
                    'wait --text "Target dongle"', "snapshot"])
                ref = details(observation)
                receipt_text = call("click+verify", ["batch", "click " + ref,
                    'wait --text "Opened Target dongle"', "snapshot"])
                proof = RECEIPT in receipt_text
            else:
                raise AssertionError(mode)
            return observation, receipt_text, proof, (time.perf_counter() - tool_start) * 1000
        finally:
            try:
                call("close", ["close"], "cleanup")
            except RuntimeError:
                pass

    class MCP:
        def __init__(self, mode, run, env, home):
            self.mode, self.run, self.seq = mode, run, 0
            self.replies = queue.Queue()
            self.stderr = open(raw / (run + "-server.stderr"), "wb")
            argv = ["node", str(a.playwright_mcp.resolve()), "--headless", "--isolated",
                    "--executable-path", str(a.chrome.resolve()), "--viewport-size", "1280x800"]
            if a.no_sandbox:
                argv.append("--no-sandbox")
            start = time.perf_counter()
            self.proc = subprocess.Popen(argv, env=env, cwd=home, stdin=subprocess.PIPE,
                                        stdout=subprocess.PIPE, stderr=self.stderr)
            log(mode,run,"launch MCP server",argv,b"",b"",0,(time.perf_counter()-start)*1000,"setup")
            threading.Thread(target=self.read, daemon=True).start()
            try:
                self.rpc("initialize", {"protocolVersion": "2025-06-18",
                         "capabilities": {}, "clientInfo": {"name": "owh-bench", "version": "1"}},
                         "setup")
                notification={"jsonrpc":"2.0", "method":"notifications/initialized"}
                self.send(notification)
                log(mode,run,"notifications/initialized",notification,b"",b"",0,0,"setup")
                self.rpc("tools/list", {}, "setup")
            except Exception:
                self.proc.terminate();self.proc.wait(timeout=5);self.stderr.close()
                raise
            self.setup_ms = (time.perf_counter() - start) * 1000

        def read(self):
            for line in self.proc.stdout:
                try:
                    self.replies.put((json.loads(line), line))
                except ValueError:
                    self.replies.put(({}, line))
            self.replies.put(({}, b""))

        def send(self, payload):
            self.proc.stdin.write((json.dumps(payload) + "\n").encode())
            self.proc.stdin.flush()

        def rpc(self, method, params, phase="task"):
            start = time.perf_counter()
            self.seq += 1
            payload = {"jsonrpc":"2.0", "id":self.seq, "method":method, "params":params}
            self.send(payload)
            deadline = start + 45
            while time.perf_counter() < deadline:
                try:
                    response, line = self.replies.get(timeout=max(.01, deadline - time.perf_counter()))
                except queue.Empty:
                    break
                if not line:
                    break
                if response.get("id") != self.seq:
                    continue
                result = response.get("result", {})
                failure = bool(response.get("error")) or result.get("isError") is True
                log(self.mode, self.run, params.get("name", method), payload, line, b"",
                    1 if failure else 0, (time.perf_counter()-start)*1000, phase)
                if failure:
                    raise RuntimeError(str(response)[:700])
                return result
            log(self.mode, self.run, params.get("name", method), payload, b"", b"",
                "timeout", (time.perf_counter()-start)*1000, phase)
            raise RuntimeError(f"MCP {method} failed to return")

        def call(self, name, args, phase="task"):
            result = self.rpc("tools/call", {"name":name, "arguments":args}, phase)
            return "\n".join(x.get("text","") for x in result.get("content",[]) if x.get("type")=="text")

        def close(self):
            try:
                self.call("browser_close", {}, "cleanup")
            except Exception:
                pass
            self.proc.terminate()
            try:
                self.proc.wait(timeout=5)
            except subprocess.TimeoutExpired:
                self.proc.kill()
                self.proc.wait()
            self.stderr.close()

    def execute_mcp(mode, run, home, env):
        client = MCP(mode, run, env, home)
        try:
            start = time.perf_counter()
            observation = client.call("browser_navigate", {"url":base + run})
            if not re.search(r'Inspect Target dongle.*\[ref=e\d+\]', observation):
                observation = client.call("browser_wait_for", {"text":TARGET,"time":10})
            if mode=="playwright-mcp-find":
                observation = client.call("browser_find", {"text":TARGET,"maxResults":10})
                if "4.3 stars" not in observation or "1799 rupees" not in observation:
                    # The full snapshot is a legitimate fallback if find did not
                    # expose the contextual evidence required for this task.
                    observation = client.call("browser_snapshot", {})
            elif not re.search(r'Inspect Target dongle.*\[ref=e\d+\]', observation):
                observation = client.call("browser_snapshot", {})
            ref = details(observation)[1:]
            receipt_text = client.call("browser_click", {"element":"Inspect Target dongle", "target":ref})
            if RECEIPT not in receipt_text:
                receipt_text = client.call("browser_wait_for", {"text":RECEIPT,"time":10})
            if RECEIPT not in receipt_text:
                receipt_text = client.call("browser_snapshot", {})
            return observation, receipt_text, RECEIPT in receipt_text, (time.perf_counter()-start)*1000
        finally:
            client.close()

    def sha(p):
        return hashlib.sha256(p.read_bytes()).hexdigest()

    metadata = {
        "platform": platform.platform(), "python": platform.python_version(),
        "chrome_path": str(a.chrome.resolve()), "chrome_version": subprocess.run(
            [str(a.chrome.resolve()), "--version"], capture_output=True, text=True).stdout.strip(),
        "chrome_sha256": sha(a.chrome), "fixture_sha256": hashlib.sha256(FIXTURE.encode()).hexdigest(),
        "owh_path": str(a.owh.resolve()), "owh_sha256": sha(a.owh),
        "switches": switches, "repeat": a.repeat,
        "note": "Native commands vs MCP calls; compare only selected workflows, not universal speed."
    }
    metadata["owh_version"] = subprocess.run([str(a.owh.resolve()), "--version"], capture_output=True,text=True).stdout.strip()
    if a.ab:
        metadata["ab_sha256"] = sha(a.ab)
        metadata["ab_version"] = subprocess.run([str(a.ab.resolve()), "--version"],capture_output=True,text=True).stdout.strip()
        if "0.45.1" not in metadata["ab_version"]:
            raise SystemExit("This recipe pins agent-browser 0.45.1")
    if a.playwright_mcp:
        package = a.playwright_mcp.resolve().parent / "package.json"
        metadata["playwright_mcp_version"] = json.loads(package.read_text())["version"]
        metadata["playwright_mcp_sha256"] = sha(a.playwright_mcp)
        if metadata["playwright_mcp_version"] != "0.0.88":
            raise SystemExit("This recipe pins @playwright/mcp 0.0.88")
    (out/"environment.json").write_text(json.dumps(metadata,indent=2)+"\n")

    modes = ["owh-full", "owh-focused"]
    if a.ab:
        modes += ["ab-full", "ab-batch"]
    if a.playwright_mcp:
        modes += ["playwright-mcp-full", "playwright-mcp-find"]
    try:
        for i in range(a.repeat):
            # Rotate order on each repeat; every run has a fresh home/session.
            for mode in modes[i % len(modes):] + modes[:i % len(modes)]:
                run = f"{mode}-{i+1}"
                rec = dict(mode=mode, run=run)
                start_id = len(commands)
                with tempfile.TemporaryDirectory(prefix="owhb-") as tmp:
                    home = Path(tmp)
                    env = {k:v for k,v in os.environ.items()
                           if not(k.upper().endswith("_PROXY") or k.startswith(("OPENWEBHANDS_", "AGENT_BROWSER_")))}
                    env.update(HOME=str(home), XDG_RUNTIME_DIR=str(home), NO_PROXY="localhost,127.0.0.1",
                               AGENT_BROWSER_SOCKET_DIR=str(home), AGENT_BROWSER_NO_VERSION_CHECK="1",
                               AGENT_BROWSER_EXECUTABLE_PATH=str(a.chrome.resolve()), AGENT_BROWSER_DEFAULT_TIMEOUT="10000",
                               OPENWEBHANDS_STATE_DIR=str(home/"state"),OPENWEBHANDS_USER_DATA_DIR=str(home/"profile"),
                               OPENWEBHANDS_EXECUTABLE_PATH=str(a.chrome.resolve()),
                               OPENWEBHANDS_HEADLESS="true", OPENWEBHANDS_ARGS=" ".join(s[2:] for s in switches),
                               OPENWEBHANDS_ALLOW_CODE="0")
                    try:
                        run_func = execute_mcp if mode.startswith("playwright-mcp") else execute
                        observation, receipt_text, proof, elapsed = run_func(mode, run, home, env)
                        (raw/(run+"-target.txt")).write_text(observation,encoding="utf-8")
                        (raw/(run+"-receipt.txt")).write_text(receipt_text,encoding="utf-8")
                        rec.update(task_wall_ms=round(elapsed,3), target_observation_lines=len(observation.splitlines()),
                                   target_observation_bytes=len(observation.encode()), tool_receipt_verified=proof)
                    except Exception as exc:
                        rec["error"] = str(exc)
                with lock:
                    rec["events"] = events.get(run,[])[:]
                clicks = [x for x in rec["events"] if x["event"]=="click"]
                rec["clicks"] = clicks
                rec["success"] = (rec.get("tool_receipt_verified") is True and len(clicks)==1
                                  and clicks[0]["name"]==TARGET and clicks[0]["index"]==67
                                  and clicks[0]["receipt"]==RECEIPT)
                task_commands = [c for c in commands[start_id:] if c["phase"]=="task"]
                rec["task_calls"] = len(task_commands)
                rec["task_tool_ms"] = round(sum(c["elapsed_ms"] for c in task_commands),3)
                rec["task_stdout_bytes"] = sum(c["stdout_bytes"] for c in task_commands)
                rec["screenshots"] = 0
                rec["setup_tool_ms"] = round(sum(c["elapsed_ms"] for c in commands[start_id:] if c["phase"]=="setup"),3)
                rec["status"] = ("pass" if rec["success"] else
                                 "blocked" if "Failed to bind socket" in rec.get("error","") else "fail")
                trials.append(rec)
                (out/"trials.json").write_text(json.dumps(trials,indent=2)+"\n")
        summary = {}
        for mode in modes:
            rows = [r for r in trials if r["mode"]==mode]
            passed = [r for r in rows if r["success"]]
            summary[mode] = dict(attempts=len(rows),passed=len(passed),
                failures=sum(r["status"]=="fail" for r in rows),blocked=sum(r["status"]=="blocked" for r in rows),
                **{key+"_median": statistics.median(r[key] for r in passed) if passed else None
                   for key in ["task_calls","task_tool_ms","task_wall_ms","task_stdout_bytes","setup_tool_ms",
                               "target_observation_lines","target_observation_bytes"]})
        (out/"summary.json").write_text(json.dumps(summary,indent=2)+"\n")
        print(json.dumps(summary,indent=2))
        if a.require_pass and not all(r["success"] for r in trials):
            raise SystemExit(1)
    finally:
        server.shutdown()


if __name__ == "__main__":
    main()
