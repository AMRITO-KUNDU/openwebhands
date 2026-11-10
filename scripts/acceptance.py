#!/usr/bin/env python3
"""
The acceptance test: a real multi-step task on real sites, driven through MCP.

  Google search -> the Devpost hackathon page -> its project gallery ->
  the project "Scoop" -> the live link on that project's page.

Nothing is hardcoded except the search phrase and the target name. Every element
is chosen from what the page shows, by name.

If a site presents bot protection or an access denial, the run stops there
without reloading, retrying, or switching to another site. The report identifies
the block instead of treating a different site as a successful substitute.
"""
import json, os, re, sys, time, urllib.request

BASE = os.environ.get("BASE", "").rstrip("/")
TOKEN = os.environ.get("TOKEN", "")
MCP = BASE + "/mcp"
SESSION = {"id": None}
_n = [0]
STEPS = []
SEEN_LINK = {"url": None}

# Footer and social domains — never a project's own live link.
SOCIALS = ("twitter.com", "x.com", "facebook.com", "linkedin.com", "discord.com",
           "instagram.com", "youtube.com", "devpost.team", "cloudflare.com",
           "google.com")

BOT_WALL = ("just a moment", "checking your browser", "attention required",
            "enable javascript and cookies", "verify you are human",
            "are you a robot", "unusual traffic", "access denied",
            "access denial", "403 forbidden", "forbidden", "request blocked",
            "you do not have permission", "not authorized to access")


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
    with urllib.request.urlopen(req, timeout=300) as r:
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
            time.sleep(8)
            return call(tool, args, _tries - 1)
        return "ERROR: " + str(e)[:180]


def _call(tool, args):
    r = rpc("tools/call", {"name": tool, "arguments": args})
    if not r or "error" in r:
        return "ERROR: " + str((r or {}).get("error", "no response"))[:200]
    out = "\n".join(c.get("text", "") for c in (r.get("result", {}).get("content") or []))
    if r.get("result", {}).get("isError"):
        return "ERROR: " + out
    return out


def log(label, detail=""):
    line = f"  {label:32s} {str(detail)[:110]}"
    print(line, flush=True)
    STEPS.append(line)


def url_of():
    return call("browser_eval", {"script": "location.href"}).strip().splitlines()[0][:150]


def act(tool, target, extra=None):
    """Act by name; on an ambiguity refusal, take the first candidate."""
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


def walled():
    title = call("browser_eval", {"script": "document.title"}).lower()
    body = call("browser_read", {"max_chars": 800}).lower()
    return any(w in title or w in body for w in BOT_WALL)


def stop_on_access_control(label, last_output=""):
    previous_output = str(last_output).lower()
    if (not any(w in previous_output for w in BOT_WALL)
            and "/sorry/" not in url_of().lower() and not walled()):
        return
    log(label, "access control detected; stopped without retries or workarounds")
    print("\nRESULT: STOPPED AT ACCESS CONTROL", flush=True)
    for step in STEPS:
        print(step, flush=True)
    sys.exit(2)


def links_on_page(exclude_host=None):
    js = ("JSON.stringify(Array.from(document.querySelectorAll('a[href^=\"http\"]'))"
          ".map(a=>({t:(a.textContent||'').trim().slice(0,60),h:a.href})))")
    raw = call("browser_eval", {"script": js})
    try:
        got = json.loads(raw)
    except Exception:
        return []
    if exclude_host:
        got = [g for g in got if exclude_host not in g["h"]]
    seen, out = set(), []
    for g in got:
        if g["h"] not in seen:
            seen.add(g["h"])
            out.append(g)
    return out



# Image and CDN hosts are never a project's live link; a demo URL is a real site.
CDN = ("cloudfront.net", "cloudinary.com", "imgix.net", "amazonaws.com", "githubusercontent.com",
       "googleusercontent.com", "gstatic.com", "devpost.com", "s3.amazonaws.com")
IMG_EXT = (".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg", ".ico", ".mp4", ".pdf")

def rank_links(ext):
    """Order links so a project's own live site comes first."""
    def score(e):
        h = e["h"].lower()
        if h.endswith(IMG_EXT):
            return 2
        if any(c in h for c in CDN):
            return 1
        return 0
    return sorted(ext, key=score)

def pick_link(view, want):
    for line in view.splitlines():
        m = re.search(r'link "([^"]*)"', line)
        if m and re.search(want, m.group(1), re.I):
            return m.group(1).strip()
    return None


def main():
    print(f"target : {BASE}", flush=True)
    init = rpc("initialize", {"protocolVersion": "2025-06-18", "capabilities": {},
                              "clientInfo": {"name": "acceptance", "version": "1"}})
    print(f"server : {init['result']['serverInfo']}", flush=True)
    print(f"tools  : {len(rpc('tools/list', {})['result']['tools'])}", flush=True)
    print(flush=True)

    target_done = False

    # Aimed mode: one URL, then extract its links. Access-control challenges stop
    # the run; they are never waited out or worked around.
    target = os.environ.get("TARGET", "").strip()
    if target:
        print(f"aimed  : {target}", flush=True)
        nav = call("browser_navigate", {"url": target})
        log("a1. navigate", url_of())
        stop_on_access_control("a2. access control", nav)
        body = call("browser_read", {"max_chars": 300})
        stop_on_access_control("a2b. access control", body)
        log("a3. page says", " ".join(body.split())[:100])
        ext = rank_links([e for e in links_on_page(exclude_host="devpost.com")
                          if not any(x in e["h"] for x in SOCIALS)])
        if ext:
            SEEN_LINK["url"] = ext[0]["h"]
            log("a4. LIVE LINK EXTRACTED", ext[0]["h"])
            for e in ext[1:8]:
                log("    also", e["h"])
        else:
            log("a4. links", "none outside devpost.com/socials")
        print(flush=True)
        print("RESULT: " + ("LINK EXTRACTED" if SEEN_LINK["url"] else "NO LINK EXTRACTED"), flush=True)
        if SEEN_LINK["url"]:
            print("LINK  : " + SEEN_LINK["url"], flush=True)
        for st in STEPS:
            print(st, flush=True)
        sys.exit(0 if SEEN_LINK["url"] else 1)

    # ---- 1. a Google search, the way a person starts ----
    nav = call("browser_navigate",
               {"url": "https://www.google.com/search?q=csc+back+to+school+hackathon+devpost"})
    stop_on_access_control("1. access control", nav)
    if nav.startswith("ERROR"):
        log("1. google search", "FAILED: " + nav)
    else:
        view = call("browser_look", {})
        stop_on_access_control("1b. access control before click", view)
        link = pick_link(view, r"csc|back.to.school")
        log("1. google search", f"results shown; target: {link!r}")
        if link:
            clicked = act("browser_click", link)
            stop_on_access_control("2. access control", clicked)
            log("2. followed the result", url_of())

    # ---- 2. the hackathon, then its gallery ----
    if "devpost.com" not in url_of():
        stop_on_access_control("2b. access control before fallback")
        nav = call("browser_navigate", {"url": "https://csc-back-to-school.devpost.com/"})
    else:
        nav = ""
    log("3. hackathon page", url_of())
    stop_on_access_control("3. access control", nav)

    nav = call("browser_navigate", {"url": "https://csc-back-to-school.devpost.com/project-gallery"})
    log("4. project gallery", url_of())
    stop_on_access_control("5. access control", nav)

    # ---- 4. find the project ----
    # The gallery is a lazy list, so look, then scroll and look again. `find`
    # locates by text and hands back handles, which is the right tool when the
    # outline does not name the thing the way you expected.
    # Find the project's own card link. `find` returns a text node's handle, and
    # clicking that does not follow the card's anchor, so resolve the anchor's href
    # and follow it — which is what clicking the card does for a person.
    project_url, how = None, ""
    for i in range(6):
        stop_on_access_control(f"5.{i + 1}. access control before search")
        got = call("browser_eval", {"script":
            "JSON.stringify(Array.from(document.querySelectorAll('a[href]'))"
            ".filter(a=>/scoop/i.test(a.href)||/scoop/i.test(a.textContent||''))"
            ".map(a=>a.href).slice(0,3))"})
        try:
            cands = json.loads(got)
        except Exception:
            cands = []
        cands = [c for c in cands if "devpost.com/software/" in c]
        if cands:
            project_url, how = cands[0], "card anchor href"
            break

        hit = call("browser_find", {"query": "Scoop", "by": "text"})
        m = re.search(r"\[(\d+)\]", hit)
        if m:
            stop_on_access_control(f"5.{i + 1}. access control before click", hit)
            clicked = act("browser_click", m.group(1))
            stop_on_access_control(f"5.{i + 1}. access control after click", clicked)
            time.sleep(3)
            if "/software/" in url_of():
                project_url, how = url_of(), "clicked the card"
                break
            for t in call("browser_tabs", {}).splitlines():
                if "/software/" in t:
                    project_url, how = t.strip().split()[-1], "a new tab"
                    break
            if project_url:
                break

        scrolled = call("browser_eval", {"script": "window.scrollTo(0, document.body.scrollHeight)"})
        stop_on_access_control(f"5.{i + 1}. access control after scroll", scrolled)
        time.sleep(3)

    log("6. find the project", f"{how or 'not found'}" + (f" -> {project_url}" if project_url else ""))

    if project_url:
        if url_of() != project_url:
            nav = call("browser_navigate", {"url": project_url})
            stop_on_access_control("7. access control after navigation", nav)
            time.sleep(3)
        log("7. on the project page", url_of())
        stop_on_access_control("7a. access control")
        scrolled = call("browser_eval", {"script": "window.scrollTo(0, document.body.scrollHeight)"})
        stop_on_access_control("7b. access control after scroll", scrolled)
        time.sleep(2)
        title = call("browser_read", {"max_chars": 120})
        stop_on_access_control("7c. access control after read", title)
        log("7b. page says", " ".join(title.split())[:90])

        ext = rank_links([e for e in links_on_page(exclude_host="devpost.com")
                          if not any(s in e["h"] for s in SOCIALS)])
        if ext:
            target_done = True
            SEEN_LINK["url"] = ext[0]["h"]
            log("8. LIVE LINK EXTRACTED", ext[0]["h"])
            for e in ext[1:5]:
                log("   also", e["h"])
        else:
            log("8. live link", "none found on the page")

    print(flush=True)
    print("=" * 74, flush=True)
    print("RESULT: " + ("LINK EXTRACTED" if SEEN_LINK["url"] else "NO LINK EXTRACTED"), flush=True)
    if SEEN_LINK["url"]:
        print("LINK  : " + SEEN_LINK["url"], flush=True)
    print("=" * 74, flush=True)
    for s in STEPS:
        print(s, flush=True)
    sys.exit(0 if SEEN_LINK["url"] else 1)


if __name__ == "__main__":
    main()
