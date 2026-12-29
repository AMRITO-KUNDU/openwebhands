#!/usr/bin/env python3
"""Real CLI regressions for advanced commands. Uses only a private HTTP fixture."""
import functools
import http.server
import json
import os
import pathlib
import re
import subprocess
import sys
import tempfile
import threading
import time

binary = str(pathlib.Path(sys.argv[1] if len(sys.argv)>1 else "./openwebhands").resolve())
fixtures = pathlib.Path(__file__).resolve().parents[1]/"benchmarks"/"ab-runtime"/"fixtures"
with tempfile.TemporaryDirectory(prefix="owh-advanced-") as temp:
    env = dict(os.environ, OPENWEBHANDS_STATE_DIR=temp, OPENWEBHANDS_ALLOW_CODE="1")
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(http.server.SimpleHTTPRequestHandler, directory=str(fixtures)))
    threading.Thread(target=server.serve_forever, daemon=True).start()
    base = f"http://127.0.0.1:{server.server_port}"
    def call(*args, name="default", fail=False, code=True):
        argv = [binary, "--session", name, "--json", *args]
        proc = subprocess.run(argv, env=dict(env, OPENWEBHANDS_ALLOW_CODE="1" if code else "0"), cwd=temp, text=True, capture_output=True, timeout=40)
        assert (proc.returncode!=0)==fail, (argv,proc.stdout,proc.stderr)
        result = json.loads(proc.stdout)
        assert result["success"]!=fail, result
        print("ok", " ".join(args[:2]), flush=True)
        return result.get("data", result)
    def evaluate(js, expected, **kw):
        assert call("eval",js,**kw)["result"]==expected, js
    try:
        assert any(x["name"]=="storage" for x in call("plugin","list")["plugins"])
        call("open",base+"/index.html")
        call("set","viewport","900","700")
        evaluate("[innerWidth,innerHeight]",[900,700])
        full=pathlib.Path(temp)/"full.png"
        call("screenshot","--full",str(full))
        import struct
        assert struct.unpack(">II",full.read_bytes()[16:24])[1]>700
        evaluate("[innerWidth,innerHeight]",[900,700])
        call("set","media","dark","reduced-motion")
        evaluate("matchMedia('(prefers-color-scheme: dark)').matches && matchMedia('(prefers-reduced-motion: reduce)').matches",True)
        call("storage","local","set","a","b")
        assert call("storage","local","get","a")["value"]=="b"
        evaluate("localStorage.a","b")
        assert call("storage","local","a")["value"]=="b"
        call("storage","session","set","z","v")
        assert call("storage","session","get","z")["value"]=="v"
        call("cookies","set","test","123","--path","/")
        assert call("cookies","get","test")["cookies"][0]["value"]=="123"
        state=pathlib.Path(temp)/"fixture-state.json"
        call("state","save",str(state))
        if os.name!="nt": assert state.stat().st_mode&0o077==0
        call("cookies","clear")
        assert not call("cookies","get","test")["cookies"]
        call("storage","local","clear")
        call("state","load",str(state))
        evaluate("localStorage.a","b")
        evaluate("document.cookie.includes('test=123')",True)
        call("set","headers",'{"X-Test":"one"}')
        evaluate('console.warn("fixture warning"); true',True)
        time.sleep(.2)
        assert any("fixture warning" in x["text"] for x in call("console")["messages"])
        call("console","--clear")
        assert not call("console")["messages"]
        evaluate('setTimeout(()=>{throw Error("fixture error")},1);true',True)
        time.sleep(.2)
        assert any("fixture error" in x["text"] for x in call("errors")["errors"])
        assert call("network","requests","--filter","frame")["requests"]
        call("focus","#query")
        call("keydown","a")
        call("keyup","a")
        assert call("get","value","#query")["value"]=="a"
        call("mouse","move","25","25")
        call("mouse","down")
        call("mouse","up")
        call("highlight","#query")
        capture=pathlib.Path(temp)/"conditional.png"
        first=call("screenshot","--if-changed",str(capture))
        assert first["changed"] and capture.is_file()
        second=call("screenshot","--threshold","1",str(capture))
        assert not second["changed"] and second["revision"]==first["revision"]
        evaluate("document.body.style.background='red';true",True)
        third=call("screenshot","--threshold","0",str(capture))
        assert third["changed"] and third["revision"]==first["revision"]+1
        call("wait","--fn","true")
        assert call("eval","-b","MSsy")["result"]==3
        assert call("eval","NaN")["unserializable"]=="NaN"
        call("wait","--load","domcontentloaded")
        call("wait","--fn","false","--timeout","150",fail=True)
        call("frame","iframe")
        evaluate("document.title","Embedded fixture")
        assert call("get","title")["title"]=="Embedded fixture"
        snap=call("snapshot")
        assert snap["title"]=="Embedded fixture" and "Frame target" in snap["snapshot"] and "Command laboratory" not in snap["snapshot"]
        ref=re.search(r"\[ref=(e\d+)\]",snap["snapshot"]).group(1)
        call("click","@"+ref)
        evaluate("window.frameHit",True)
        call("frame","main")
        evaluate("document.title","Browser command lab")
        call("click","@"+ref,fail=True)
        call("network","route","*file.txt","--abort")
        evaluate("fetch('/file.txt').then(()=>false).catch(()=>true)",True)
        call("network","unroute","*file.txt")
        evaluate("fetch('/file.txt').then(r=>r.ok)",True)
        call("network","route","*file.txt*","--body",'{"mock":true}',"--resource-type","xhr")
        evaluate("fetch('/file.txt?mock=1').then(r=>r.json()).then(v=>v.mock)",True)
        call("network","unroute")
        evaluate("fetch('/file.txt?mock=2').then(r=>r.text()).then(v=>v.includes('original')||v.length>0)",True)
        call("profiler","start")
        evaluate("Array.from({length:10000},(_,i)=>i).length",10000)
        cpu=pathlib.Path(temp)/"cpu.json";call("profiler","stop",str(cpu))
        assert json.loads(cpu.read_text())["nodes"]
        call("trace","start");call("click","#hover");trace=pathlib.Path(temp)/"trace.json";call("trace","stop",str(trace))
        assert json.loads(trace.read_text())["traceEvents"]
        url=call("get","cdp-url")["cdp-url"]
        call("connect",url,name="attached")
        assert call("get","title",name="attached")["title"]=="Browser command lab"
        call("close",name="attached")
        assert call("get","title")["title"]=="Browser command lab"
        result=call("batch",'eval "1+1"',"get title")
        assert result["results"][0]["data"]["result"]==2
        result=call("batch",'eval "1+1"',"not-a-command",'eval "2+2"',"--bail",fail=True)
        assert len(result["results"])==2
        call("connect","http://192.0.2.5:9222",name="unsafe",fail=True)
        call("open",base+"/index.html",name="policy",code=False)
        call("eval","document.title",name="policy",fail=True,code=False)
        call("wait","--fn","true",name="policy",fail=True,code=False)
        call("storage","local","set","safe","yes",name="policy",code=False)
    finally:
        for s in ["attached","policy","default"]:
            call("close",name=s)
        server.shutdown()
