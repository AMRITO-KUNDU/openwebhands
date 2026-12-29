#!/usr/bin/env python3
"""Actual MCP regression for browser-node identity and compact visibility."""
import importlib.util
import pathlib
import re
import sys
import tempfile
import time

spec = importlib.util.spec_from_file_location("mcp_smoke", pathlib.Path(__file__).with_name("mcp-smoke.py"))
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)
Client, check = smoke.Client, smoke.check

HTML = """<!doctype html><title>Reference fixture</title>
<main><article id="alpha"><h2>Alpha</h2><button onclick="window.last='Alpha'">Add</button></article>
<article id="beta"><h2>Beta</h2><button onclick="window.last='Beta'">Add</button></article>
<label for="query">Query</label><input id="query" type="search" placeholder="Search">
<button hidden>HiddenButton</button><div style="opacity:0"><button>TransparentButton</button></div>
<div aria-hidden="true"><button>AriaHiddenButton</button></div>
<dialog><button>ClosedDialogButton</button></dialog>
<iframe title="Embedded" srcdoc="<button onclick=&quot;parent.postMessage('frame-click','*')&quot;>FrameButton</button>"></iframe>
<script>window.addEventListener('message', e => window.frameMessage=e.data)</script>
</main>"""

def refs(tree):
    return re.findall(r"^\s*\[([0-9]+-[0-9]+)\] button: Add\b", tree, re.M)

def main():
    binary = sys.argv[1] if len(sys.argv) > 1 else "./openwebhands"
    client = Client([binary, "mcp"])
    try:
        client.send_raw("initialize", {"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"agent-ref-regression","version":"1"}})
        client.notify("notifications/initialized")
        with tempfile.TemporaryDirectory() as tmp:
            path = pathlib.Path(tmp) / "fixture.html"
            path.write_text(HTML)
            opened = client.call("run", {"op":"goto","url":path.as_uri()})
            check("simple navigation without code", opened.get("completed") == 1, opened)
            tree = client.call("snapshot")
            print(tree)
            ids = refs(tree)
            check("duplicate buttons both represented", len(ids) == 2, tree)
            check("hidden, transparent, aria-hidden and closed-dialog controls omitted",
                  all(x not in tree for x in ["HiddenButton","TransparentButton","AriaHiddenButton","ClosedDialogButton"]),tree)
            check("native searchbox name", "searchbox: Query" in tree,tree)
            frame = re.search(r"\[([0-9]+-[0-9]+)\] button: FrameButton",tree)
            check("same-origin frame control present", frame is not None,tree)
            frame_click = client.call("run",{"op":"click","id":frame.group(1)})
            frame_result = None
            for _ in range(10):
                frame_result = client.call("run",{"code":"return window.frameMessage || null;"})
                if frame_result == "frame-click":
                    break
                time.sleep(0.1)
            check("frame control clicked",frame_click.get("completed")==1 and frame_result=="frame-click",(frame_click,frame_result))
            beta = ids[1]
            client.call("run", {"code":"document.querySelector('main').prepend(document.querySelector('#beta')); return true;"})
            result = client.call("run", {"op":"click","id":beta})
            check("moving an existing node preserves actual target", result.get("completed")==1 and client.call("run",{"code":"return window.last;"})=="Beta",result)
            next_tree = client.call("snapshot")
            check("references stay stable after a fresh snapshot", refs(next_tree)[0] == beta,next_tree)
            client.call("run",{"code":"const b=document.querySelector('#beta button'); b.replaceWith(b.cloneNode(true)); window.last='none'; return true;"})
            rejected = client.call_raw("run", {"op":"click","id":beta})
            check("replacement is rejected without misclick", ("error" in rejected or rejected.get("result",{}).get("isError")) and client.call("run",{"code":"return window.last;"})=="none",rejected)
            fresh = refs(client.call("snapshot"))[0]
            check("replacement receives a new ID",fresh != beta)
            result=client.call("run",{"op":"click","id":fresh})
            check("fresh reference recovers successfully",result.get("completed")==1 and client.call("run",{"code":"return window.last;"})=="Beta",result)
            client.call("run",{"code":"document.querySelector('#beta button').textContent='Remove'; window.last='none'; return true;"})
            rejected = client.call_raw("run",{"op":"click","id":fresh})
            check("changed accessible name rejects old ref", ("error" in rejected or rejected.get("result",{}).get("isError")) and client.call("run",{"code":"return window.last;"})=="none",rejected)
            renamed_tree=client.call("snapshot")
            renamed = re.search(r"\[([0-9]+-[0-9]+)\] button: Remove",renamed_tree)
            check("changed semantics receive a different reference",renamed is not None and renamed.group(1)!=fresh,renamed_tree)
            fresh=renamed.group(1)
            # A same-URL reload bypasses the transport URL guard; the loader must still reject.
            client.call("run",{"code":"await page.goto("+repr(path.as_uri())+"); return true;"})
            rejected = client.call_raw("run",{"op":"click","id":fresh})
            check("same-URL reload invalidates old ref", "error" in rejected or rejected.get("result",{}).get("isError"),rejected)
    finally:
        client.close()

if __name__ == "__main__":
    main()
