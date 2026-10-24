# Deploying OpenWebHands Cloud

*The end-to-end deploy. Two hosts, one free, and the result is `cloud.openwebhands.dev`
behaving like `cloud.browser-use.com` — a dashboard, a versioned API, an MCP endpoint, and a
browser behind all three.*

---

## The shape, and why it is two hosts

```
        ┌─────────────────────────────────┐
        │  cloud.openwebhands.dev         │   Vercel — free, static, global CDN
        │  the marketing site (React)     │
        └────────────────┬────────────────┘
                         │  "Get a token" links to
                         ▼
        ┌─────────────────────────────────┐
        │  api.openwebhands.dev           │   Oracle Always Free — 4 cores, 24 GB
        │                                 │
        │   Caddy :443  ── TLS, renews itself
        │     ├── /dashboard /v3 /signup  ──►  cloud    :8787   accounts + API + UI
        │     └── /mcp /live /events /ask ──►  openwebhands :8080   the browser
        └─────────────────────────────────┘
```

**The dashboard is served by the cloud container, not by Vercel**, and that is deliberate for
v1: the dashboard has to talk to the API, the API is on the Oracle box, and putting them on one
origin means **no CORS, no second deploy, and no way for the two to drift.** Move it to Vercel
later if you want the site and the dashboard to share a build.

**`/mcp`, `/live`, `/events`, `/ask` and `/devtools` never touch the cloud container.** Caddy
sends them straight to the engine. The cloud service is not in the path of a browser action, so
a bug in it cannot break a running session.

---

## What you are deploying, against what browser-use ships

| | **browser-use cloud** | **ours** |
|---|---|---|
| Dashboard | `cloud.browser-use.com` | `/dashboard` on the same host |
| Versioned API | `api.browser-use.com/v3/…` | `/v3/…` |
| MCP endpoint | `api.browser-use.com/v3/mcp` | `/mcp` |
| Auth | API key, Bearer | token, Bearer |
| Signup | $1 free credit | free, no card, 2 per address per day |
| The agent | **theirs** — tasks, runs, thinking levels | **yours** — we are the browser layer |
| What the API lists | tasks, sessions, workspaces, skills | sessions, usage, keys |
| Cost | $0.02/hour + $5/GB proxy | ₹0 |

**The one structural difference is the agent, and it is the point.** Their API has `tasks`
because they own the loop. Ours has `sessions` and `usage` because we refuse to. **A client
brings its own agent and our API hands it a browser.**

---

## Step 1 — the box

```bash
# Oracle Cloud → Compute → Instance
#   Image:  Ubuntu 24.04
#   Shape:  VM.Standard.A1.Flex — 4 OCPU, 24 GB      (Always Free, not a trial)
#   Region: your nearest. This is the one decision a competitor cannot copy.
```

**Region matters more than anything else on this page.** Browserbase has no Asia Pacific
region — US East, US West, EU Central, UK, and *"Asia Pacific: available upon request for
enterprise customers."* **A browser in Mumbai instead of Virginia is 150–250 ms off every
action.**

```bash
ssh ubuntu@<ip>
sudo apt-get update && sudo apt-get install -y docker.io docker-compose-v2 chromium
sudo usermod -aG docker $USER && newgrp docker
sudo ufw allow 80,443/tcp && sudo ufw enable
```

**`chromium` from apt, not a downloaded Chrome** — it is patched by the distro, which matters
on a box you are not watching.

---

## Step 2 — the DNS, before Caddy starts

```
api.openwebhands.dev   A     <oracle-ip>
```

**Do this first.** Caddy asks Let's Encrypt for a certificate on first boot; if the name does
not resolve it fails and retries slowly, and you will spend twenty minutes thinking Caddy is
broken when the DNS is.

---

## Step 3 — the engine patch (the only code change)

The engine reads tenants from `OPENWEBHANDS_TOKENS`, an environment variable. The cloud writes
a **file**, so adding a user does not mean restarting the engine and dropping everyone's
session. **Fifteen lines**, in the token lookup:

```go
// tokensFromFile reads `token:tenant` lines on each auth check.
//
// A stat and a read is microseconds; the browser action behind it is hundreds of
// milliseconds. Reading it every time means a new user works immediately and a revoked
// token stops working immediately, with no restart and no signal to handle.
func tokensFromFile(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	out := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if tok, tenant, ok := strings.Cut(line, ":"); ok {
			out[strings.TrimSpace(tok)] = strings.TrimSpace(tenant)
		}
	}
	return out
}
```

Merge it over the env map where the map is consulted, file winning:

```go
if p := contracts.Env("TOKENS_FILE"); p != "" {
	for tok, tenant := range tokensFromFile(p) {
		tenants[tok] = tenant
	}
}
```

**Why a file and not an API call:** the engine must keep working when the cloud service is
down. The cloud can be restarted, upgraded or killed and running sessions never notice.

---

## Step 4 — bring it up

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands/cloud
echo "SITE_DOMAIN=api.openwebhands.dev" > .env
docker compose up -d
docker compose logs -f cloud
```

### The four checks

```bash
curl https://api.openwebhands.dev/healthz
#   {"ok": true, "engine": true}      ← engine:true is the one that matters

curl -s -o /dev/null -w '%{http_code}\n' https://api.openwebhands.dev/dashboard   # 200

curl -X POST https://api.openwebhands.dev/v3/signup \
     -H 'Content-Type: application/json' -d '{"email":"you@example.com"}'
#   {"token": "owh_…", "tenant": "u_…", "mcp": "/mcp"}

curl https://api.openwebhands.dev/v3/me -H "Authorization: Bearer owh_…"
```

**Then hand the token to an agent:**

```bash
claude mcp add -t http \
  -H "Authorization: Bearer owh_…" \
  openwebhands https://api.openwebhands.dev/mcp
```

---

## Step 5 — the site, on Vercel

The React site is already at the repo root and Vercel builds it with no config. Two things to
do:

1. **Add a link to the cloud** in the nav: `Start for free` → `https://api.openwebhands.dev/dashboard`.
2. **Set the repo's `homepage`** field to the deployed site — still empty, and it is what GitHub
   shows in search.

```bash
vercel --prod          # from the repo root, after `npm i -g vercel`
```

---

## The two numbers to watch

```bash
docker stats --no-stream        # is a browser leaking?
curl -s localhost:9090/metrics | grep -E 'openwebhands_(actions|workspaces)'
```

**`docker stats` is the capacity plan.** When `openwebhands` sits near 22 GB under normal load,
you are at the ceiling and the next step is a second box, not a bigger timeout.

**The sizing arithmetic, one more time, because it decides everything:** one headless Chromium
with a page open is about **1.4 GB**. 24 GB minus 1 GB for the OS minus 1 GB of headroom is
**~15 concurrent browsers**. With `WORKSPACE_IDLE_MINUTES=15` a slot serves ~60 sessions a day,
so **one free box carries 500–900 sessions a day.**

**`MAX_WORKSPACES=15` is the setting people leave out.** Without it the sixteenth user takes a
slot someone else is using, the box OOMs, and **everyone loses their session at once** — which
is how a free tier dies.

---

## Before you tell anyone on the internet

**A free hosted browser is a free open proxy.** People will use it to scrape sites that block
them, send spam, stuff credentials, and launder traffic so it is not their IP. **Your IP becomes
their IP.** That is why Browserbase charges $0.02/hour and runs trust-and-safety.

| | where |
|---|---|
| Rate per IP and domain — **done** | `SIGNUPS_PER_*` in `server.py` |
| Rate per tenant — **done** | the engine's `contracts.Limits` |
| A kill switch — **done** | `POST /v3/revoke`, or `UPDATE accounts SET revoked=1` |
| **Block private IPs** | **not optional** — otherwise someone uses your box to reach its own cloud metadata service and reads your credentials |
| **Session-creation rate** | **missing — see below** |

### The limit that is missing, and it is a real hole

**Browserbase rate-limit two things: max concurrent browsers *and* session creation per 60
seconds. We only cap concurrency.**

**So someone can create and drop sessions in a tight loop and our cap never fires, because
nothing is ever concurrent.** Each cycle still spawns a Chrome, and the box dies with
`MAX_WORKSPACES` set correctly.

**The fix is a token bucket on workspace creation**, per tenant, in the same place `Limits` is
already consulted. **Until it exists, set a per-IP request limit at Caddy as a stopgap** — crude,
and it will catch some honest users, but it beats an OOM at 3am.

---

## What it costs, and when it stops being free

| users | cost | what changes |
|---|---|---|
| 0–200 | **₹0** | Oracle Always Free, one box |
| 200–2,000 | **$40–80/mo** | one paid box with 64 GB |
| 2,000+ | a company | a fleet, a session store, a queue, and someone on call |

**Your cost is memory per concurrent session, not per user.** So the number that matters is how
long an average session is held, and **`WORKSPACE_IDLE_MINUTES` is the dial.** Fifteen is
aggressive and correct for a free tier; five is defensible.

---

## And read this before you build the signup form

**x402 may delete most of this document.** Both rivals ship it: an agent hits your endpoint, gets
a `402`, pays in USDC from a wallet, and gets a browser. **No account, no token, no signup form,
no database, no dashboard** — because there is nothing to show.

It fits us better than it fits them: **our whole pitch is *no account, no key*, and a hosted tier
behind a signup form breaks that promise at the door.**

**It does not solve abuse** — a wallet is not an identity, and the free-proxy problem above is
unchanged, arguably worse because a wallet is cheaper to bulk-obtain than an email. **The
guardrails are mandatory either way.**

**Build the signup version first anyway.** It is a week, it works today, and it teaches you who
your users are before you make them anonymous.
