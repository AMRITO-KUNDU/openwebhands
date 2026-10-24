#!/usr/bin/env python3
"""The signup and token service for a free OpenWebHands cloud.

    python3 signup.py            # listens on :8787

One file, standard library only, SQLite for storage. No framework, no ORM, no Redis, no
build step — because the whole point of the free tier is that it has to run on a free
machine, and every dependency is another thing that can fail at 2am on a box you are not
sitting at.

What it is NOT: it does not proxy browser traffic. OpenWebHands already speaks MCP and
already enforces per-tenant quotas through `contracts.Limits`; this issues the tokens that
`OPENWEBHANDS_TOKENS` consumes and answers "how much have I used". Keeping it out of the
data path means a bug here cannot break a running session.

The four routes are the whole product:

    POST /signup   email in, token out
    GET  /me       who am I, what is left
    POST /rotate   a new token, the old one dead
    GET  /usage    from the engine's own Prometheus counters

Runs behind Caddy, which terminates TLS. Nothing here should ever be exposed on plain
HTTP: a token sent in the clear is a token given away.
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
# Where the engine publishes its Prometheus counters. Read-only, and only for /usage.
METRICS_URL = os.environ.get("OPENWEBHANDS_METRICS_URL", "http://openwebhands:9090/metrics")
TOKEN_FILE = os.environ.get("OPENWEBHANDS_TOKEN_FILE", "/data/tokens.txt")
# Rough, and deliberately so: an address that accepts any local part is not a filter.
EMAIL_RE = re.compile(r"^[^@\s]+@[^@\s]+\.[a-z]{2,}$", re.I)

# Per-IP limits on signup, because the abuse case is scripted and the honest case is not.
SIGNUPS_PER_IP_PER_DAY = int(os.environ.get("SIGNUPS_PER_IP_PER_DAY", "2"))
SIGNUPS_PER_DOMAIN_PER_DAY = int(os.environ.get("SIGNUPS_PER_DOMAIN_PER_DAY", "20"))


def db():
    d = sqlite3.connect(DB_PATH, timeout=10)
    d.row_factory = sqlite3.Row
    d.execute("PRAGMA journal_mode=WAL")
    d.execute("""CREATE TABLE IF NOT EXISTS accounts (
        token_hash TEXT PRIMARY KEY,
        tenant     TEXT NOT NULL,
        email      TEXT NOT NULL,
        created    INTEGER NOT NULL,
        revoked    INTEGER NOT NULL DEFAULT 0)""")
    d.execute("""CREATE TABLE IF NOT EXISTS signup_log (
        ip      TEXT NOT NULL,
        domain  TEXT NOT NULL,
        at      INTEGER NOT NULL)""")
    return d


def hash_token(t):
    """Store a hash, never the token. A leaked database must not be a leaked credential."""
    return hashlib.sha256(t.encode()).hexdigest()


def new_token():
    return "owh_" + secrets.token_urlsafe(32)


def write_token_file(d):
    """The engine reads its tenants from a file we rewrite on every change.

    This is the seam that keeps the service out of the data path: the engine never
    calls us, it reads a file. SIGHUP or a restart picks it up.
    """
    rows = d.execute("SELECT token_hash, tenant FROM accounts WHERE revoked = 0").fetchall()
    # The engine matches on the token itself, so the file has to hold real tokens. We
    # keep them in memory only: a hash cannot be turned back into a token, which is the
    # point of hashing, so the file is written from the plaintext at issue time.
    lines = [f"{t}:{tenant}" for t, tenant in TOKEN_CACHE.items()
             if any(r["token_hash"] == hash_token(t) and r["tenant"] == tenant for r in rows)]
    tmp = TOKEN_FILE + ".tmp"
    with open(tmp, "w") as f:
        f.write("\n".join(lines) + "\n")
    os.replace(tmp, TOKEN_FILE)   # atomic: the engine never reads a half-written file


# Tokens live here only until the process restarts, which is the honest trade: the
# database holds the identity, and a restart re-issues on request rather than keeping a
# plaintext credential on disk forever.
TOKEN_CACHE = {}


def usage_from_metrics(tenant):
    """Read the engine's own counters rather than counting again here.

    Two counters for one number is how a dashboard and a bill stop agreeing.
    """
    try:
        with urllib.request.urlopen(METRICS_URL, timeout=4) as r:
            body = r.read().decode("utf-8", "replace")
    except (urllib.error.URLError, OSError):
        return {"available": False}
    for line in body.splitlines():
        if line.startswith("openwebhands_actions_total") and f'tenant="{tenant}"' in line:
            try:
                return {"available": True, "actions": float(line.rsplit(" ", 1)[1])}
            except (ValueError, IndexError):
                pass
    return {"available": True, "actions": 0.0}


class Handler(BaseHTTPRequestHandler):
    server_version = "openwebhands-signup"

    def log_message(self, *a):
        pass  # Caddy already logs; two logs is two places to look

    def _send(self, code, obj):
        body = json.dumps(obj, indent=2).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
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
        # Caddy sets X-Forwarded-For; the last hop is the one we control.
        fwd = self.headers.get("X-Forwarded-For", "")
        return (fwd.split(",")[-1].strip() if fwd else self.client_address[0]) or "unknown"

    def _auth(self):
        h = self.headers.get("Authorization", "")
        if not h.startswith("Bearer "):
            return None
        tok = h[7:].strip()
        d = db()
        row = d.execute("SELECT * FROM accounts WHERE token_hash = ? AND revoked = 0",
                        (hash_token(tok),)).fetchone()
        d.close()
        return dict(row) if row else None

    # ---- routes ---------------------------------------------------------------

    def do_POST(self):
        if self.path == "/signup":
            return self.signup()
        if self.path == "/rotate":
            return self.rotate()
        return self._send(404, {"error": "no such route"})

    def do_GET(self):
        if self.path == "/me":
            return self.me()
        if self.path == "/usage":
            return self.usage()
        if self.path == "/healthz":
            return self._send(200, {"ok": True})
        return self._send(404, {"error": "no such route"})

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

        token = new_token()
        tenant = "u_" + secrets.token_hex(6)
        d.execute("INSERT INTO accounts (token_hash, tenant, email, created) VALUES (?,?,?,?)",
                  (hash_token(token), tenant, email, now))
        d.commit()
        TOKEN_CACHE[token] = tenant
        write_token_file(d)
        d.close()
        # Shown once. We store a hash, so we genuinely cannot show it again — which is
        # the right property and also the first support conversation you will have.
        return self._send(201, {"token": token, "tenant": tenant,
                                "note": "This is the only time this token is shown. Keep it."})

    def rotate(self):
        acct = self._auth()
        if not acct:
            return self._send(401, {"error": "missing or revoked token"})
        d = db()
        d.execute("UPDATE accounts SET revoked = 1 WHERE token_hash = ?", (acct["token_hash"],))
        token = new_token()
        d.execute("INSERT INTO accounts (token_hash, tenant, email, created) VALUES (?,?,?,?)",
                  (hash_token(token), acct["tenant"], acct["email"], int(time.time())))
        d.commit()
        for t in [t for t, tn in TOKEN_CACHE.items() if tn == acct["tenant"]]:
            TOKEN_CACHE.pop(t, None)
        TOKEN_CACHE[token] = acct["tenant"]
        write_token_file(d)
        d.close()
        return self._send(200, {"token": token, "tenant": acct["tenant"]})

    def me(self):
        acct = self._auth()
        if not acct:
            return self._send(401, {"error": "missing or revoked token"})
        return self._send(200, {"tenant": acct["tenant"], "email": acct["email"],
                                "since": acct["created"]})

    def usage(self):
        acct = self._auth()
        if not acct:
            return self._send(401, {"error": "missing or revoked token"})
        return self._send(200, {"tenant": acct["tenant"],
                                **usage_from_metrics(acct["tenant"])})


if __name__ == "__main__":
    os.makedirs(os.path.dirname(DB_PATH) or ".", exist_ok=True)
    db().close()
    print(f"signup service on :{PORT}  db={DB_PATH}  tokens={TOKEN_FILE}")
    ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
