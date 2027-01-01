#!/usr/bin/env python3
"""Prove agent profile action+observation and explicit verification in real Chromium."""
from pathlib import Path
import importlib.util
import json
import os
import re
import subprocess
import sys
import tempfile
import time

HTML = """<!doctype html><title>Agent profile fixture</title><main>
<script>window.requestAnimationFrame = () => 0;</script>
<label>Search <input type="text" value="old"></label>
<article><h2>Alpha</h2><button onclick="document.querySelector('#cart').textContent='Alpha added'">Add</button></article>
<article><h2>Beta</h2><button onclick="window.hits=(window.hits||0)+1;document.querySelector('#cart').textContent='Beta added '+hits">Add</button></article>
<button onclick="setTimeout(()=>document.querySelector('#delayed').textContent='Search results ready',900)">Load results</button><output id="delayed"></output>
<output id="cart">Cart empty</output><p hidden>Invisible proof marker</p>
</main>"""

def main():
    exe = str(Path(sys.argv[1]).resolve())
    with tempfile.TemporaryDirectory(prefix="owh-agent-profile-") as tmp:
        root = Path(tmp)
        fixture = root / "fixture.html"
        fixture.write_text(HTML, encoding="utf-8")
        url = fixture.as_uri()
        env = dict(os.environ, OPENWEBHANDS_STATE_DIR=str(root / "state"),
                   OPENWEBHANDS_USER_DATA_DIR="", OPENWEBHANDS_ALLOW_CODE="0",
                   OPENWEBHANDS_HEADLESS="true")
        env.pop("OPENWEBHANDS_OBSERVE", None)
        env.setdefault("OPENWEBHANDS_ARGS", "no-sandbox disable-dev-shm-usage")

        def cli(*args):
            t=time.monotonic()
            p=subprocess.run([exe, "agent", "--session", "profile-test", "--json", *args],
                             env=env, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=40)
            print(json.dumps({"args":args,"seconds":round(time.monotonic()-t,3),"exit":p.returncode,"stdout":p.stdout,"stderr":p.stderr}))
            assert p.returncode==0,p.stderr
            return json.loads(p.stdout)["data"]
        try:
            opened=cli("open",url)
            tree=opened["snapshot_observation"]["tree"]
            ref=re.search(r'button "Add" \[ref=(e\d+)\] \[hint="in: Beta"\]',tree)
            assert ref, tree
            click=cli("click","@"+ref.group(1),"--expect-text","Beta added 1","--expect-url","fixture.html")
            assert click["verification"]["matched"] is True,click
            assert click["snapshot_observation"]["kind"]=="delta" and "Beta added 1" in json.dumps(click),click
            wrong=cli("click","@"+ref.group(1),"--expect-text","Never present")
            assert wrong["verification"]["matched"] is False,wrong
            assert "Beta added 2" in json.dumps(wrong),wrong
            value=cli("get","text","#cart")
            assert value["text"]=="Beta added 2",value
            hidden=cli("verify","--expect-text","Invisible proof marker")
            assert hidden["matched"] is False,hidden
            verified=cli("verify","--expect-text","Beta added 2")
            assert verified["matched"] is True,verified
            field=re.search(r'textbox "Search" \[ref=(e\d+)\]',tree)
            assert field,tree
            cli("fill","@"+field.group(1),"dongle")
            assert cli("get","value","@"+field.group(1))["value"]=="dongle"
            cli("fill","@"+field.group(1),"")
            assert cli("get","value","@"+field.group(1))["value"]==""
            filtered=cli("snapshot","--filter","Beta","--context","2")["snapshot"]
            assert "Beta" in filtered and "ref=" in filtered,filtered
            ready=cli("snapshot","--filter","Load results")["snapshot"]
            load=re.search(r'button "Load results" \[ref=(e\d+)\]',ready)
            assert load,ready
            focused=cli("click","@"+load.group(1),"--observe-filter","Search results ready","--observe-context","2","--observe-wait-ms","3000")["snapshot_observation"]
            assert focused["kind"]=="focused",focused
            delayed=focused["tree"]
            assert "Search results ready" in delayed,delayed
            print("PASS: agent CLI automatically observed; explicit verification did not replay mistaken click.")
        finally:
            cli("close")

        spec=importlib.util.spec_from_file_location("mcp_smoke",Path(__file__).with_name("mcp-smoke.py"))
        module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
        client=module.Client([exe,"agent"],extra_env=env)
        try:
            client.send_raw("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"agent-profile","version":"1"}})
            client.notify("notifications/initialized")
            names={t["name"] for t in client.send_raw("tools/list",{})["result"]["tools"]}
            assert names=={"run","snapshot","screenshot"},names
            def call(**args):
                t=time.monotonic()
                reply=client.call_raw("run",args)
                print(json.dumps({"args":args,"seconds":round(time.monotonic()-t,3),"reply":reply}))
                result=reply.get("result",{})
                assert not reply.get("error") and not result.get("isError"),reply
                return result["content"]
            opened=call(op="goto",url=url)
            assert len(opened)==2,opened
            filtered=client.call_raw("snapshot",{"filter":"Beta","context":2})
            assert "Beta" in filtered["result"]["content"][0]["text"],filtered
            refs=re.findall(r'^\s*\[([0-9]+-[0-9]+)\] button: Add\b',opened[1]["text"],re.M)
            assert len(refs)==2,opened
            result=call(op="click",id=refs[1],expect={"text":"Beta added 1"})
            assert len(result)==3 and '"matched":true' in result[1]["text"] and "Beta added 1" in result[2]["text"],result
            read=call(op="verify",expect={"text":"Beta added 1"})
            assert json.loads(read[0]["text"])["matched"] is True,read
            ready=client.call_raw("snapshot",{"filter":"Load results"})
            loader=re.search(r'\[([0-9]+-[0-9]+)\] button: Load results',ready["result"]["content"][0]["text"])
            assert loader,ready
            delayed=call(op="click",id=loader.group(1),observe_filter="Search results ready",observe_context=2,observe_wait_ms=3000)
            assert "Search results ready" in delayed[-1]["text"],delayed
            print("PASS: MCP agent profile uses two calls, verified condition receipt, still three tools.")
        finally:
            client.close()

if __name__ == "__main__":
    main()
