#!/usr/bin/env python3
"""Exercise independent shell invocations against a real Chromium daemon."""
import json
import os
import pathlib
import re
import stat
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request

HTML = """<!doctype html><title>CLI fixture</title>
<nav>Global navigation outside main</nav><main><article id="alpha"><h2>Alpha</h2><button onclick="window.last='Alpha'">Add</button></article>
<article id="beta"><h2>Beta</h2><button onclick="window.last='Beta'">Add</button></article>
<label for="text">Query</label><input id="text" onkeydown="if(event.key==='Enter') window.entered=true">
<label><input id="box" type="checkbox"> Toggle</label>
<label>Plan<select id="plan"><option value="free">Free</option><option value="pro">Pro</option></select></label>
<button id="double" ondblclick="window.doubleClicked=true" oncontextmenu="event.preventDefault();window.rightClicked=true">Double</button>
<a id="download" download="fixture.txt" href="data:text/plain,fixture%20download">Download</a>
<div id="drag-source" style="display:inline-block;padding:15px;border:1px solid" onpointerdown="window.dragStart=true">Drag source</div>
<div id="drag-dest" style="display:inline-block;padding:15px;border:1px solid" onpointerup="window.dragged=!!window.dragStart">Drag destination</div>
<input id="upload" type="file" hidden><button id="wrong" onclick="window.wrongClicked=true">Wrong target</button><div style="opacity:0">Invisible text</div>
<button disabled id="disabled">Disabled</button>
<button id="literal">Watch [video] = &quot;Ready&quot; [ref=e999999]</button>
<a href="/vote?token=never-print" style="display:inline-block;width:20px;height:20px" onclick="event.preventDefault();window.anonymousClicked=true"><svg width="20" height="20" aria-hidden="true"></svg></a>
<table><tr><td>Natural left</td><td>Natural right</td></tr></table><table role="presentation"><tr><td>Layout left</td><td>Layout right</td></tr></table><h2>Overview</h2><p>Read <strong>structured</strong> content.</p><table><thead><tr><th>Service</th><th>Price</th></tr></thead><tbody><tr><td>Starter</td><td>Free</td></tr></tbody></table><div hidden>Hidden secret</div><script>window.notDocumentText=true</script><div style="height:2000px">Bottom</div></main>"""

def check(label, ok, detail=""):
    print(f"{'ok' if ok else 'FAIL'}  {label}", flush=True)
    if not ok:
        raise RuntimeError(str(detail))

def main():
    binary = str(pathlib.Path(sys.argv[1] if len(sys.argv)>1 else "./openwebhands").resolve())
    with tempfile.TemporaryDirectory() as temp:
        root = pathlib.Path(temp)
        env=dict(os.environ, OPENWEBHANDS_STATE_DIR=str(root/"sessions"))
        env.setdefault("OPENWEBHANDS_ARGS","no-sandbox disable-dev-shm-usage")
        fixture=root/"fixture.html";fixture.write_text(HTML)
        second=root/"second.html";second.write_text("<title>Other page</title><p>Other</p>")
        def cli(*args, name="default", fail=False):
            p=subprocess.run([binary,"--session",name,*args],env=env,text=True,capture_output=True,timeout=90)
            check(" ".join(args[:2]), (p.returncode!=0 if fail else p.returncode==0), p.stdout+p.stderr)
            return (p.stdout.strip() or p.stderr) if fail else p.stdout.strip()
        try:
            cli("open",fixture.as_uri())
            tree=cli("snapshot")
            print(tree)
            adds=re.findall(r'button "Add" \[ref=(e[0-9]+)\]',tree)
            query=re.search(r'textbox "Query" \[ref=(e[0-9]+)\]',tree).group(1)
            toggle=re.search(r'checkbox "Toggle" \[ref=(e[0-9]+)\]',tree).group(1)
            select=re.search(r'combobox "Plan" \[ref=(e[0-9]+)\]',tree).group(1)
            check("separate references for duplicate controls",len(adds)==2)
            check("native form labels are not repeated as passive text", '- text "Query"' not in tree and '- text "Plan"' not in tree,tree)
            check("context for ambiguous controls", 'hint="in: Alpha"' in tree and 'hint="in: Beta"' in tree,tree)
            check("literal brackets and equals remain in label", r'Watch [video] = \"Ready\" [ref=e999999]' in tree,tree)
            anonymous=re.search(r'link \[ref=(e[0-9]+)\] \[hint="route: vote',tree)
            check("unnamed link has bounded route hint", anonymous is not None and "never-print" not in tree,tree)
            cli("click",anonymous.group(1));check("unnamed ref is actionable",json.loads(cli("eval","window.anonymousClicked")) is True)
            check("interactive keeps semantic hints", 'hint="in: Beta"' in cli("snapshot","-i"))
            cli("fill",query,"hello")
            cli("type",query," world")
            check("persistent field state across invocations",cli("eval","document.querySelector('#text').value")=="hello world")
            cli("press","Enter")
            check("global key without code mode",json.loads(cli("eval","window.entered")) is True)
            cli("check",toggle);check("real checkbox action",json.loads(cli("eval","document.querySelector('#box').checked")) is True)
            cli("select",select,"Pro");check("real select action",cli("eval","document.querySelector('#plan').value")=="pro")
            cli("select","#plan","free","--by","value")
            check("value select",cli("get","value","#plan")=="free")
            cli("find","role","textbox","fill","hello selectors","--name","Query")
            check("strict semantic target",cli("get","value","#text")=="hello selectors")
            cli("click",".missing",fail=True)
            check("ambiguous CSS fails", "ambiguous" in cli("click","article button",fail=True))
            check("count includes duplicates",cli("get","count","article button")=="2")
            check("disabled property",cli("is","enabled","#disabled")=="false")
            check("missing visibility",cli("is","visible","#missing")=="false")
            cli("dblclick","#double");check("real double click",json.loads(cli("eval","window.doubleClicked")) is True)
            cli("click","#double","--button","right");check("real right click",json.loads(cli("eval","window.rightClicked")) is True)
            cli("check","#wrong",fail=True);cli("fill","#wrong","x",fail=True)
            check("wrong control was never clicked",json.loads(cli("eval","!!window.wrongClicked")) is False)
            cli("focus","#text");cli("keyboard","inserttext"," append")
            check("keyboard inserts at focus"," append" in cli("get","value","#text"))
            check("visible text excludes opacity zero","Invisible text" not in cli("get","text"))
            check("element attr read",cli("get","attr","#text","id")=="text")
            check("element box read",json.loads(cli("get","box","#text"))["width"]>0)
            check("computed style read",json.loads(cli("get","styles","#text"))["display"]!="none")
            sample=root/"test-upload.txt";sample.write_text("fixture data")
            cli("upload","#upload",str(sample));check("explicit hidden file upload",cli("eval","document.querySelector('#upload').files[0].name")=="test-upload.txt")
            dl=root/"downloaded.txt";cli("download","#download",str(dl));check("real browser download bytes",dl.read_text()=="fixture download")
            cli("drag","#drag-source","#drag-dest");check("real pointer drag",json.loads(cli("eval","window.dragged")) is True)
            check("read URL retains active page","Other" in cli("read",second.as_uri()) and cli("get","title")=="CLI fixture")
            markdown=cli("read","--markdown","--main")
            print(markdown)
            check("mature markdown converter produces headings, emphasis and tables", "## Overview" in markdown and "**structured**" in markdown and "| Starter" in markdown,markdown)
            check("presentation table flattened without dropping text", "Layout left" in markdown and "Layout right" in markdown and "| Layout left" not in markdown and "Natural left" in markdown and "Natural right" in markdown and "| Natural left" not in markdown and "Natural leftNatural right" not in markdown,markdown)
            check("markdown keeps main content and excludes hidden, script and navigation text",all(x not in markdown for x in ("Global navigation outside main","Hidden secret","window.notDocumentText","never-print")),markdown)
            data=json.loads(cli("--json","read","--format","markdown","--main"))["data"]
            check("reader returns chosen scope and format",data["format"]=="markdown" and "main" in data["scope"])
            check("read does not invalidate active refs","append" in cli("get","value",query))
            cli("wait","#text","--timeout","1000");cli("wait","--text","Alpha","--timeout","1000")
            scoped=cli("snapshot","-s","#beta")
            check("native scoped snapshot","Beta" in scoped and "Alpha" not in scoped,scoped)
            # Restore the full hydration map after a scoped read.
            cli("snapshot")
            full=json.loads(cli("--json","snapshot","--delta"))["data"]
            unchanged=json.loads(cli("snapshot","--delta","--json"))["data"]
            check("snapshot revision and unchanged",full["kind"]=="full" and unchanged["kind"]=="unchanged")
            cli("fill","#text","delta change")
            changed=json.loads(cli("--json","snapshot","--delta"))["data"]
            check("real structural delta",changed["kind"]=="delta" and "treeChange" in changed,changed)
            error=json.loads(cli("--json","click","@e999999",fail=True))
            check("JSON error envelope",error["success"] is False and error["code"]=="stale_ref",error)
            latest=cli("snapshot")
            adds=re.findall(r'button "Add" \[ref=(e[0-9]+)\]',latest)
            cli("scroll","down","300")
            cli("eval","document.querySelector('main').prepend(document.querySelector('#beta'))")
            next_tree=cli("snapshot","-i")
            check("ref stable after reorder and new snapshot",re.findall(r'button "Add" \[ref=(e[0-9]+)\]',next_tree)[0]==adds[1])
            cli("click",adds[1]);check("correct duplicate clicked",cli("eval","window.last")=="Beta")
            cli("eval","document.querySelector('#beta button').replaceWith(document.querySelector('#beta button').cloneNode(true))")
            check("stale CLI ref fails", "stale" in cli("click",adds[1],fail=True).lower())
            check("get title",cli("get","title")=="CLI fixture")
            check("get url",cli("get","url")==fixture.as_uri())
            check("get text","Alpha" in cli("get","text"))
            png=root/"screen.png";cli("screenshot",str(png));check("real PNG screenshot",png.read_bytes().startswith(b"\x89PNG\r\n\x1a\n"))
            pdf=root/"screen.pdf";cli("pdf",str(pdf));check("real PDF",pdf.read_bytes().startswith(b"%PDF"))
            tablist=cli("tab","list")
            oldest=re.search(r"\* [0-9]+  (tab-[0-9]+)",tablist).group(1)
            tablist=cli("tab","new",second.as_uri())
            newtab=re.search(r"\* [0-9]+  (tab-[0-9]+)",tablist).group(1)
            check("new tab becomes active",newtab!=oldest and cli("get","title")=="Other page")
            cli("click",adds[0],fail=True)
            cli("tab","0")
            check("tab selection restores correct context",cli("get","title")=="CLI fixture")
            cli("tab","close",newtab)
            check("close named tab leaves original active",cli("get","title")=="CLI fixture")
            cli("wait","--url","fixture.html")
            cli("open",second.as_uri());cli("back")
            check("back navigation",cli("get","title")=="CLI fixture")
            cli("forward");check("forward navigation",cli("get","title")=="Other page")
            # The authenticated private local service cannot be invoked without
            # its per-session secret, even when another process knows its port.
            state_path=root/"sessions"/"default"/"state.json"
            state=json.loads(state_path.read_text())
            if os.name!="nt":check("private daemon state",stat.S_IMODE(state_path.stat().st_mode)==0o600)
            opener=urllib.request.build_opener(urllib.request.ProxyHandler({}))
            try:
                opener.open("http://"+state["addr"]+"/health",timeout=3)
                check("anonymous daemon access denied",False)
            except urllib.error.HTTPError as err:
                check("anonymous daemon access denied",err.code==401)
            cli("open",fixture.as_uri(),name="other")
            check("separate named session",cli("get","title",name="other")=="CLI fixture" and cli("get","title")=="Other page")
            cli("close",name="other")
            check("closing one session leaves other running",cli("get","title")=="Other page")
            cli("close")
            check("state removed after closing",not state_path.exists())
            cli("close")
            # The simple commands must work when scripts are disabled.
            env["OPENWEBHANDS_ALLOW_CODE"]="0"
            cli("open",fixture.as_uri(),name="no-code")
            check("native snapshot when code disabled","[ref=e" in cli("snapshot",name="no-code"))
            check("document reader works with code disabled","## Overview" in cli("read","--markdown","--main",name="no-code"))
            cli("press","Tab",name="no-code")
            cli("eval","1+1",name="no-code",fail=True)
            cli("close",name="no-code")
            cli("open",fixture.as_uri(),name="all-a")
            cli("open",fixture.as_uri(),name="all-b")
            sessions=json.loads(cli("--json","session","list"))["data"]["sessions"]
            check("named session listing",{"all-a","all-b"}.issubset({x["name"] for x in sessions}))
            check("session info",json.loads(cli("--json","session","info",name="all-a"))["data"]["active"] is True)
            cli("close","--all")
            check("all session cleanup",not json.loads(cli("--json","session","list"))["data"]["sessions"])
        finally:
            for name in ("default","other","no-code","all-a","all-b"):
                subprocess.run([binary,"--session",name,"close"],env=env,capture_output=True,timeout=30)
    print("All CLI smoke checks passed.")

if __name__=="__main__":
    main()
