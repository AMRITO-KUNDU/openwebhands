#!/usr/bin/env python3
"""Pinned real CLI fixture suite. No external websites/accounts/AI or writes outside output and temporary private homes."""
import argparse, contextlib, hashlib, http.server, json, os, pathlib, re, shutil, socket, statistics, subprocess, tempfile, threading, time, struct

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
   call(tool,"normalize viewport",["set","viewport","1280","800"])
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
   full=artifacts/f"{tool}-full.png"
   viewport_after_full=call(tool,"viewport after full screenshot",["eval","[innerWidth,innerHeight]"])
   valid_full=full.is_file() and full.read_bytes().startswith(b"\x89PNG\r\n\x1a\n") and struct.unpack(">II",full.read_bytes()[16:24])[1]>800
   test(tool,"full-page capture preserves viewport",[viewport_after_full],good(viewport_after_full) and result(viewport_after_full)==[1280,800] and valid_full)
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
   r=call(tool,"tab new",["tab","new",SECOND]);chk=call(tool,"tab verify",["get","url"]);test(tool,"tab new",[r,chk],good(r) and good(chk) and result(chk)==SECOND)
   tl=call(tool,"tab list",["tab","list"])
   pattern=r"\[(t\d+)\]" if tool=="AB" else r"(?m)^\s*\*?\s*\d+\s+(tab-\d+)"
   ids=re.findall(pattern,tl["stdout"])
   if len(ids)>=2:
    r=call(tool,"tab select",["tab",ids[0]] if tool=="AB" else ["tab","select",ids[0]])
    chk=call(tool,"tab verify original",["get","url"]);test(tool,"tab select",[tl,r,chk],good(r) and good(chk) and result(chk)==LAB)
    r=call(tool,"tab close",["tab","close",ids[-1]]);test(tool,"tab close",[r],good(r))
   else:cases.append(dict(tool=tool,test="tab ID parse",status="blocked",commands=[tl["id"]],detail="Native tab list was not parseable"))
   call(tool,"reset fixture",["open",LAB])
   r=call(tool,"frame select",["frame","iframe"]);chk=call(tool,"frame title",["eval","document.title"]);test(tool,"frame select",[r,chk],good(r) and good(chk) and result(chk)=="Embedded fixture")
   r=call(tool,"frame main",["frame","main"]);chk=call(tool,"main title",["eval","document.title"]);test(tool,"frame main",[r,chk],good(r) and good(chk) and result(chk)=="Browser command lab")
   download=artifacts/f"{tool}-download.txt"
   r=call(tool,"download",["download","a[download]",str(download)],timeout=20);test(tool,"download",[r],good(r) and download.is_file() and download.read_bytes()==(P/"fixtures/file.txt").read_bytes())
   call(tool,"reset extended fixture",["open",LAB])
   verify(tool,"find role",["find","role","button","click","--name","Submit"],"window.last","Submit")
   verify(tool,"find label",["find","label","Query","fill","semantic"],"document.querySelector('#query').value","semantic")
   verify(tool,"find placeholder",["find","placeholder","Search items","fill","placeholder"],"document.querySelector('#query').value","placeholder")
   r=call(tool,"get HTML",["get","html","#query"]);test(tool,"get HTML",[r],good(r))
   r=call(tool,"read page",["read"]);test(tool,"read page",[r],good(r) and "Command laboratory" in r["stdout"])
   r=call(tool,"wait load",["wait","--load","load"]);test(tool,"wait load",[r],good(r))
   verify(tool,"storage session set",["storage","session","set","sessionKey","v"],"sessionStorage.sessionKey","v")
   r=call(tool,"storage shorthand get",["storage","session","sessionKey"]);test(tool,"storage shorthand get",[r],good(r) and "v" in r["stdout"])
   call(tool,"focus input",["focus","#query"]);call(tool,"fill empty",["fill","#query",""])
   kd=call(tool,"keydown",["keydown","a"]);ku=call(tool,"keyup",["keyup","a"]);chk=call(tool,"verify keydown/up",["eval","document.querySelector('#query').value"])
   test(tool,"keydown/keyup",[kd,ku,chk],good(kd) and good(ku) and good(chk) and result(chk)=="a")
   r=call(tool,"eval base64",["eval","-b","MSsy"]);test(tool,"eval base64",[r],good(r) and result(r)==3)
   log=call(tool,"write console",["eval","console.warn('benchmark-console');true"]);time.sleep(.15)
   r=call(tool,"console",["console"]);test(tool,"console",[log,r],good(log) and good(r) and "benchmark-console" in r["stdout"])
   clear=call(tool,"console clear",["console","--clear"]);r=call(tool,"console after clear",["console"]);test(tool,"console clear",[clear,r],good(clear) and good(r) and "benchmark-console" not in r["stdout"])
   err=call(tool,"raise async page error",["eval","setTimeout(()=>{throw Error('benchmark-error')},1);true"]);time.sleep(.15)
   r=call(tool,"errors",["errors"]);test(tool,"errors",[err,r],good(err) and good(r) and "benchmark-error" in r["stdout"])
   route=call(tool,"route abort",["network","route",BASE+"/file.txt*","--abort"]);chk=call(tool,"verify route",["eval","fetch('/file.txt?blocked=1').then(()=>false).catch(()=>true)"]);test(tool,"network route abort",[route,chk],good(route) and good(chk) and result(chk)==True)
   route=call(tool,"unroute",["network","unroute",BASE+"/file.txt*"]);chk=call(tool,"verify unroute",["eval","fetch('/file.txt?unblocked=1').then(r=>r.ok)"]);test(tool,"network unroute",[route,chk],good(route) and good(chk) and result(chk)==True)
   r=call(tool,"requests",["network","requests","--filter","file.txt"]);test(tool,"network requests",[r],good(r) and "file.txt" in r["stdout"])
   verify(tool,"state precondition storage",["storage","local","set","savedKey","saveValue"],"localStorage.savedKey","saveValue")
   st=pathlib.Path(homes[tool])/"fixture-state.json"
   r=call(tool,"state save",["state","save",str(st)]);test(tool,"state save",[r],good(r) and st.is_file())
   clear=call(tool,"clear state storage",["storage","local","clear"])
   r=call(tool,"state load",["state","load",str(st)]);chk=call(tool,"verify state load",["eval","localStorage.savedKey"])
   test(tool,"state load",[clear,r,chk],good(clear) and good(r) and good(chk) and result(chk)=="saveValue")
   r=call(tool,"highlight input",["highlight","#query"]);test(tool,"highlight",[r],good(r))
   batch=call(tool,"batch",["batch","eval 1+1","get title"]);test(tool,"batch",[batch],good(batch) and "Browser command lab" in batch["stdout"])
   r=call(tool,"get cdp-url",["get","cdp-url"]);test(tool,"get cdp-url",[r],good(r) and "ws://" in r["stdout"])
   r=call(tool,"network mock",["network","route",BASE+"/file.txt*","--body",'{"mock":true}',"--resource-type","xhr"])
   chk=call(tool,"verify network mock",["eval","fetch('/file.txt?mock=1').then(r=>r.json()).then(v=>v.mock)"])
   test(tool,"network mock",[r,chk],good(r) and good(chk) and result(chk)==True)
   call(tool,"remove mock",["network","unroute"])
   cpu=artifacts/f"{tool}-cpu.json";r=call(tool,"profiler start",["profiler","start"])
   work=call(tool,"profile work",["eval","Array.from({length:10000},(_,i)=>i).length"])
   stop=call(tool,"profiler stop",["profiler","stop",str(cpu)],timeout=60)
   try:
    profile=json.loads(cpu.read_text())
    # Pinned AB v0.45.1 writes a trace-event CPU profile, while OWH
    # writes the native CDP Profiler.Profile. Check each native schema.
    if tool=="AB":
     events=profile.get("traceEvents",[])
     cpu_ok=any(isinstance(x,dict) and x.get("name")=="Profile" for x in events)
    else:
     cpu_ok=bool(profile.get("nodes")) and "startTime" in profile and "endTime" in profile
   except (ValueError,OSError):cpu_ok=False
   test(tool,"CPU profile",[r,work,stop],good(r) and good(work) and good(stop) and cpu_ok)
   trace=artifacts/f"{tool}-trace.json";r=call(tool,"trace start",["trace","start"]);work=call(tool,"trace click",["click","#hover"])
   stop=call(tool,"trace stop",["trace","stop",str(trace)],timeout=70)
   try: trace_ok=bool(json.loads(trace.read_text()).get("traceEvents"))
   except (ValueError,OSError):trace_ok=False
   test(tool,"Chrome trace",[r,work,stop],good(r) and good(work) and good(stop) and trace_ok)

   call(tool,"close",["close"])
   for i in range(a.repeat):
    s=f"cold{i}"
    op=call(tool,"cold open",["open",LAB],s,45)
    if good(op):
     call(tool,"normalize warm viewport",["set","viewport","1280","800"],s)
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
try:
 import tiktoken
 enc=tiktoken.get_encoding("cl100k_base")
 tokens={tool:{label:len(enc.encode(next(r["stdout"] for r in records if r["tool"]==tool and r["label"]==label))) for label in ["snapshot","snapshot interactive"] if any(r["tool"]==tool and r["label"]==label for r in records)} for tool in bins}
except Exception as exc: tokens={"unavailable":type(exc).__name__}
summary={"cases":cases,"timings":timings,"snapshot_tokens_cl100k_base":tokens,"note":"No model trials. Cold open includes native launch defaults; warm fixtures set viewport 1280x800. Compare recorded actual viewport and UA. Tab identifiers are read from native output, not ordinal guesses. Blocked startup is not a product failure."}
write("summary.json",summary)
print("BENCHMARK_SUMMARY_JSON="+json.dumps(summary,ensure_ascii=False),flush=True)
if a.require_pass and any(c["status"]!="pass" for c in cases):raise SystemExit(1)
