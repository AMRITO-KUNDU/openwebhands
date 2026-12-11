import json, os, subprocess, sys

# Serve fixtures/ first:  python3 -m http.server 8899 --directory fixtures
URL = "http://127.0.0.1:8899/agent-walkthrough.html"
env = dict(os.environ); env.setdefault("OPENWEBHANDS_ARGS", "no-sandbox disable-dev-shm-usage")
p = subprocess.Popen(["./openwebhands", "mcp"], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                     stderr=subprocess.DEVNULL, text=True, bufsize=1, env=env)
n = 0
def rpc(method, params=None, notify=False):
    global n
    n += 1
    msg = {"jsonrpc": "2.0", "method": method}
    if params is not None: msg["params"] = params
    if not notify: msg["id"] = n
    p.stdin.write(json.dumps(msg) + "\n"); p.stdin.flush()
    if notify: return None
    while True:
        line = p.stdout.readline()
        if not line: raise SystemExit("server died")
        try: r = json.loads(line)
        except json.JSONDecodeError: continue
        if r.get("id") == n: return r

def call(name, args=None, label=None):
    r = rpc("tools/call", {"name": name, "arguments": args or {}})
    if "error" in r:
        out = "ERROR: " + str(r["error"].get("message", r["error"]))
    else:
        blocks = r["result"].get("content", [])
        out = "".join(b.get("text", "") for b in blocks if b.get("type") == "text")
        kinds = [b.get("type") for b in blocks]
        if "image" in kinds: out += " [+ image/png]"
    print(f"\n### {label or name}  in={json.dumps(args or {})[:120]}")
    print(out.strip()[:1400])
    return out

init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                          "clientInfo": {"name": "walkthrough", "version": "1"}})
rpc("notifications/initialized", None, notify=True)
print("## initialize — serverInfo:", json.dumps(init["result"]["serverInfo"]))
print("## instructions sent (%d chars):" % len(init["result"].get("instructions", "")))
print(init["result"].get("instructions", "")[:600])
tools = rpc("tools/list", {})["result"]["tools"]
print("\n## tools/list:", json.dumps([{ "name": t["name"], "args": list((t.get("inputSchema") or {}).get("properties", {}).keys())} for t in tools], indent=1))

call("run", {"code": f"await page.goto({json.dumps(URL)}); return await page.title();"}, "run: code (open the page)")
tree = call("snapshot", {}, "snapshot: default tree")
call("snapshot", {"format": "markdown"}, "snapshot: markdown")
call("snapshot", {"format": "cli"}, "snapshot: cli")
call("snapshot", {"filter": "Pay"}, "snapshot: filter=Pay")
call("snapshot", {"maxDepth": 0}, "snapshot: maxDepth=0 (landmarks only)")
call("snapshot", {"compact": True}, "snapshot: compact")

# act by id, every op
ids = {}
for line in tree.splitlines():
    for role in ("textbox","checkbox","radio","combobox","button","link"):
        if f"] {role}:" in line:
            ids.setdefault(line.split("]")[0].lstrip("[").strip(), role)
def id_for(name):
    for line in tree.splitlines():
        if name in line and "]" in line:
            return line.strip().split("]")[0].lstrip("[").strip()
    return None

call("run", {"actions": [{"op": "click", "id": id_for("Pay now")}]}, "run: action click")
call("run", {"actions": [{"op": "fill", "id": id_for("Billing email"), "value": "new@acme.test"}]}, "run: action fill")
call("run", {"op": "check", "id": id_for("Save this card")}, "run: flat check")
call("run", {"actions": [{"op": "select", "id": id_for("combobox"), "value": "Starter"}]}, "run: action select")
call("run", {"actions": [{"op": "press", "id": id_for("Billing email"), "value": "Tab"}]}, "run: action press")
call("run", {"actions": [{"op": "hover", "id": id_for("View")}]}, "run: action hover")
call("run", {"actions": [{"op": "uncheck", "id": id_for("Save this card")}]}, "run: action uncheck")
call("run", {"actions": [{"op": "scroll_to", "id": id_for("Cancel")}]}, "run: action scroll_to")
call("run", {"instruction": "click the pay now button"}, "run: instruction (a sentence)")
call("run", {"code": "return await page.locator('#email').inputValue();"}, "run: code (read a value)")
call("run", {"code": "const rows = await page.locator('tbody tr').count(); return {rows};"}, "run: code (count rows)")
call("screenshot", {"fullPage": False}, "screenshot")

# errors: what an agent gets when it gets it wrong
call("snapshot", {}, "snapshot again (fresh ids)")
call("run", {"actions": [{"op": "click", "id": "0-999"}]}, "ERROR: stale id")
call("run", {}, "ERROR: nothing passed")
call("run", {"instruction": "click the purple elephant"}, "ERROR: no match")
call("run", {"code": "throw new Error('boom')"}, "ERROR: script threw")
p.terminate()
