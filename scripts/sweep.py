#!/usr/bin/env python3
"""
A breadth sweep: how does this browser do across the famous sites of the web?

For each site: navigate, describe the page, read it, and look for something to act
on. Report time, sizes, and whether a bot wall got in the way.

The point is to find the edges honestly — one success proves the capability, a
sweep finds where it stops. A site that fails is a finding, not an embarrassment.

Runs against a deployment because a deployment has open internet. Set SITES to
override the list, or ONLY to run a subset by substring.
"""
import json, os, re, sys, time, urllib.request

BASE = os.environ.get("BASE", "").rstrip("/")
TOKEN = os.environ.get("TOKEN", "")
ONLY = os.environ.get("ONLY", "").strip().lower()
MCP = BASE + "/mcp"
SESSION = {"id": None}
_n = [0]

# Famous, and deliberately varied: search, reference, code, news, social, video,
# docs, shopping, government, maps, travel, education, finance, and a form.
SITES = [
    ("search",     "https://www.google.com/search?q=hello"),
    ("search",     "https://duckduckgo.com/?q=hello"),
    ("search",     "https://www.bing.com/search?q=hello"),
    ("search",     "https://search.brave.com/search?q=hello"),
    ("reference",  "https://en.wikipedia.org/wiki/Web_browser"),
    ("reference",  "https://www.britannica.com/technology/World-Wide-Web"),
    ("code",       "https://github.com/torvalds/linux"),
    ("code",       "https://gitlab.com/gitlab-org/gitlab"),
    ("code",       "https://stackoverflow.com/questions/11227809"),
    ("code",       "https://pypi.org/project/requests/"),
    ("code",       "https://www.npmjs.com/package/express"),
    ("news",       "https://www.bbc.com/news"),
    ("news",       "https://edition.cnn.com/"),
    ("news",       "https://www.nytimes.com/"),
    ("news",       "https://www.thehindu.com/"),
    ("news",       "https://www.reuters.com/"),
    ("social",     "https://news.ycombinator.com/"),
    ("social",     "https://www.reddit.com/r/programming/"),
    ("social",     "https://x.com/"),
    ("social",     "https://www.linkedin.com/"),
    ("video",      "https://www.youtube.com/watch?v=dQw4w9WgXcQ"),
    ("video",      "https://vimeo.com/"),
    ("docs",       "https://developer.mozilla.org/en-US/docs/Web/JavaScript"),
    ("docs",       "https://docs.python.org/3/library/asyncio.html"),
    ("docs",       "https://react.dev/learn"),
    ("docs",       "https://go.dev/doc/"),
    ("shop",       "https://www.amazon.com/dp/B08N5WRWNW"),
    ("shop",       "https://www.ebay.com/"),
    ("shop",       "https://www.flipkart.com/"),
    ("shop",       "https://www.etsy.com/"),
    ("gov",        "https://www.india.gov.in/"),
    ("gov",        "https://www.nasa.gov/"),
    ("gov",        "https://www.who.int/"),
    ("maps",       "https://www.openstreetmap.org/"),
    ("travel",     "https://www.booking.com/"),
    ("travel",     "https://www.makemytrip.com/"),
    ("edu",        "https://www.coursera.org/"),
    ("edu",        "https://www.khanacademy.org/"),
    ("finance",    "https://stripe.com/docs/api"),
    ("form",       "https://httpbin.org/forms/post"),
    ("utility",    "https://example.com/"),
]

BOT_WALL = ("just a moment", "checking your browser", "attention required",
            "enable javascript and cookies", "verify you are human", "are you a robot",
            "unusual traffic", "access denied")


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
    with urllib.request.urlopen(req, timeout=150) as r:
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


def call(tool, args, tries=2):
    try:
        return _call(tool, args)
    except Exception as e:
        if ("502" in str(e) or "timed out" in str(e).lower()) and tries > 1:
            time.sleep(5)
            return call(tool, args, tries - 1)
        return "ERROR: " + str(e)[:120]


def _call(tool, args):
    r = rpc("tools/call", {"name": tool, "arguments": args})
    if not r or "error" in r:
        return "ERROR: " + str((r or {}).get("error", "no response"))[:150]
    out = "\n".join(c.get("text", "") for c in (r.get("result", {}).get("content") or []))
    if r.get("result", {}).get("isError"):
        return "ERROR: " + out
    return out


def one(cat, url):
    row = {"cat": cat, "url": url, "open": "", "look": "", "read": "", "act": "",
           "verdict": "", "secs": 0.0}
    t0 = time.time()
    try:
        out = call("browser_navigate", {"url": url})
        if out.startswith("ERROR"):
            row["open"] = "ERR"
            row["verdict"] = "unreachable"
            row["secs"] = time.time() - t0
            return row
        row["open"] = "ok"

        view = call("browser_look", {})
        if view.startswith("ERROR"):
            row["look"] = "ERR"
            row["verdict"] = "look failed"
            row["secs"] = time.time() - t0
            return row
        row["look"] = f"{len(view)//1024}k"

        walled = "!!" in view.split("\n", 1)[0] or any(
            w in view[:400].lower() for w in BOT_WALL)

        body = call("browser_read", {"max_chars": 40000})
        row["read"] = "ERR" if body.startswith("ERROR") else f"{len(body)//1024}k"

        # Is there anything to act on? Count the actionable targets.
        m = re.search(r"Act on any of these by name[^\n]*\n((?:\s+.+\n?)+)", view)
        n_act = len([l for l in (m.group(1) if m else "").splitlines() if l.strip()])
        row["act"] = str(n_act)

        thin = len(view) < 1500
        row["look_b"] = len(view)
        if walled:
            row["verdict"] = "BOT WALL"
        elif n_act == 0:
            row["verdict"] = "no targets"
        elif thin:
            # A page that arrives in half a second carrying almost nothing has not
            # loaded; it is a shell, a redirect, or a wall this check missed.
            row["verdict"] = "EMPTY PAGE"
        else:
            row["verdict"] = "OK"
    except Exception as e:
        row["verdict"] = "exception: " + str(e)[:40]
    row["secs"] = time.time() - t0
    return row


def main():
    print(f"target : {BASE}", flush=True)
    init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                              "clientInfo": {"name": "sweep", "version": "1"}})
    print(f"server : {init['result']['serverInfo']}", flush=True)
    print(f"tools  : {len(rpc('tools/list', {})['result']['tools'])}\n", flush=True)

    sites = [(c, u) for c, u in SITES if not ONLY or ONLY in u.lower()]
    print(f"sweeping {len(sites)} sites\n", flush=True)

    rows = []
    for cat, url in sites:
        r = one(cat, url)
        rows.append(r)
        print(f"  {r['verdict']:12s} {r['secs']:5.1f}s  {cat:10s} {url[:58]}"
              f"  look={r['look']:>5s} read={r['read']:>5s} act={r['act']:>3s}", flush=True)

    print("\n" + "=" * 100, flush=True)
    good = [r for r in rows if r["verdict"] == "OK"]
    print(f"RESULT: {len(good)}/{len(rows)} fully usable", flush=True)
    by = {}
    for r in rows:
        by.setdefault(r["verdict"], []).append(r["url"])
    for v, urls in sorted(by.items(), key=lambda kv: -len(kv[1])):
        print(f"  {v:14s} {len(urls):2d}  " + ", ".join(u.split('//')[-1][:26] for u in urls[:8]), flush=True)
    print("=" * 100, flush=True)
    sys.exit(0)


if __name__ == "__main__":
    main()
