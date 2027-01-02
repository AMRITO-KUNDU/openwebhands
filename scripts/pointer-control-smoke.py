#!/usr/bin/env python3
"""Verify DOM-confirmed pointer controls through real CLI and MCP."""
import importlib.util, json, os, pathlib, re, subprocess, sys, tempfile

EXE=str(pathlib.Path(sys.argv[1]).resolve())
HTML="""<!doctype html><title>Pointer evidence fixture</title><main>
<style>.ptr{cursor:pointer;padding:10px;border:1px solid;display:inline-block}
.choice{position:relative;display:inline-block}.choice input{position:absolute;opacity:0;width:40px;height:30px}
.choice label{position:relative;display:inline-block;padding:10px;background:#ccc;cursor:pointer}</style>
<article><h2>Alpha</h2><div class="ptr" onclick="document.querySelector('#receipt').textContent='Alpha chosen'">Inspect</div></article>
<article><h2>Beta</h2><div class="ptr" onclick="document.querySelector('#receipt').textContent='Beta chosen'">Inspect</div></article>
<div class="ptr">Not clickable</div><div class="ptr" style="opacity:0" onclick="">Hidden</div>
<div role="group" aria-label="Colour">
<div class="choice"><input type="radio" id="blue" name="colour" onchange="document.querySelector('#receipt').textContent='Blue selected'"><label for="blue">Blue</label></div>
<div class="choice"><input type="radio" id="red" name="colour" disabled><label for="red">Red</label></div></div>
<output id="receipt"></output></main>"""
with tempfile.TemporaryDirectory(prefix="owh-pointer-") as tmp:
 root=pathlib.Path(tmp);page=root/"fixture.html";page.write_text(HTML)
 env=dict(os.environ,OPENWEBHANDS_STATE_DIR=str(root/"state"),OPENWEBHANDS_USER_DATA_DIR=str(root/"profile"),OPENWEBHANDS_HEADLESS="true",OPENWEBHANDS_ALLOW_CODE="0")
 def cli(*args):
  p=subprocess.run([EXE,"agent","--json",*args],env=env,capture_output=True,text=True,timeout=45)
  print(json.dumps(dict(args=args,code=p.returncode,stdout=p.stdout,stderr=p.stderr)),flush=True)
  assert p.returncode==0,p.stdout+p.stderr
  return json.loads(p.stdout)["data"]
 try:
  d=cli("open",page.as_uri(),"--observe-filter","Beta","--observe-context","2")
  tree=d["snapshot_observation"]["tree"];m=re.search(r'clickable "Inspect" \[ref=(e\d+)\]',tree);assert m,tree
  d=cli("click","@"+m.group(1),"--expect-text","Beta chosen");assert d["verification"]["matched"],d
  d=cli("snapshot","--filter","Colour","--context","6")
  # snapshot JSON payload is driver-specific; use a fresh focused open-independent observation
  tree=d.get("snapshot","") if isinstance(d,dict) else str(d)
  if not tree:tree=json.dumps(d)
  m=re.search(r'clickable "Blue" \[ref=(e\d+)\]',tree);assert m,tree
  d=cli("click","@"+m.group(1),"--expect-text","Blue selected");assert d["verification"]["matched"],d
  print("PASS CLI: generic click and labelled native radio verified",flush=True)
 finally:cli("close")
 spec=importlib.util.spec_from_file_location("mcp_smoke",pathlib.Path(__file__).with_name("mcp-smoke.py"));module=importlib.util.module_from_spec(spec);spec.loader.exec_module(module)
 c=module.Client([EXE,"agent"],extra_env=env)
 def mcp(name,args):
  r=c.call_raw(name,args);print(json.dumps({"mcp":name,"args":args,"reply":r}),flush=True);assert not r["result"].get("isError"),r;return r["result"]["content"]
 try:
  c.send_raw("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"pointer-evidence","version":"1"}});c.notify("notifications/initialized")
  tree=mcp("run",{"op":"goto","url":page.as_uri(),"observe_filter":"Beta","observe_context":2})[-1]["text"]
  m=re.search(r'\[([0-9]+-[0-9]+)\] clickable: Inspect',tree);assert m,tree
  r=mcp("run",{"op":"click","id":m.group(1),"expect":{"text":"Beta chosen"}})
  receipt=[x["text"].removeprefix("Condition receipt: ") for x in r if x.get("text","").startswith("Condition receipt: ")]
  assert receipt and json.loads(receipt[0])["matched"],r
  tree=mcp("snapshot",{"filter":"Colour","context":6})[-1]["text"]
  m=re.search(r'\[([0-9]+-[0-9]+)\] clickable: Blue',tree);assert m,tree
  r=mcp("run",{"op":"click","id":m.group(1),"expect":{"text":"Blue selected"}})
  receipt=[x["text"].removeprefix("Condition receipt: ") for x in r if x.get("text","").startswith("Condition receipt: ")]
  assert receipt and json.loads(receipt[0])["matched"],r
  print("PASS MCP: generic click and labelled native radio verified",flush=True)
 finally:c.close()
