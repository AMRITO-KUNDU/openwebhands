# Two sandboxes, one contract

*The engine and the cloud are separate programs that meet at a directory. This document is the
boundary, what crosses it, and an honest account of what is tested.*

---

## The boundary

```
┌──────────────────────────────────────┐   ┌──────────────────────────────────────┐
│  THE ENGINE                          │   │  THE CLOUD                           │
│  openwebhands                        │   │  cloud/                              │
│                                      │   │                                      │
│  docker-compose.yml (repo root)      │   │  cloud/docker-compose.yml            │
│  Dockerfile                          │   │  Dockerfile.cloud                    │
│                                      │   │                                      │
│  knows nothing about accounts        │   │  knows nothing about browsers        │
│  knows nothing about tokens          │   │  never proxies a browser action      │
│  runs with zero cloud config         │   │  runs with zero engine config        │
└───────────────┬──────────────────────┘   └───────────────┬──────────────────────┘
                │                                          │
                │            ┌──────────────────┐          │
                └───────────►│  owh_tokens      │◄─────────┘
                             │  tokens.txt      │
                             └──────────────────┘
                              one directory.
                              named, owned by neither.
```

**Verified, not asserted:**

- `grep -rn 'cloud/' *.go go.work Makefile Dockerfile` in the engine → **nothing.** The engine does
  not know the directory exists.
- `docker-compose.yml` in `cloud/` defines **two services: `cloud` and `caddy`.** The engine is not
  one of them. It does not build it, start it, or depend on it.
- `Dockerfile.cloud` copies **three files**, none of them from the engine. If it needed a file from
  the engine to build, the two would not be separable.

---

## The contract, and it is deliberately tiny

**One optional file.** `tokens.txt`, one `token:tenant` per line.

| direction | what | how |
|---|---|---|
| cloud → engine | who exists | writes `tokens.txt` |
| cloud → engine | nothing else | — |
| engine → cloud | nothing | the engine never calls the cloud |
| engine → cloud | metrics, if asked | the cloud polls `/metrics`; if it fails, the cloud says "unknown" and carries on |

**The engine does not need the file.** It reads tenants from `OPENWEBHANDS_TOKENS` in its
environment. The file is a **second, optional source**, and that is what makes the two separable:

```bash
# Engine, standalone. No cloud, no file, no volume.
OPENWEBHANDS_TOKENS="tok_dev:me" openwebhands

# Engine, with a cloud on the same host. Both sources; the file wins.
OPENWEBHANDS_TOKENS_FILE=/tokens/tokens.txt openwebhands
```

**Neither program waits on the other.** The cloud comes up with the engine unreachable — tested, it
reports `"engine": false` and keeps serving. The engine comes up with no cloud and no file.

---

## Testing the engine offline, with nothing else running

This is the point of the boundary, so it is worth being concrete.

```bash
cd openwebhands
go build -o /tmp/owh ./apps/cli
OPENWEBHANDS_TOKENS="tok_dev:me" HEADLESS=true /tmp/owh serve
```

That is the whole thing. **No Docker, no Caddy, no volume, no DNS, no database, no signup.** The
engine's own `scripts/live-test.py` and `scripts/corpus-test.py` run against exactly this, which is
why they have stayed runnable through every change.

**Test the cloud offline too**, with the engine deliberately absent:

```bash
cd cloud
SIGNUP_DB=/tmp/c.db OPENWEBHANDS_TOKEN_FILE=/tmp/tok.txt \
OPENWEBHANDS_URL=http://127.0.0.1:1 OPENWEBHANDS_METRICS_URL=http://127.0.0.1:1/metrics \
python3 server.py
```

`http://127.0.0.1:1` is a port nothing listens on, on purpose. **Every route must still answer** —
`/usage` returns `{"available": false}` rather than a 500, `/healthz` returns
`{"ok": true, "engine": false}`. If a route needs the engine to respond, that route is in the wrong
program.

---

## Will it work — what is tested and what is not

**Tested, against a running instance, this session:**

| | |
|---|---|
| `/signup` | issues a token, creates a tenant, writes the file |
| bad email | 400, with a sentence rather than a code |
| `/me`, `/keys`, `/sessions` | 200 with the tenant |
| `/usage` | degrades to `available: false` with the engine unreachable |
| `/rotate` | old token 401, new token 200, file rewritten |
| `/revoke` | then `/me` → 401. **The kill switch works.** |
| rate limit | 2nd signup 201, 3rd 429 with the cap in the message |
| `/dashboard` | 200, renders, reads `/v3` like an SDK would |
| `/logo.svg` | 200, `image/svg+xml` |
| 404 | lists the routes |
| token file | written atomically, emptied on revoke |

**Not tested, and I am not going to imply otherwise:**

| | why | risk |
|---|---|---|
| `docker compose up` | **no Docker in this sandbox** | low — but unverified |
| Caddy + TLS | same | medium — a Caddyfile typo is a 502 |
| **the engine's token-file patch** | **it is not written into the engine yet** | **this is the real gap** |
| the engine running with the file | depends on the patch | — |
| agent → cloud → engine → browser, end to end | needs all of the above | — |

**So: the cloud program works. The integration does not exist yet, because the fifteen-line engine
patch has not been applied.** Everything up to that point is verified; everything after it is
reasoned about and not run.

---

## Is it ready for authentication?

**It is a working token issuer. It is not a production auth system, and the gap is one specific
thing.**

**What works:** per-tenant tokens, rotate, revoke-everything, hashes at rest, constant-shape
responses, rate limits on signup by IP and email domain, and a dashboard that never stores a token
it did not receive.

**What is missing, in order of how much it matters:**

**1. No email verification.** Anyone can sign up with any address. This is the **first abuse
control** every hosted browser has, and it needs a mail provider — which is the one thing you have
told me not to add. So the honest options are: leave signup open and lean on rate limits and a kill
switch, or accept a provider. **There is no third option**, and pretending otherwise would be the
most dangerous thing in this document, because a free browser behind an unverified email is a free
open proxy.

**2. The dashboard's token is its session.** It lives in `localStorage` and is sent as a Bearer
header. That is fine for an API key and **wrong for a password** — there is no password, which is
why it is acceptable here, but it means an XSS anywhere on that origin is a stolen token. The
mitigations that matter: no third-party scripts on the dashboard (there are none), a strict CSP
(not yet set), and short token lifetimes (not implemented — tokens do not expire).

**3. No audit log.** Revocation is silent. You will want to know who was revoked and when.

**4. Tokens never expire.** Deliberate for a self-hosted tool, wrong for a hosted one. Rotate is
manual.

**5. No CSP header.** One line in Caddy, and it should be there before the dashboard is public.

---

## What I would do, in order

1. **Apply the engine patch** and run the two programs together once. Until that happens, nothing
   past the cloud's own boundary has been executed.
2. **Set the CSP** in the Caddyfile. One line, before the dashboard is public.
3. **Decide the email question.** Open signup with rate limits, or a provider. This decides whether
   the free tier is viable at all.
4. **Then** the session-creation rate limit — the hole Browserbase does not have.
