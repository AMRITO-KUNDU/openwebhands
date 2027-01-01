#!/usr/bin/env python3
"""Read-only, opt-in live perception sweep through OpenWebHands CLI.

Not an agent-task benchmark or a browser detection bypass test. Each row gets
one navigation plus at most two observations. Public sites may refuse access.
The original CLI responses are recorded; do not publish logs from private pages.
"""
import argparse
import concurrent.futures as cf
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import time

HERE = Path(__file__).resolve().parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument("--binary", required=True, type=Path)
p.add_argument("--out", required=True, type=Path)
p.add_argument("--manifest", type=Path, default=HERE / "complex-sites.tsv")
p.add_argument("--config", type=Path, help="Optional trusted local browser configuration")
p.add_argument("--workers", type=int, choices=range(1, 5), default=3)
a = p.parse_args()
binary = str(a.binary.resolve())
out = a.out.resolve()
out.mkdir(parents=True, exist_ok=True)
sites = [l.split("\t") for l in a.manifest.read_text().splitlines() if l.strip()]
if any(len(row)!=3 or not row[2].startswith(("http://","https://")) for row in sites):
    raise SystemExit("manifest requires category, name, public HTTP(S) URL")
signals = ("human verification", "verify you are human", "verify that you are human",
           "blocked by network security", "access denied", "do not support your session or client",
           "unusual traffic", "just a moment", "robot check", "request blocked")


def inspect(row):
    i, (category, name, url) = row
    root = out / f"{i:02d}"
    root.mkdir(exist_ok=True)
    calls = []
    with tempfile.TemporaryDirectory(prefix="owh-public-sweep-") as temp:
        env = dict(os.environ, OPENWEBHANDS_STATE_DIR=str(Path(temp)/"state"),
                   OPENWEBHANDS_USER_DATA_DIR=str(Path(temp)/"profile"),
                   OPENWEBHANDS_ALLOW_CODE="0")
        prefix = [binary]
        if a.config:
            prefix += ["--config", str(a.config.resolve())]

        def call(label, args, timeout):
            start = time.monotonic()
            def string(x):
                return x.decode(errors="replace") if isinstance(x,bytes) else (x or "")
            try:
                r = subprocess.run(prefix + args, env=env, capture_output=True, text=True, timeout=timeout)
                c = dict(args=args, exit=r.returncode, stdout=r.stdout, stderr=r.stderr)
            except subprocess.TimeoutExpired as e:
                c = dict(args=args, exit=124, stdout=string(e.stdout), stderr=string(e.stderr))
            c["elapsed_ms"] = round((time.monotonic()-start)*1000,1)
            calls.append(c)
            (root / (label+".txt")).write_text(c["stdout"]+"\n---stderr---\n"+c["stderr"])
            return c

        try:
            opened = call("open", ["--json", "open", url], 40)
            time.sleep(.8)
            snapshot = call("snapshot", ["snapshot", "-c"], 22)
            if opened["exit"]==0 and snapshot["exit"]==0 and (category=="diagnostic" or len(snapshot["stdout"].splitlines())<5):
                # Diagnostic pages may compute test results asynchronously; this
                # second read observes the result, not an access-control retry.
                time.sleep(3)
                snapshot = call("snapshot2", ["snapshot", "-c"], 22)
            try:
                data = json.loads(opened["stdout"]).get("data", {})
            except (ValueError, AttributeError):
                data = {}
            text = snapshot["stdout"]
            title = next((l.strip() for l in text.splitlines() if l.lstrip().startswith("- page")), data.get("title",""))
            status = data.get("observation",{}).get("http_status",data.get("status"))
            detected = [s for s in signals if s in text.lower()]
            if category=="diagnostic":
                verdict = "diagnostic output" if snapshot["exit"]==0 and len(text.splitlines())>=3 else "diagnostic unavailable"
            elif detected or status in (401,403,429):
                verdict = "access restriction observed"
            elif status and status>=400:
                verdict = "HTTP error observed"
            elif opened["exit"]==124 or snapshot["exit"]==124:
                verdict = "timeout"
            elif opened["exit"] or snapshot["exit"]:
                verdict = "tool/navigation failure"
            elif len(text.splitlines())<=3:
                verdict = "empty/insufficient"
            else:
                verdict = "text content returned (review)"
            result = dict(i=i,category=category,name=name,url=url,observed_url=data.get("url"),title=title,
                          status=status,refs=len(re.findall(r"\[ref=e\d+\]",text)),chars=len(text),
                          verdict=verdict,restriction_signals=detected,open_ms=opened["elapsed_ms"],
                          snapshot_ms=snapshot["elapsed_ms"])
            (root/"result.json").write_text(json.dumps(result,ensure_ascii=False,indent=2))
            print(json.dumps(result,ensure_ascii=False),flush=True)
            return result
        finally:
            call("close",["close","--all"],12)
            (root/"calls.json").write_text(json.dumps(calls,ensure_ascii=False))


with cf.ThreadPoolExecutor(max_workers=a.workers) as pool:
    results = list(pool.map(inspect,enumerate(sites,1)))
(out/"summary.json").write_text(json.dumps(results,ensure_ascii=False,indent=2))
