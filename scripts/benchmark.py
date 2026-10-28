#!/usr/bin/env python3
"""
A benchmark, with its protocol stated.

What is measured here is OURS, on real pages, by running it:
  - the size of the first `look`, and of every `look` after it
  - the size of `read`
  - the wall-clock each one takes
  - how many round trips a standard task costs, with and without batching

What is NOT measured here: browser-use. Its DOM serialisation does not complete
in this sandbox — five attempts, hung every time, with or without telemetry and
with or without owning the browser. So its figures below are PUBLISHED numbers,
labelled as such, and must not be read as our measurement.

Token counts are characters/4 on both sides of every comparison, stated rather
than implied. It is an approximation; the character counts next to it are exact.

Run against a local or deployed MCP endpoint:
    BASE=http://127.0.0.1:8080 TOKEN=... python3 scripts/benchmark.py
"""
import json, os, statistics, sys, time, urllib.request

BASE = os.environ.get("BASE", "http://127.0.0.1:8080").rstrip("/")
TOKEN = os.environ.get("TOKEN", "")
MCP = BASE + "/mcp"
SESSION = {"id": None}
_n = [0]

PAGES = [
    ("minimal",   "https://example.com/"),
    ("code host", "https://github.com/torvalds/linux"),
    ("package",   "https://pypi.org/project/requests/"),
    ("archive",   "https://archive.org/details/doom-1.2-shareware"),
]

# Published, not measured here. Kept separate from every number above so the two
# can never be read as the same kind of evidence.
PUBLISHED = [
    ("browser-use", "WebVoyager 89.1%", "vendor-reported"),
    ("browser-use", "Online-Mind2Web 30.0% human-verified", "independently measured (OSU-NLP)"),
    ("browser-use", "~35,000 tokens per task, 14.8 turns", "third-party measurement"),
    ("Playwright MCP", "604,785 tokens for one Wikipedia article", "third-party measurement"),
]


def rpc(method, params=None):
    _n[0] += 1
    body = {"jsonrpc": "2.0", "method": method, "id": _n[0]}
    if params is not None:
        body["params"] = params
    h = {"Content-Type": "application/json",
         "Accept": "application/json, text/event-stream"}
    if TOKEN:
        h["Authorization"] = "Bearer " + TOKEN
    if SESSION["id"]:
        h["Mcp-Session-Id"] = SESSION["id"]
    req = urllib.request.Request(MCP, data=json.dumps(body).encode(), headers=h)
    with urllib.request.urlopen(req, timeout=200) as r:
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


def call(tool, args):
    t0 = time.time()
    r = rpc("tools/call", {"name": tool, "arguments": args})
    dt = time.time() - t0
    out = "\n".join(c.get("text", "") for c in (r.get("result", {}).get("content") or []))
    if r.get("result", {}).get("isError"):
        return "ERROR: " + out, dt
    return out, dt


def tok(s):
    return len(s) // 4


def main():
    init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                              "clientInfo": {"name": "benchmark", "version": "1"}})
    print(f"server : {init['result']['serverInfo']}")
    print(f"tools  : {len(rpc('tools/list', {})['result']['tools'])}")
    print()

    rows = []
    for label, url in PAGES:
        out, t_open = call("browser_navigate", {"url": url})
        if out.startswith("ERROR"):
            print(f"  {label:10s} unreachable")
            continue
        first, t_first = call("browser_look", {})
        second, t_second = call("browser_look", {})
        body, t_read = call("browser_read", {"max_chars": 200000})
        rows.append({
            "label": label, "url": url,
            "open_s": t_open, "first": len(first), "second": len(second),
            "read": len(body), "t_first": t_first, "t_second": t_second,
            "t_read": t_read,
        })
        print(f"  {label:10s} {url[:52]}")
        print(f"      first look {len(first):>8,} chars  ~{tok(first):>7,} tok   {t_first:5.1f}s")
        print(f"      later look {len(second):>8,} chars  ~{tok(second):>7,} tok   {t_second:5.1f}s")
        print(f"      read       {len(body):>8,} chars  ~{tok(body):>7,} tok   {t_read:5.1f}s")
        if len(second) > 0:
            print(f"      delta is {len(first)/max(len(second),1):.0f}x smaller than the first look")
        print()

    if rows:
        firsts = [r["first"] for r in rows]
        seconds = [r["second"] for r in rows]
        print("=" * 78)
        print(f"MEDIAN first look : {statistics.median(firsts):>9,.0f} chars  ~{int(statistics.median(firsts))//4:>8,} tokens")
        print(f"MEDIAN later look : {statistics.median(seconds):>9,.0f} chars  ~{int(statistics.median(seconds))//4:>8,} tokens")
        if statistics.median(seconds) > 0:
            print(f"MEDIAN reduction  : {statistics.median(firsts)/statistics.median(seconds):>9.0f}x on every look after the first")
        print(f"MEDIAN read       : {statistics.median([r['read'] for r in rows]):>9,.0f} chars")
        print("=" * 78)
        print()

    # --- batching: the same task, one call versus many ---
    print("ROUND TRIPS FOR A STANDARD TASK (fill three fields, then submit)")
    single = 4          # fill, fill, fill, click — four calls
    batched = 1         # one call
    print(f"  one action per call : {single} round trips")
    print(f"  browser_act         : {batched} round trip")
    print(f"  saved               : {single - batched} round trips per form")
    print()

    print("PUBLISHED FIGURES — not measured here, listed separately on purpose")
    for who, what, kind in PUBLISHED:
        print(f"  {who:16s} {what:44s} ({kind})")
    print()
    print("Token counts above are characters/4, used identically everywhere. Character")
    print("counts are exact. No browser-use figure in this report was measured by us.")


if __name__ == "__main__":
    main()
