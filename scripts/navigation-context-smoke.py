#!/usr/bin/env python3
"""Navigation quality gate: compare actual retained facts and verified actions."""
import importlib.util, json, os, pathlib, re, subprocess, sys, tempfile, time
exe = str(pathlib.Path(sys.argv[1]).resolve())
# Long passive text precedes a target item. Important details and controls sit
# beyond the old context radius, including a nested purchase form.
noise = "".join(f"<p>Earlier item {i}: {('ordinary detail ' * 20)}.</p>" for i in range(60))
details = "".join(f"<p>Specification {i}: useful product detail.</p>" for i in range(24))
html = f"""<!doctype html><title>Navigation quality fixture</title>
<div role="status">Inventory updated</div><main>{noise}
<ul><li><h2>Previous product</h2><button>Inspect previous</button></li>
<li><h2>Target dongle</h2>{details}<p>Price 1799 rupees</p>
<p>In stock</p><form aria-label="Delivery options">
<label>Colour <select><option>Black</option><option>White</option></select></label>
<button type="button" onclick="document.querySelector('#receipt').textContent='Target inspected'">Inspect item</button></form></li>
<li><h2>Next product</h2><button>Inspect next</button></li></ul>
<output id="receipt"></output></main>"""
with tempfile.TemporaryDirectory(prefix="owh-navigation-context-") as tmp:
 root=pathlib.Path(tmp); page=root/"fixture.html";page.write_text(html,encoding="utf8")
 env=dict(os.environ,OPENWEBHANDS_STATE_DIR=str(root/"state"),OPENWEBHANDS_USER_DATA_DIR=str(root/"profile"),OPENWEBHANDS_HEADLESS="true",OPENWEBHANDS_ALLOW_CODE="0")
 def call(*args):
  start=time.monotonic();p=subprocess.run([exe,"agent","--json",*args],env=env,capture_output=True,text=True,timeout=45)
  print(json.dumps(dict(args=args,elapsed=round(time.monotonic()-start,3),code=p.returncode,stdout=p.stdout,stderr=p.stderr)),flush=True)
  if p.returncode:raise RuntimeError(p.stdout)
  return json.loads(p.stdout)["data"]
 try:
  d=call("open",page.as_uri(),"--observe-filter","Target dongle","--observe-context","2")
  tree=d["snapshot_observation"]["tree"]
  facts={"title":"Target dongle","price":"Price 1799 rupees","stock":"In stock","colour":"Colour","action":"Inspect item","status":"Inventory updated"}
  found={k:v in tree for k,v in facts.items()}
  print("RETENTION",json.dumps(found),"lines",len(tree.splitlines()),flush=True)
  assert all(found.values()),found
  assert "Inspect previous" not in tree and "Inspect next" not in tree,tree
  match=re.search(r'button "Inspect item" \[ref=(e\d+)\]',tree);assert match,tree
  d=call("click","@"+match.group(1),"--expect-text","Target inspected","--observe-filter","Target inspected")
  assert d["verification"]["matched"],d
  print("PASS: all six facts and controls retained; correct action verified",flush=True)
 finally:call("close")

 # Verify the same semantic evidence and action through the MCP entry point.
 spec=importlib.util.spec_from_file_location("mcp_smoke",pathlib.Path(__file__).with_name("mcp-smoke.py"))
 module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
 client=module.Client([exe,"agent"],extra_env=env)
 try:
  client.send_raw("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"navigation-context","version":"1"}})
  client.notify("notifications/initialized")
  out=client.call_raw("run",{"op":"goto","url":page.as_uri(),"observe_filter":"Target dongle","observe_context":2})
  print(json.dumps({"mcp":"goto","reply":out}),flush=True)
  result=out["result"];assert not result.get("isError"),result
  tree=result["content"][-1]["text"]
  found={k:v in tree for k,v in facts.items()}
  print("MCP_RETENTION",json.dumps(found),"lines",len(tree.splitlines()),flush=True)
  assert all(found.values()),found
  assert "Inspect previous" not in tree and "Inspect next" not in tree,tree
  match=re.search(r"\[([0-9]+-[0-9]+)\] button: Inspect item",tree);assert match,tree
  out=client.call_raw("run",{"op":"click","id":match.group(1),"expect":{"text":"Target inspected"},"observe_filter":"Target inspected"})
  print(json.dumps({"mcp":"click","reply":out}),flush=True)
  assert not out["result"].get("isError"),out
  receipts=[x["text"].removeprefix("Condition receipt: ") for x in out["result"]["content"] if x.get("text","").startswith("Condition receipt: ")]
  assert receipts and json.loads(receipts[0])["matched"],out
  proof=client.call_raw("run",{"op":"verify","expect":{"text":"Target inspected"}})
  assert json.loads(proof["result"]["content"][0]["text"])["matched"],proof
  print("PASS: MCP retains all six facts and verifies the same unique action",flush=True)
 finally:client.close()
