#!/usr/bin/env python3
"""
Drive a DEPLOYED openwebhands through a real multi-step task, over MCP.

Nothing here knows a ref, a selector or a CSS path in advance. Every step reads
the page the way a person would and picks its target by name — which is the whole
claim being tested. When a name is ambiguous it uses the candidates, which is the
contract an agent is meant to follow.

Task: open an AI text detector, paste text into it, submit it, read the verdict.
"""
import json, os, re, sys, urllib.request

BASE = os.environ.get("BASE", "").rstrip("/")
TOKEN = os.environ.get("TOKEN", "")
MCP = BASE + "/mcp"
SESSION = {"id": None}
_n = [0]

SAMPLE = (
    "I walked to the market this morning and bought three oranges. "
    "The bus was late again, so I read a book on the bench outside. "
    "Later I called my sister and we talked about the weather for a while. "
) * 4

# Ordered lightest-first: heavy JS apps on a 1 GB container are what killed the
# first run, and that is a memory question, not a browser question.
SITES = [
    ("Editpad",  "https://www.editpad.org/tool/ai-content-detector"),
    ("Scribbr",  "https://www.scribbr.com/ai-detector/"),
    ("Smodin",   "https://smodin.io/ai-detector"),
    ("GPTZero",  "https://gptzero.me/"),
]

def rpc(method, params=None):
    _n[0] += 1
    body = {"jsonrpc": "2.0", "method": method, "id": _n[0]}
    if params is not None:
        body["params"] = params
    h = {"Content-Type": "application/json",
         "Accept": "application/json, text/event-stream",
         "Authorization": "Bearer " + TOKEN}
    if SESSION["id"]:
        h["Mcp-Session-Id"] = SESSION["id"]
    req = urllib.request.Request(MCP, data=json.dumps(body).encode(), headers=h)
    with urllib.request.urlopen(req, timeout=240) as r:
        sid = r.headers.get("Mcp-Session-Id")
        if sid:
            SESSION["id"] = sid
        raw = r.read().decode()
    if raw.lstrip().startswith(("event:", "data:")):
        for line in raw.splitlines():
            if line.startswith("data:"):
                raw = line[5:].strip()
                break
    return json.loads(raw) if raw.strip() else None

def call(tool, args, _tries=2):
    try:
        return _call(tool, args)
    except Exception as e:
        if "502" in str(e) and _tries > 1:
            import time as _t
            print("      (502 — retrying once)", flush=True)
            _t.sleep(8)
            return call(tool, args, _tries - 1)
        raise

def _call(tool, args):
    r = rpc("tools/call", {"name": tool, "arguments": args})
    if not r or "error" in r:
        return "ERROR: " + str((r or {}).get("error", "no response"))[:200]
    out = "\n".join(c.get("text", "") for c in (r.get("result", {}).get("content") or []))
    if r.get("result", {}).get("isError"):
        return "ERROR: " + out
    return out

def step(label, tool, args, lines=1):
    out = call(tool, args)
    shown = [l for l in out.splitlines() if l.strip()][:lines]
    print(f"  {label:32s} {shown[0][:92] if shown else '(nothing)'}", flush=True)
    return out

def act(tool, target, extra=None):
    """Try by name; if refused, take the first candidate — the agent's contract."""
    args = {"target": target}
    if extra:
        args.update(extra)
    out = call(tool, args)
    if not out.startswith("ERROR") or "matches" not in out:
        return out
    cands = re.findall(r'\[(\d+)\]\s+\w+\s+"([^"]*)"', out)
    if not cands:
        return out
    print(f"      refused ({len(cands)} candidates) -> taking [{cands[0][0]}]", flush=True)
    a = {"handle": cands[0][0]}
    if extra:
        a.update(extra)
    return call(tool, a)

def first(text, pattern):
    for line in text.splitlines():
        m = re.search(pattern, line)
        if m:
            return m.group(1)
    return None

def attempt(name, url):
    print(f"\n=== {name}  {url} ===", flush=True)
    nav = step("1. navigate", "browser_navigate", {"url": url})
    if nav.startswith("ERROR"):
        return False
    view = step("2. look at the page", "browser_look", {}, lines=3)

    box = first(view, r'(?:textbox|searchbox)\s+"([^"]*)"')
    if not box:
        print("      no text input on this page", flush=True)
        return False
    print(f'      text input: "{box}"', flush=True)

    out = act("browser_fill", box, {"value": SAMPLE})
    print(f"  {'3. paste the text':32s} {out.strip()[:92]}", flush=True)
    if out.startswith("ERROR"):
        return False

    btn = None
    for line in view.splitlines():
        m = re.search(r'button\s+"([^"]*)"', line)
        if m and re.search(r"detect|analy|check|scan|human|submit|verify", m.group(1), re.I):
            btn = m.group(1)
            break
    if not btn:
        print("      no detect/analyse button found", flush=True)
        return False
    print(f'      button: "{btn}"', flush=True)

    out = act("browser_click", btn)
    print(f"  {'4. submit':32s} {out.strip()[:92]}", flush=True)
    if out.startswith("ERROR"):
        return False

    print("  waiting for a verdict...", flush=True)
    text = ""
    for i in range(12):
        import time as _t
        _t.sleep(5)
        text = call("browser_read", {"max_chars": 900})
        if re.search(r"\d{1,3}\s*%|human|generated|AI[- ]?written|likely", text, re.I):
            break
    print(f"  {'5. verdict':32s} {text.strip().replace(chr(10), ' ')[:92]}", flush=True)
    hit = re.search(r"(\d{1,3}\s*%\s*[^.\n]{0,40}|likely[^.\n]{0,60}|human[- ]written[^.\n]{0,40})", text, re.I)
    if hit:
        print(f"\n  >>> RESULT: {hit.group(0).strip()}", flush=True)
    return bool(hit)

def health():
    try:
        req = urllib.request.Request(BASE + "/healthz")
        with urllib.request.urlopen(req, timeout=30) as r:
            return r.read().decode().strip()
    except Exception as e:
        return f"unreachable: {str(e)[:80]}"

def main():
    print(f"target : {BASE}", flush=True)
    print(f"before : {health()}", flush=True)
    init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                              "clientInfo": {"name": "multistep", "version": "1"}})
    print(f"server : {init['result']['serverInfo']}", flush=True)
    tools = rpc("tools/list", {})["result"]["tools"]
    print(f"tools  : {len(tools)}", flush=True)

    done = False
    for name, url in SITES:
        try:
            if attempt(name, url):
                done = True
                break
        except Exception as e:
            print(f"      {name} failed: {str(e)[:160]}", flush=True)

    print(f"after  : {health()}", flush=True)
    print("\n" + ("MULTI-STEP TASK COMPLETED" if done else "NO SITE COMPLETED THE FLOW"), flush=True)
    sys.exit(0 if done else 1)

if __name__ == "__main__":
    main()
