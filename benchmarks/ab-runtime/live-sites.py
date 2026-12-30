#!/usr/bin/env python3
"""Read-only live snapshot comparison on public pages. No login, no model."""
import argparse, hashlib, json, os, pathlib, subprocess, tempfile, time

p=argparse.ArgumentParser()
for key in ("ab","owh","chrome","out"): p.add_argument("--"+key,required=True)
a=p.parse_args()
out=pathlib.Path(a.out).resolve(); out.mkdir(parents=True,exist_ok=False)
raw=out/"raw"; raw.mkdir()
sites=[
 ("github","https://github.com/vercel-labs/agent-browser"),
 ("wikipedia","https://en.wikipedia.org/wiki/Chromium_(web_browser)"),
 ("hacker-news","https://news.ycombinator.com/"),
 ("amazon","https://www.amazon.com/"),
 ("reddit","https://www.reddit.com/r/programming/"),
 ("youtube","https://www.youtube.com/"),
]
bins={"AB":str(pathlib.Path(a.ab).resolve()),"OWH":str(pathlib.Path(a.owh).resolve())}
chrome=str(pathlib.Path(a.chrome).resolve())
meta={"commit":os.environ.get("GITHUB_SHA","local"),"chrome":subprocess.check_output([a.chrome,"--version"],text=True).strip(),"binary_sha256":{k:hashlib.sha256(pathlib.Path(v).read_bytes()).hexdigest() for k,v in bins.items()},"sites":sites,"snapshot_modes":["full","interactive"],"viewport":[1280,800],"settle_seconds":2,"note":"Fresh profiles for each site and tool; the sites may vary independently. UA, final URL and actual viewport recorded; no credentials or CAPTCHA solving."}
(out/"environment.json").write_text(json.dumps(meta,indent=2)+"\n")
seq=0
def call(tool,site,home,env,label,args,timeout=28):
 global seq
 name=f"{seq:04d}-{site}-{tool}-{label}"; seq+=1
 argv=[bins[tool]]+([] if args[0]=="--version" else ["--session","live"])+args
 if tool=="AB" and args[0]=="open": argv[3:3]=["--args","--disable-dev-shm-usage\n--window-size=1280,800"]
 t=time.perf_counter()
 try:
  res=subprocess.run(argv,cwd=home,env=env,capture_output=True,timeout=timeout)
  rc,stdout,stderr=res.returncode,res.stdout,res.stderr
 except subprocess.TimeoutExpired as exc: rc,stdout,stderr="timeout",exc.stdout or b"",exc.stderr or b""
 except OSError as exc: rc,stdout,stderr="spawn-error",b"",str(exc).encode()
 (raw/(name+".stdout")).write_bytes(stdout); (raw/(name+".stderr")).write_bytes(stderr)
 row={"site":site,"tool":tool,"label":label,"argv":argv,"exit":rc,"elapsed_ms":round((time.perf_counter()-t)*1000,3),"stdout_file":"raw/"+name+".stdout","stderr_file":"raw/"+name+".stderr","stdout":stdout.decode("utf-8","replace"),"stderr":stderr.decode("utf-8","replace")}
 with (out/"commands.jsonl").open("a",encoding="utf-8") as f:f.write(json.dumps(row,ensure_ascii=False)+"\n")
 print(site,tool,label,rc,row["elapsed_ms"],len(stdout),flush=True)
 return row

for i,(site,url) in enumerate(sites):
 # Alternate first tool to reduce systematic order effects; never reuse profile.
 for tool in (("AB","OWH") if i%2==0 else ("OWH","AB")):
  with tempfile.TemporaryDirectory(prefix="owh-real-") as tmp:
   home=pathlib.Path(tmp)
   env={k:v for k,v in os.environ.items() if not(k.upper().endswith("_PROXY") or k.startswith(("AGENT_BROWSER_","OPENWEBHANDS_")))}
   env.update(HOME=tmp,XDG_RUNTIME_DIR=tmp,LANG="C.UTF-8",NO_PROXY="127.0.0.1,localhost")
   if tool=="AB":env.update(AGENT_BROWSER_SOCKET_DIR=tmp,AGENT_BROWSER_NO_VERSION_CHECK="1",AGENT_BROWSER_EXECUTABLE_PATH=a.chrome)
   else:env.update(OPENWEBHANDS_STATE_DIR=str(home/"sessions"),OPENWEBHANDS_EXECUTABLE_PATH=a.chrome,OPENWEBHANDS_ARGS="disable-dev-shm-usage window-size=1280,800",OPENWEBHANDS_ALLOW_CODE="1")
   try:
    if i==0:call(tool,site,home,env,"version",["--version"])
    boot=call(tool,site,home,env,"open",["open",url],45)
    if boot["exit"]!=0: continue
    call(tool,site,home,env,"viewport",["set","viewport","1280","800"])
    time.sleep(2)
    call(tool,site,home,env,"page-state",["eval","({url:location.href,title:document.title,w:innerWidth,h:innerHeight,dpr:devicePixelRatio,ua:navigator.userAgent,ready:document.readyState,bodyLength:document.body?.innerText?.length??0})"])
    call(tool,site,home,env,"snapshot",["snapshot"],45)
    call(tool,site,home,env,"snapshot-interactive",["snapshot","-i"],45)
    call(tool,site,home,env,"final-url",["get","url"])
    if tool=="OWH":
     call(tool,site,home,env,"read-markdown-main",["read","--format","markdown","--main"],45)
    else:
     # This is a distinct native read command, not an equivalent mode score. The OWH reader uses compact table options.
     call(tool,site,home,env,"read-native",["read"],45)
   finally:
    call(tool,site,home,env,"close",["close"],15)
