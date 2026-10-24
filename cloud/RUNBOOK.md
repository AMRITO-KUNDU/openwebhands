# The free cloud, step by step

*One machine, three containers, ₹0. This is the runbook — copy the commands, in order.*

---

## What you are building

```
                    ┌──────────────────────────────┐
   api.example.com  │  Caddy       :80 :443        │  TLS, and it renews itself
                    └───────┬──────────────┬───────┘
                            │              │
              /signup /me   │              │  everything else
              /rotate /usage│              │
                    ┌───────▼──────┐  ┌────▼─────────────┐
                    │  signup      │  │  openwebhands    │
                    │  :8787       │  │  :8080  :9090    │
                    │  tokens,     │  │  the browser     │
                    │  quotas      │  │                  │
                    └───────┬──────┘  └────┬─────────────┘
                            │              │
                            └──── /data/tokens.txt ────┘
                              a file, not an API call
```

**The signup service is not in the data path.** It writes a token file; the engine reads it.
A bug in signup cannot break a running session, and the engine never waits on it.

---

## The arithmetic that sizes everything

**One headless Chromium with a page open is about 1.4 GB.** That one number decides the host, the
concurrency cap, and the idle timeout:

```
24 GB   Oracle Always Free, Ampere A1, free forever (not a trial)
 −1 GB  OS and the binary
 −1 GB  headroom, so the OOM killer stays away
──────
 22 GB ÷ 1.4 GB  ≈  15 concurrent browsers
```

**`MAX_WORKSPACES=15` is the setting people leave out, and it is the one that matters.** Without it
the sixteenth user takes a slot someone else is using, the box OOMs, and **everyone loses their
session at once** — which is how a free tier dies. With it, the sixteenth user waits a few seconds.

**`WORKSPACE_IDLE_MINUTES=15` is what turns 15 slots into ~900 sessions a day.** A slot is held for
about fifteen minutes of real use, so it serves roughly 60 sessions a day. Fifteen is aggressive and
correct for a free tier; five is defensible.

---

## Step 1: the machine

```bash
# Oracle Cloud → Compute → Instance
#   Image:    Ubuntu 24.04
#   Shape:    VM.Standard.A1.Flex  — 4 OCPU, 24 GB
#   Region:   your nearest, and this matters more than you think
```

**Choose the region deliberately.** Browserbase has no Asia Pacific region — US East, US West, EU
Central, UK, and *"Asia Pacific: available upon request for enterprise customers."* **A browser in
Mumbai instead of Virginia is 150–250 ms off every single action.** This is the one decision on this
page that a competitor cannot copy.

```bash
ssh ubuntu@<your-ip>
sudo apt-get update && sudo apt-get install -y docker.io docker-compose-v2 chromium
sudo usermod -aG docker $USER && newgrp docker
sudo ufw allow 80,443/tcp && sudo ufw enable
```

**`chromium` from apt, not a downloaded Chrome.** It is patched by the distro, which matters on a
box you are not watching.

---

## Step 2: the one engine change this needs

The engine reads its tenants from `OPENWEBHANDS_TOKENS`, an environment variable. The signup service
writes a **file**, so adding a user does not mean restarting the engine and dropping everyone's
session.

**This is the only change required, and it is fifteen lines.** In the token lookup — wherever
`OPENWEBHANDS_TOKENS` is parsed into the tenant map — add a file source:

```go
// tokensFromFile reads `token:tenant` lines, one per line, on each auth check.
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

Then merge it over the env map at the point the map is consulted, with the file winning:

```go
if p := contracts.Env("TOKENS_FILE"); p != "" {
	for tok, tenant := range tokensFromFile(p) {
		tenants[tok] = tenant
	}
}
```

**Why a file and not an API call:** the engine must keep working when the signup service is down.
A file is the smallest possible coupling — the signup service can be restarted, upgraded or killed
and running sessions never notice.

---

## Step 3: bring it up

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
mkdir -p cloud && cp /path/to/{signup.py,docker-compose.yml,Dockerfile.signup,Caddyfile} cloud/
cd cloud
echo "SITE_DOMAIN=api.example.com" > .env     # and point that A record at the box first
docker compose up -d
docker compose logs -f openwebhands
```

**Point the DNS record before you start Caddy.** Caddy asks Let's Encrypt for a certificate on first
boot; if the name does not resolve yet it fails, and it retries slowly.

### Check it

```bash
curl https://api.example.com/healthz                 # {"ok": true}
curl -X POST https://api.example.com/signup \
     -H 'Content-Type: application/json' -d '{"email":"you@example.com"}'
```

**That token is shown once and never again.** We store a SHA-256 of it, so we genuinely cannot
recover it — the right property, and also the first support conversation you will have.

Then hand it to an agent:

```bash
claude mcp add -t http \
  -H "Authorization: Bearer owh_..." \
  openwebhands https://api.example.com/mcp
```

---

## Step 4: watch the two numbers that matter

```bash
docker stats --no-stream            # memory per container — is a browser leaking?
curl -s localhost:9090/metrics | grep openwebhands_actions_total
docker compose logs openwebhands | grep -i "oom\|killed"
```

**`docker stats` is the capacity plan.** When `openwebhands` sits near 22 GB under normal load, you
are at the ceiling and the next step is a second box, not a bigger timeout.

---

## The guardrails, before you tell anyone on the internet

**A free hosted browser is a free open proxy.** People will use it to scrape sites that block them,
send spam, stuff credentials, and launder traffic so it is not their IP. **Your IP becomes their IP.**
That is why Browserbase charges $0.02/hour and runs a trust-and-safety function, and it is the single
most important thing in this document.

| | what to do | where |
|---|---|---|
| **Rate per IP and domain** | already in `signup.py` — 2/day and 20/day | `SIGNUPS_PER_*` |
| **Rate per tenant** | the engine's `contracts.Limits` | already built |
| **Block private IPs** | **not optional.** Otherwise someone uses your box to reach its own cloud metadata service and reads your credentials | engine `block` config |
| **Session-creation rate** | **missing — see below** | — |
| **A kill switch** | revoke a token: `UPDATE accounts SET revoked=1 WHERE token_hash=?` | SQLite |
| **Logs you can read** | every action is already on the event bus | `:9090`, `/events` |

### The limit that is missing, and it is a real hole

Browserbase rate-limit **two** things: **max concurrent browsers** *and* **session creation per 60
seconds**. We only cap concurrency.

**So someone can create and drop sessions in a tight loop, and our cap never fires** — because
nothing is ever concurrent. Each cycle still spawns a Chrome, and the box dies with `MAX_WORKSPACES`
set correctly.

**The fix is a token bucket on workspace creation**, per tenant, in the same place `Limits` is
already consulted. Until it exists, **set the proxy's per-IP request limit as a stopgap** — it is
crude and it will catch some honest users, but it is better than an OOM at 3am.

---

## What it costs, and when it stops being free

| users | cost | what changes |
|---|---|---|
| 0–200 | **₹0** | Oracle Always Free, one box |
| 200–2,000 | **$40–80/mo** | one paid box with 64 GB |
| 2,000+ | a company | a fleet, a session store, a queue, and someone on call |

**Your cost is memory per concurrent session, not per user.** So the number that matters is how long
an average session is held, and **`WORKSPACE_IDLE_MINUTES` is the dial.** Fifteen is aggressive and
correct for a free tier.

---

## And read this before you build a signup form

**x402 may delete steps 2 and 3 of this runbook.** Browserbase and browser-use both ship it: an
agent hits your endpoint, gets a `402`, pays in USDC from a wallet, and gets a browser. **No account,
no token, no signup form, no database, no dashboard** — because there is nothing to show.

It fits us better than it fits them: **our whole pitch is *no account, no key*, and a hosted tier
behind a signup form breaks that promise at the door.**

**It does not solve abuse** — a wallet is not an identity, and the free-proxy problem above is
unchanged, arguably worse because a wallet is cheaper to bulk-obtain than an email. **The guardrails
are still mandatory either way.**

If you go that way, `signup.py` becomes `pay.py` and about 60 of its 250 lines survive. **Build the
signup version first anyway** — it is a week, it works today, and it teaches you who your users are
before you make them anonymous.
