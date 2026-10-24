#!/usr/bin/env python3
"""OpenWebHands Cloud — accounts, the versioned API, and the dashboard, in one file.

    python3 server.py            # :8787

This supersedes signup.py. Same account logic, plus the product surface a cloud needs:
a versioned API path, a session list, and a dashboard. Still standard library only, still
SQLite, still no build step — because it has to run on a free machine, and every
dependency is another thing that can fail at 2am on a box you are not sitting at.

The shape follows cloud.browser-use.com deliberately: a versioned REST path under /v3,
the MCP endpoint beside it, and a dashboard that reads the same API the SDK does. The
difference is what the API can offer. They own the agent, so their API has tasks and runs.
We own the browser, so ours has sessions and usage — and a client brings its own agent.

WHAT THIS DELIBERATELY IS NOT

It is not in the data path. It writes /data/tokens.txt and the engine reads the file, so a
bug here cannot break a running session and the engine never waits on us.

It does not proxy browser traffic either. Caddy sends /mcp, /live, /events, /ask and
/devtools straight to the engine. We handle accounts and metadata, which is the part the
engine has no business knowing about.
"""
import hashlib
import json
import os
import re
import secrets
import sqlite3
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

DB_PATH = os.environ.get("SIGNUP_DB", "/data/openwebhands.db")
PORT = int(os.environ.get("SIGNUP_PORT", "8787"))
ENGINE = os.environ.get("OPENWEBHANDS_URL", "http://openwebhands:8080")
METRICS_URL = os.environ.get("OPENWEBHANDS_METRICS_URL", "http://openwebhands:9090/metrics")
TOKEN_FILE = os.environ.get("OPENWEBHANDS_TOKEN_FILE", "/data/tokens.txt")
HERE = os.path.dirname(os.path.abspath(__file__))
DASHBOARD = os.path.join(HERE, "dashboard.html")
LOGO = os.path.join(HERE, "logo.svg")

EMAIL_RE = re.compile(r"^[^@\s]+@[^@\s]+\.[a-z]{2,}$", re.I)
SIGNUPS_PER_IP_PER_DAY = int(os.environ.get("SIGNUPS_PER_IP_PER_DAY", "2"))
SIGNUPS_PER_DOMAIN_PER_DAY = int(os.environ.get("SIGNUPS_PER_DOMAIN_PER_DAY", "20"))
TOKEN_CACHE = {}   # token -> tenant. In memory only; the DB holds hashes, never tokens.


def db():
    d = sqlite3.connect(DB_PATH, timeout=10)
    d.row_factory = sqlite3.Row
    d.execute("PRAGMA journal_mode=WAL")
    d.execute("""CREATE TABLE IF NOT EXISTS accounts (
        token_hash TEXT PRIMARY KEY, tenant TEXT NOT NULL, email TEXT NOT NULL,
        created INTEGER NOT NULL, revoked INTEGER NOT NULL DEFAULT 0)""")
    d.execute("""CREATE TABLE IF NOT EXISTS signup_log (
        ip TEXT NOT NULL, domain TEXT NOT NULL, at INTEGER NOT NULL)""")
    return d


def hash_token(t):
    """Store a hash, never the token. A leaked database must not be a leaked credential."""
    return hashlib.sha256(t.encode()).hexdigest()


def new_token():
    return "owh_" + secrets.token_urlsafe(32)


def write_token_file(d):
    """Rewrite the file the engine reads. Atomic, so the engine never sees a half-line."""
    live = {r["token_hash"] for r in d.execute("SELECT token_hash FROM accounts WHERE revoked = 0")}
    lines = [f"{t}:{tn}" for t, tn in TOKEN_CACHE.items() if hash_token(t) in live]
    tmp = TOKEN_FILE + ".tmp"
    with open(tmp, "w") as f:
        f.write("\n".join(lines) + "\n")
    os.replace(tmp, TOKEN_FILE)


def engine(path, timeout=4):
    """Ask the engine something. Never raises — a cloud that 500s because a browser is
    busy is worse than one that says 'unknown'."""
    try:
        with urllib.request.urlopen(ENGINE + path, timeout=timeout) as r:
            return r.read().decode("utf-8", "replace")
    except (urllib.error.URLError, OSError):
        return None


def counters(tenant=None):
    """Read the engine's own Prometheus counters.

    We do not count actions here. Two counters for one number is how a dashboard and a
    bill stop agreeing, and the engine already publishes the one that is true.
    """
    body = engine("/metrics", timeout=4)
    if body is None:
        return {"available": False}
    out, actions, sessions = {"available": True}, 0.0, 0
    for line in body.splitlines():
        if line.startswith("#"):
            continue
        if tenant and f'tenant="{tenant}"' not in line:
            continue
        if line.startswith("openwebhands_actions_total"):
            try: actions += float(line.rsplit(" ", 1)[1])
            except (ValueError, IndexError): pass
        if line.startswith("openwebhands_workspaces"):
            try: sessions = int(float(line.rsplit(" ", 1)[1]))
            except (ValueError, IndexError): pass
    out["actions"] = actions
    out["sessions"] = sessions
    return out


class Handler(BaseHTTPRequestHandler):
    server_version = "openwebhands-cloud"

    def log_message(self, *a):
        pass   # Caddy already logs; two logs is two places to look

    # ---- plumbing -------------------------------------------------------------

    def _send(self, code, obj, ctype="application/json"):
        body = obj if isinstance(obj, bytes) else json.dumps(obj, indent=2).encode()
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        self.end_headers()
        self.wfile.write(body)

    def _body(self):
        n = int(self.headers.get("Content-Length") or 0)
        if n <= 0 or n > 8192:
            return {}
        try:
            return json.loads(self.rfile.read(n))
        except (ValueError, UnicodeDecodeError):
            return {}

    def _ip(self):
        fwd = self.headers.get("X-Forwarded-For", "")
        return (fwd.split(",")[-1].strip() if fwd else self.client_address[0]) or "unknown"

    def _auth(self):
        h = self.headers.get("Authorization", "")
        if not h.startswith("Bearer "):
            return None
        d = db()
        row = d.execute("SELECT * FROM accounts WHERE token_hash = ? AND revoked = 0",
                        (hash_token(h[7:].strip()),)).fetchone()
        d.close()
        return dict(row) if row else None

    def _route(self):
        """Strip a leading /v3 so the versioned path and the bare one are one handler.

        Versioning the path from day one costs nothing and is the difference between
        adding a field and breaking every client.
        """
        p = self.path.split("?", 1)[0]
        return p[3:] if p.startswith("/v3/") else p

    # ---- routes ---------------------------------------------------------------

    def do_GET(self):
        p = self._route()
        if p in ("/", "/dashboard", "/dashboard.html"):
            try:
                with open(DASHBOARD, "rb") as f:
                    return self._send(200, f.read(), "text/html; charset=utf-8")
            except OSError:
                return self._send(500, {"error": "dashboard.html is not next to server.py"})
        if p == "/logo.svg":
            try:
                with open(LOGO, "rb") as f:
                    return self._send(200, f.read(), "image/svg+xml")
            except OSError:
                return self._send(404, {"error": "no logo"})
        if p == "/healthz":
            return self._send(200, {"ok": True, "engine": engine("/healthz") is not None})
        if p == "/me":      return self.me()
        if p == "/usage":   return self.usage()
        if p == "/keys":    return self.keys()
        if p == "/sessions": return self.sessions()
        return self._send(404, {"error": "no such route",
                                "routes": ["/signup", "/me", "/rotate", "/usage", "/keys",
                                           "/sessions", "/dashboard", "/healthz"]})

    def do_POST(self):
        p = self._route()
        if p == "/signup": return self.signup()
        if p == "/rotate": return self.rotate()
        if p == "/revoke": return self.revoke()
        return self._send(404, {"error": "no such route"})

    # ---- accounts -------------------------------------------------------------

    def signup(self):
        b = self._body()
        email = (b.get("email") or "").strip().lower()
        if not EMAIL_RE.match(email):
            return self._send(400, {"error": "that does not look like an email address"})
        ip, domain = self._ip(), email.split("@", 1)[1]
        now, day_ago = int(time.time()), int(time.time()) - 86400
        d = db()
        d.execute("DELETE FROM signup_log WHERE at < ?", (day_ago,))
        for what, who, cap in (("ip", ip, SIGNUPS_PER_IP_PER_DAY),
                               ("domain", domain, SIGNUPS_PER_DOMAIN_PER_DAY)):
            n = d.execute(f"SELECT COUNT(*) c FROM signup_log WHERE {what} = ? AND at > ?",
                          (who, day_ago)).fetchone()["c"]
            if n >= cap:
                d.commit(); d.close()
                return self._send(429, {"error": f"too many signups from this {what} today",
                                        "limit": cap})
        d.execute("INSERT INTO signup_log (ip, domain, at) VALUES (?,?,?)", (ip, domain, now))
        token, tenant = new_token(), "u_" + secrets.token_hex(6)
        d.execute("INSERT INTO accounts (token_hash, tenant, email, created) VALUES (?,?,?,?)",
                  (hash_token(token), tenant, email, now))
        d.commit()
        TOKEN_CACHE[token] = tenant
        write_token_file(d); d.close()
        return self._send(201, {
            "token": token, "tenant": tenant,
            "note": "Shown once. We keep only a hash, so we cannot show it again.",
            "mcp": "/mcp"})

    def rotate(self):
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        d = db()
        d.execute("UPDATE accounts SET revoked = 1 WHERE token_hash = ?", (a["token_hash"],))
        token = new_token()
        d.execute("INSERT INTO accounts (token_hash, tenant, email, created) VALUES (?,?,?,?)",
                  (hash_token(token), a["tenant"], a["email"], int(time.time())))
        d.commit()
        for t in [t for t, tn in TOKEN_CACHE.items() if tn == a["tenant"]]:
            TOKEN_CACHE.pop(t, None)
        TOKEN_CACHE[token] = a["tenant"]
        write_token_file(d); d.close()
        return self._send(200, {"token": token, "tenant": a["tenant"]})

    def revoke(self):
        """The kill switch. One call, and the tenant's browser access is gone."""
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        d = db()
        d.execute("UPDATE accounts SET revoked = 1 WHERE tenant = ?", (a["tenant"],))
        d.commit()
        for t in [t for t, tn in TOKEN_CACHE.items() if tn == a["tenant"]]:
            TOKEN_CACHE.pop(t, None)
        write_token_file(d); d.close()
        return self._send(200, {"revoked": a["tenant"]})

    def me(self):
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        return self._send(200, {"tenant": a["tenant"], "email": a["email"], "since": a["created"]})

    def keys(self):
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        return self._send(200, {"tenant": a["tenant"], "active_keys": 1,
                                "note": "We store hashes, so we can list how many you hold, not what they are."})

    # ---- the product ----------------------------------------------------------

    def usage(self):
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        return self._send(200, {"tenant": a["tenant"], **counters(a["tenant"])})

    def sessions(self):
        """The live sessions a dashboard can show.

        There is no per-session list yet — the engine tracks workspaces internally but
        does not publish them, so this reports the aggregate it does publish, plus the
        live-view URL for the tenant's current browser. A per-session list is a small
        engine addition, the same shape as the token file: publish what is already there.
        """
        a = self._auth()
        if not a:
            return self._send(401, {"error": "missing or revoked token"})
        c = counters()
        return self._send(200, {
            "tenant": a["tenant"],
            "active": c.get("sessions", 0),
            "live_view": "/live",
            "events": "/events",
            "devtools": "/devtools/browser/",
            "note": "Aggregate. A per-session list needs the engine to publish workspaces."})


if __name__ == "__main__":
    os.makedirs(os.path.dirname(DB_PATH) or ".", exist_ok=True)
    db().close()
    print(f"openwebhands cloud on :{PORT}  db={DB_PATH}  engine={ENGINE}")
    ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
