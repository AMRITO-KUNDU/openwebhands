#!/usr/bin/env python3
"""Real-browser regressions for action results, modal blocking and tab recovery."""
import importlib.util
import json
import os
import pathlib
import re
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

spec = importlib.util.spec_from_file_location("mcp_smoke", pathlib.Path(__file__).with_name("mcp-smoke.py"))
mod = importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)

HOME = b"""<!doctype html><title>Navigation fixture</title><main>
<a href="/product" target="_blank" rel="noopener">Product details</a>
<button onclick="setTimeout(()=>window.open('/product','_blank'),450)">Delayed popup</button>
<button onclick="document.getElementById('dialog').showModal()">Show dialog</button>
<button id="under" onclick="document.getElementById('status').textContent='wrong'">Underlying action</button>
<output id="status">No action</output>
<dialog id="dialog" aria-label="Consent options"><button onclick="this.parentNode.close()">Dismiss consent</button></dialog>
</main>"""
PARTIAL = b"""<!doctype html><title>Pointer fixture</title><button style="position:absolute;left:40px;top:40px;width:240px;height:60px" onclick="document.getElementById('result').textContent='Partially exposed clicked'">Partly covered</button><div aria-label="Centre cover" style="position:absolute;left:140px;top:40px;width:40px;height:60px;background:gray;z-index:1"></div><output id="result" style="position:absolute;top:120px">Not clicked</output><button style="position:absolute;left:40px;top:170px;width:240px;height:60px" onclick="document.getElementById('result').textContent='WRONG'">Fully covered</button><div aria-label="Privacy overlay" style="position:absolute;left:40px;top:170px;width:240px;height:60px;background:gray;z-index:1"></div>"""
PRODUCT = b"<!doctype html><title>Product detail</title><main><h1>Product details</h1><p>Price 19</p></main>"


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.startswith("/product"):
            body, status = PRODUCT, 200
        elif self.path=="/pointer":
            body,status=PARTIAL,200
        elif self.path == "/error":
            body, status = b"<!doctype html><title>Service temporarily unavailable</title><p>Unavailable</p><iframe src='/product'></iframe>", 503
        else:
            body, status = HOME, 200
        self.send_response(status)
        self.send_header("Content-Type", "text/html")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self,*args):
        pass


def ref(tree, name, cli=False):
    pattern = r'\[ref=(e\d+)\]' if cli else r'\[([\d-]+)\]'
    for line in tree.splitlines():
        if name in line:
            m = re.search(pattern,line)
            if m:
                return m.group(1)
    raise AssertionError(f"no ref for {name!r}: {tree[:1000]}")


def main():
    binary = str(pathlib.Path(sys.argv[1]).resolve())
    server = ThreadingHTTPServer(("127.0.0.1",0),Handler)
    threading.Thread(target=server.serve_forever,daemon=True).start()
    url = f"http://127.0.0.1:{server.server_port}"
    with tempfile.TemporaryDirectory() as tmp:
        env = dict(os.environ, OPENWEBHANDS_STATE_DIR=tmp, OPENWEBHANDS_ALLOW_CODE="0")
        env.setdefault("OPENWEBHANDS_ARGS","no-sandbox disable-dev-shm-usage")
        def cli(*args, ok=True, as_json=False):
            p=subprocess.run([binary,*args],env=env,text=True,capture_output=True,timeout=60)
            mod.check("CLI " + " ".join(args[:2]),p.returncode==0 if ok else p.returncode!=0,p.stdout+p.stderr)
            return json.loads(p.stdout) if as_json else p.stdout+p.stderr
        try:
            cli("open",url)
            tree=cli("snapshot")
            target=ref(tree,'link "Product details"',True)
            cli("click","@"+target)
            actual=cli("get","url")
            mod.check("CLI target=_blank rel=noopener adopted", "/product" in actual, actual)
            mod.check("CLI product body observed", "Price 19" in cli("snapshot"))
            cli("open",url)
            tree=cli("snapshot")
            cli("click","@"+ref(tree,'button "Delayed popup"',True))
            time.sleep(.7)
            mod.check("CLI delayed popup adopted","/product" in cli("get","url"))
            cli("open",url+"/error")
            g=cli("--json","open",url+"/error",as_json=True)
            observed=g["data"]["observation"]
            mod.check("CLI HTTP 503, not iframe 200",observed["http_status"]==503 and observed["document_state"]=="http_error",observed)
            cli("open",url)
            tree=cli("snapshot")
            covered=ref(tree,'button "Underlying action"',True)
            cli("click","@"+ref(tree,'button "Show dialog"',True))
            out=cli("click","@"+covered,ok=False)
            mod.check("CLI refuses modal-covered action", "stale" in out or "not" in out,out)
            tree=cli("snapshot")
            mod.check("CLI accessible active modal", "Dismiss consent" in tree,tree)
            cli("click","@"+ref(tree,'button "Dismiss consent"',True))
            mod.check("CLI no covered action dispatched","No action" in cli("snapshot"))
            cli("open",url+"/pointer")
            tree=cli("snapshot")
            cli("click","@"+ref(tree,'button "Partly covered"',True))
            mod.check("CLI real click on exposed region","Partially exposed clicked" in cli("snapshot"))
            tree=cli("snapshot")
            denied=cli("click","@"+ref(tree,'button "Fully covered"',True),ok=False)
            mod.check("CLI identifies real blocker","Privacy overlay" in denied,denied)
            mod.check("CLI fully covered control not dispatched","WRONG" not in cli("snapshot"))
        finally:
            cli("close","--all")
        client=mod.Client([binary,"mcp"],extra_env=env)
        try:
            client.send_raw("initialize",{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"navigation-smoke","version":"1"}})
            client.notify("notifications/initialized")
            g=client.call("run",{"op":"goto","url":url})
            mod.check("MCP navigation observes HTTP 200",g["observation"]["http_status"]==200,g)
            tree=client.call("snapshot")
            id=ref(tree,"link: Product details")
            link=client.call("run",{"op":"get-href","id":id})
            mod.check("MCP code-free href",link["href"]=="/product",link)
            click=client.call("run",{"op":"click","id":id})
            mod.check("MCP explicit outcome, no task-success claim",click["observation"]["outcome"]=="unverified",click)
            tree=client.call("snapshot")
            mod.check("MCP popup product verified","Price 19" in tree,tree)
            tabs=client.call("run",{"op":"tab-new","url":url})["tabs"]
            mod.check("MCP explicit tab new",len(tabs)==2,tabs)
            first=tabs[0]["id"]
            selected=client.call("run",{"op":"tab-select","id":first})["tabs"]
            mod.check("MCP tab switch",any(t["id"]==first and t["active"] for t in selected),selected)
            closed=client.call("run",{"op":"tab-close","id":first})["tabs"]
            mod.check("MCP tab close",len(closed)==1,closed)
            g=client.call("run",{"op":"goto","url":url+"/error"})
            mod.check("MCP 503 explicit status",g["observation"]["http_status"]==503 and g["observation"]["document_state"]=="http_error",g)
        finally:
            client.close()
    server.shutdown()

if __name__=="__main__":
    main()
