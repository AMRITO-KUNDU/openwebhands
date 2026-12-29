#!/usr/bin/env python3
"""Pinned real CLI fixture suite. No external websites/accounts/AI or writes outside output and temporary private homes."""
import argparse, contextlib, hashlib, http.server, json, os, pathlib, re, shutil, socket, statistics, subprocess, tempfile, threading, time

P=pathlib.Path(__file__).resolve().parent
ap=argparse.ArgumentParser()
ap.add_argument("--ab",default=shutil.which("agent-browser"))
ap.add_argument("--owh",default=None,help="Optional OpenWebHands executable (absolute path)")
ap.add_argument("--chrome",default=shutil.which("google-chrome") or shutil.which("chromium"))
ap.add_argument("--out",required=True)
ap.add_argument("--repeat",type=int,default=5)
ap.add_argument("--require-pass",action="store_true",help="Exit nonzero on blocked/failing test")
a=ap.parse_args()
if not a.ab or not a.chrome: ap.error("provide --ab and --chrome")
out=pathlib.Path(a.out).resolve(); out.mkdir(parents=True,exist_ok=False)
raw=out/"raw";raw.mkdir(); artifacts=out/"artifacts";artifacts.mkdir()
records=[]; cases=[]; launches={}
class Quiet(http.server.SimpleHTTPRequestHandler):
 def log_message(self,*args): pass
server=http.server.ThreadingHTTPServer(("127.0.0.1",0),lambda *x,**kw:Quiet(*x,directory=str(P/"fixtures"),**kw))
threading.Thread(target=server.serve_forever,daemon=True).start()
BASE="http://127.0.0.1:"+str(server.server_port); LAB=BASE+"/index.html"; SECOND=BASE+"/second.html"
def write(name,data): (out/name).write_text(json.dumps(data,indent=2,ensure_ascii=False)+"\n")
def call(tool,label,args,s="lab",timeout=25):
 cmd=[bins[tool]]+([] if args[0] in ("--version","--help") else ["--session",s])+args
 if tool=="AB" and args[0]=="open":
  cmd[3:3]=["--args","--disable-dev-shm-usage\n--window-size=1280,800"]
 t=time.perf_counter()
 try:
  p=subprocess.run(cmd,env=envs[tool],cwd=homes[tool],capture_output=True,timeout=timeout)
  rc, stdout,stderr=p.returncode,p.stdout,p.stderr
 except subprocess.TimeoutExpired as ex: rc,stdout,stderr="timeout",ex.stdout or b"",ex.stderr or b""
 except OSError as ex: rc,stdout,stderr="spawn-error",b"",str(ex).encode()
 i=len(records); ms=(time.perf_counter()-t)*1000
 (raw/f"{i:04d}.stdout").write_bytes(stdout); (raw/f"{i:04d}.stderr").write_bytes(stderr)
 r=dict(id=i,tool=tool,session=s,label=label,argv=cmd,exit=rc,elapsed_ms=round(ms,3),stdout=stdout.decode("utf-8","replace"),stderr=stderr.decode("utf-8","replace"))
 records.append(r)
 with (out/"commands.jsonl").open("a") as f:f.write(json.dumps(r,ensure_ascii=False)+"\n")
 print(tool,label,rc,round(ms),flush=True)
 return r
def good(r):return r["exit"]==0
def result(r):
 v=r["stdout"].strip()
 try:return json.loads(v)
 except ValueError:return v
def test(tool,name,rows,ok,detail=""):
 states="pass" if ok else "fail"
 cases.append(dict(tool=tool,test=name,status=states,commands=[r["id"] for r in rows],detail=detail))
def verify(tool,name,args,js,expected,s="lab"):
 act=call(tool,name,args,s); check=call(tool,"verify "+name,["eval",js],s)
 actual=result(check); test(tool,name,[act,check],good(act) and good(check) and actual==expected,f"expected={expected!r}; observed={actual!r}")
def beta_ref(tool,tree):
 # Match second Add button in original fixture order. Both current CLIs use @eN.
 pattern=r'(?im)^\s*[-*]\s*button\s+"Add"\s+\[ref=(e\d+)\]'
 m=re.findall(pattern,tree);return "@"+m[1] if len(m)>=2 else None
bins={"AB":str(pathlib.Path(a.ab).resolve())}
if a.owh: bins["OWH"]=str(pathlib.Path(a.owh).resolve())
envs={};homes={}
with tempfile.TemporaryDirectory(prefix="ab-ci-") as tmp:
 for tool in bins:
  home=pathlib.Path(tmp)/tool;home.mkdir(); homes[tool]=str(home)
  e={k:v for k,v in os.environ.items() if not(k.upper().endswith("_PROXY") or k.startswith(("AGENT_BROWSER_","OPENWEBHANDS_")))}
  e.update(HOME=str(home),XDG_RUNTIME_DIR=str(home),NO_PROXY="127.0.0.1,localhost",LANG="C.UTF-8")
  if tool=="AB":e.update(AGENT_BROWSER_SOCKET_DIR=str(home),AGENT_BROWSER_NO_VERSION_CHECK="1",AGENT_BROWSER_EXECUTABLE_PATH=a.chrome)
  else:e.update(OPENWEBHANDS_STATE_DIR=str(home/"sessions"),OPENWEBHANDS_EXECUTABLE_PATH=a.chrome,OPENWEBHANDS_ARGS="disable-dev-shm-usage window-size=1280,800",OPENWEBHANDS_ALLOW_CODE="1")
  envs[tool]=e
 try:
  unix={"supported":False}
  try:
   with socket.socket(socket.AF_UNIX) as sock:sock.bind(tmp+"/probe.sock")
   unix["supported"]=True
  except OSError as exc:unix["error"]=repr(exc)
  cp=subprocess.run([a.chrome,"--version"],capture_output=True,text=True)
  write("environment.json",{"fixture_url":LAB,"chrome":a.chrome,"chrome_version":cp.stdout+cp.stderr,"unix_socket":unix,"binary_hashes":{k:hashlib.sha256(pathlib.Path(v).read_bytes()).hexdigest() for k,v in bins.items()},"fixture_hashes":{f.name:hashlib.sha256(f.read_bytes()).hexdigest() for f in (P/"fixtures").iterdir()},"browser_args":["--disable-dev-shm-usage","--window-size=1280,800"]})
  for tool in bins:
   v=call(tool,"version",["--version"]);call(tool,"help",["--help"])
   if tool=="AB" and (not good(v) or "0.45.1" not in v["stdout"]):
    cases.append(dict(tool=tool,test="exact version",status="blocked",commands=[v["id"]]));continue
   boot=call(tool,"open",["open",LAB],timeout=45);launches[tool]=good(boot)
   if not good(boot):
    cases.append(dict(tool=tool,test="runtime startup",status="blocked",commands=[boot["id"]],detail=boot["stderr"]+boot["stdout"]));continue
   viewport=call(tool,"viewport+UA",["eval","({w:innerWidth,h:innerHeight,dpr:devicePixelRatio,ua:navigator.userAgent})"])
   title=call(tool,"get title",["get","title"]);test(tool,"navigation",[boot,title],good(title) and result(title)=="Browser command lab")
   tree=call(tool,"snapshot",["snapshot"]); call(tool,"snapshot interactive",["snapshot","-i"])
   ref=beta_ref(tool,tree["stdout"])
   if ref:
    verify(tool,"click second duplicate",["click",ref],"window.last","Beta")
    reorder=call(tool,"reorder cards",["eval","(()=>{document.querySelector('section').prepend(document.querySelector('#beta')); window.last='none'; return true})()"])
    pre=call(tool,"verify reorder precondition",["eval","[document.querySelector('section article').id,window.last]"])
    click=call(tool,"old duplicate ref after reorder",["click",ref]); check=call(tool,"verify old duplicate ref",["eval","window.last"])
    test(tool,"old duplicate ref after reorder",[reorder,pre,click,check],good(reorder) and good(pre) and result(pre)==["beta","none"] and good(click) and good(check) and result(check)=="Beta")
    replace=call(tool,"replace and reset",["eval","(()=>{document.querySelector('#beta button').replaceWith(document.querySelector('#beta button').cloneNode(true)); window.last='none'; return true})()"])
    click=call(tool,"stale ref after replacement",["click",ref]); check=call(tool,"verify replacement target",["eval","window.last"])
    actual=result(check)
    test(tool,"no wrong click after replacement",[replace,click,check],good(replace) and good(check) and ((not good(click) and actual=="none") or (good(click) and actual=="Beta")),f"result={actual!r}; replacement click exit={click['exit']}")
   else:cases.append(dict(tool=tool,test="duplicate ref resolution",status="blocked",commands=[tree["id"]],detail="No matching second Add reference in actual snapshot"))
   call(tool,"reset fixture",["open",LAB])
   # CSS selectors are valid AB inputs; OWH may need ref-only commands. This is
   # explicitly a syntax compatibility test, separate from semantic ref tests.
   verify(tool,"fill selector",["fill","#query","hello"],"document.querySelector('#query').value","hello")
   verify(tool,"type selector",["type","#query"," world"],"document.querySelector('#query').value","hello world")
   verify(tool,"press key",["press","Enter"],"window.entered",True)
   verify(tool,"hover",["hover","#hover"],"window.hovered",True)
   verify(tool,"double click",["dblclick","#dbl"],"window.doubleClicked",True)
   verify(tool,"check",["check","#flag"],"document.querySelector('#flag').checked",True)
   verify(tool,"uncheck",["uncheck","#flag"],"document.querySelector('#flag').checked",False)
   verify(tool,"select by label",["select","#plan","Pro","--by","label"],"document.querySelector('#plan').value","pro")
   verify(tool,"select by value",["select","#plan","free","--by","value"],"document.querySelector('#plan').value","free")
   verify(tool,"upload",["upload","#file",str(P/"fixtures/file.txt")],"document.querySelector('#file').files[0]?.name","file.txt")
   verify(tool,"show dialog",["click","#show"],"document.querySelector('#dialog').open",True)
   call(tool,"modal snapshot",["snapshot"])
   verify(tool,"close dialog",["click","#dialog button"],"document.querySelector('#dialog').open",False)
   for op,path,header in [(["screenshot"],artifacts/f"{tool}.png",b"\x89PNG\r\n\x1a\n"),(["screenshot","--full"],artifacts/f"{tool}-full.png",b"\x89PNG\r\n\x1a\n"),(["pdf"],artifacts/f"{tool}.pdf",b"%PDF")]:
    shot=call(tool," ".join(op),op+[str(path)]);test(tool," ".join(op),[shot],good(shot) and path.is_file() and path.read_bytes().startswith(header))
   for name,args,expected in [("get value",["get","value","#query"],"hello world"),("get attr",["get","attr","#query","placeholder"],"Search items"),("get count",["get","count",".add"],2),("is checked",["is","checked","#flag"],False),("is visible",["is","visible","#query"],True),("is enabled",["is","enabled","#query"],True),("eval object",["eval","({answer:42,ok:true})"],{"answer":42,"ok":True})]:
    r=call(tool,name,args);test(tool,name,[r],good(r) and result(r)==expected,repr(result(r)))
   for name,args,expected in [("navigate second",["open",SECOND],SECOND),("back",["back"],LAB),("forward",["forward"],SECOND),("reload",["reload"],SECOND)]:
    r=call(tool,name,args); chk=call(tool,"verify "+name,["get","url"]);test(tool,name,[r,chk],good(r) and good(chk) and result(chk)==expected)
   call(tool,"return to fixture",["open",LAB])
   # Additional commands verified with page state rather than rc alone.
   verify(tool,"focus",["focus","#query"],"document.activeElement.id","query")
   verify(tool,"keyboard inserttext",["keyboard","inserttext","abc"],"document.querySelector('#query').value","abc")
   r=call(tool,"wait locator",["wait","#query"],timeout=12); test(tool,"wait locator",[r],good(r))
   r=call(tool,"wait condition",["wait","--fn","document.title === 'Browser command lab'"],timeout=12); test(tool,"wait condition",[r],good(r))
   r=call(tool,"set viewport",["set","viewport","900","700"]); chk=call(tool,"verify viewport",["eval","[innerWidth,innerHeight]"]);test(tool,"set viewport",[r,chk],good(r) and good(chk) and result(chk)==[900,700])
   verify(tool,"set media dark",["set","media","dark"],"matchMedia('(prefers-color-scheme: dark)').matches",True)
   verify(tool,"storage local set",["storage","local","set","fixtureKey","fixtureValue"],"localStorage.getItem('fixtureKey')","fixtureValue")
   verify(tool,"storage local clear",["storage","local","clear"],"localStorage.getItem('fixtureKey')",None)
   verify(tool,"cookies set",["cookies","set","fixtureCookie","fixtureValue","--url",LAB],"document.cookie.includes('fixtureCookie=fixtureValue')",True)
   verify(tool,"cookies clear",["cookies","clear"],"document.cookie.includes('fixtureCookie=fixtureValue')",False)
   if tool=="AB":
    r=call(tool,"tab new",["tab","new",SECOND]);chk=call(tool,"tab verify",["get","url"]);test(tool,"tab new",[r,chk],good(r) and good(chk) and result(chk)==SECOND)
    call(tool,"tab list",["tab","list"])
    r=call(tool,"tab select",["tab","0"]);chk=call(tool,"tab verify original",["get","url"]);test(tool,"tab select",[r,chk],good(r) and good(chk) and result(chk)==LAB)
    r=call(tool,"tab close",["tab","close","1"]);test(tool,"tab close",[r],good(r))
   else:
    # Native OWH IDs need not match AB numeric indices; preserve raw list and
    # select by the actual returned ID if parseable.
    r=call(tool,"tab new",["tab","new",SECOND]);chk=call(tool,"tab verify",["get","url"]);test(tool,"tab new",[r,chk],good(r) and good(chk) and result(chk)==SECOND)
    tl=call(tool,"tab list",["tab","list"]); ids=re.findall(r"(?m)^\s*\*?\s*\d+\s+(tab-\d+)",tl["stdout"])
    if len(ids)>=2:
     r=call(tool,"tab select",["tab","select",ids[0]]);chk=call(tool,"tab verify original",["get","url"]);test(tool,"tab select",[r,chk],good(r) and good(chk) and result(chk)==LAB)
     r=call(tool,"tab close",["tab","close",ids[-1]]);test(tool,"tab close",[r],good(r))
    else:cases.append(dict(tool=tool,test="tab ID parse",status="blocked",commands=[tl["id"]],detail="Native tab list was not parseable"))
   call(tool,"reset fixture",["open",LAB])
   r=call(tool,"frame select",["frame","iframe"]);chk=call(tool,"frame title",["eval","document.title"]);test(tool,"frame select",[r,chk],good(r) and good(chk) and result(chk)=="Embedded fixture")
   r=call(tool,"frame main",["frame","main"]);chk=call(tool,"main title",["eval","document.title"]);test(tool,"frame main",[r,chk],good(r) and good(chk) and result(chk)=="Browser command lab")
   download=artifacts/f"{tool}-download.txt"
   r=call(tool,"download",["download","a[download]",str(download)],timeout=20);test(tool,"download",[r],good(r) and download.is_file() and download.read_bytes()==(P/"fixtures/file.txt").read_bytes())
   call(tool,"close",["close"])
   for i in range(a.repeat):
    s=f"cold{i}"
    op=call(tool,"cold open",["open",LAB],s,45)
    if good(op):
     call(tool,"warm snapshot",["snapshot","-i"],s)
     call(tool,"warm eval",["eval","1+1"],s)
    call(tool,"cold close",["close"],s)
 finally:
  for tool in bins:
   if launches.get(tool):
    for s in ["lab"]+[f"cold{i}" for i in range(a.repeat)]:call(tool,"cleanup",["close"],s,10)
  server.shutdown()
timings={}
for tool in bins:
 for label in ["cold open","warm snapshot","warm eval"]:
  ms=[r["elapsed_ms"] for r in records if r["tool"]==tool and r["label"]==label and good(r)]
  timings[f"{tool} {label}"]={"samples_ms":ms,"median_ms":statistics.median(ms) if ms else None}
summary={"cases":cases,"timings":timings,"note":"No model trials; CSS syntax compatibility distinct from ref-based tasks; blocked startup is not a product failure."}
write("summary.json",summary)
print("BENCHMARK_SUMMARY_JSON="+json.dumps(summary,ensure_ascii=False),flush=True)
if a.require_pass and any(c["status"]!="pass" for c in cases):raise SystemExit(1)
