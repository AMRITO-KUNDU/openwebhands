#!/usr/bin/env python3
"""Verify CLI and MCP action-plus-observation on the same real browser fixture."""
from pathlib import Path
import importlib.util
import json
import os
import re
import subprocess
import sys
import tempfile
import time

HTML = """<!doctype html><title>Observe fixture</title><main>
<article><h2>Alpha</h2><button onclick="document.getElementById('cart').textContent='Alpha added'">Add</button></article>
<article><h2>Beta</h2><button onclick="document.getElementById('cart').textContent='Beta added'">Add</button></article>
<output id="cart">Cart empty</output><p>Receipt remains visible.</p>
</main>"""

def run():
    exe = str(Path(sys.argv[1]).resolve())
    with tempfile.TemporaryDirectory(prefix="owh-observe-") as tmp:
        root=Path(tmp)
        fixture=root/"fixture.html"
        fixture.write_text(HTML,encoding="utf-8")
        url=fixture.as_uri()
        env=dict(os.environ,OPENWEBHANDS_STATE_DIR=str(root/"state"),OPENWEBHANDS_USER_DATA_DIR="",OPENWEBHANDS_ALLOW_CODE="0",OPENWEBHANDS_HEADLESS="true")
        env.setdefault("OPENWEBHANDS_ARGS","no-sandbox disable-dev-shm-usage")
        def cli(*args):
            t=time.monotonic()
            p=subprocess.run([exe,"--session","observe-test",*args],env=env,capture_output=True,text=True,encoding="utf8",errors="replace",timeout=30)
            print(json.dumps({"args":args,"exit":p.returncode,"seconds":round(time.monotonic()-t,3),"stdout":p.stdout,"stderr":p.stderr},ensure_ascii=False))
            assert p.returncode==0,p.stderr
            return p.stdout
        try:
            first=json.loads(cli("--json","open",url,"--observe"))["data"]["snapshot_observation"]
            assert first["kind"]=="full",first
            beta=re.search(r'button "Add" \[ref=(e\d+)\] \[hint="in: Beta"\]',first["tree"])
            assert beta,first
            next=json.loads(cli("--json","click","@"+beta.group(1),"--observe"))["data"]["snapshot_observation"]
            assert next["kind"]=="delta" and "Beta added" in json.dumps(next),next
            print("PASS: CLI two-command workflow, exact Beta result in delta.")
        finally:
            cli("close")
        spec=importlib.util.spec_from_file_location("mcp_smoke",Path(__file__).with_name("mcp-smoke.py"))
        module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
        client=module.Client([exe,"mcp"],extra_env=env)
        try:
            client.send_raw("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"observe-smoke","version":"1"}})
            client.notify("notifications/initialized")
            names={t["name"] for t in client.send_raw("tools/list",{})["result"]["tools"]}
            assert names=={"run","snapshot","screenshot"},names
            def call(**args):
                t=time.monotonic()
                reply=client.call_raw("run",args)
                print(json.dumps({"args":args,"seconds":round(time.monotonic()-t,3),"output":reply},ensure_ascii=False))
                result=reply.get("result",{})
                assert not reply.get("error") and not result.get("isError"),reply
                return result["content"]
            opened=call(op="goto",url=url,observe=True)
            assert len(opened)==2,opened
            refs=re.findall(r'^\s*\[([0-9]+-[0-9]+)\] button: Add\b',opened[1]["text"],re.M)
            assert len(refs)==2,opened
            clicked=call(op="click",id=refs[1],observe=True)
            assert len(clicked)==2 and "Beta added" in clicked[1]["text"],clicked
            assert "Page changes" in clicked[1]["text"],clicked
            print("PASS: MCP two-call workflow, three tools unchanged.")
        finally:
            client.close()
if __name__=="__main__":
    run()
