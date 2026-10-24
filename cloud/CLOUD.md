# Building the cloud, basic and free

*How to put a hosted version of OpenWebHands online for nothing, what it will actually carry, and
the one problem that kills free browser clouds.*

---

## First: what you already have

Most of a multi-tenant service is in the repository. Before building anything, know what is not
missing:

| piece | where it is | what it does |
|---|---|---|
| **Per-tenant isolation** | `OPENWEBHANDS_TOKENS="tok_a:team-a,tok_b:team-b"` | each token is its own tenant with its own browser workspace |
| **Quotas** | `contracts.Limits` — `Allow(tenant)` / `Release(tenant)` | bounds what one tenant may consume, enforced where the tenant is resolved |
| **Concurrency cap** | `max_workspaces` | how many clients may hold a browser at once |
| **Idle recycling** | `workspace_idle_minutes` (default 30) | frees a tab after inactivity — this is what makes a fixed machine serve many people |
| **Health** | `/healthz`, `/readyz` | readiness reports whether the *browser* connected, which is the one that matters |
| **Metrics** | `:9090/metrics` | per-tool counts, latency, token totals |
| **Events** | `/events` (SSE), webhooks | a live view of what a session is doing |

**The only things missing are a signup page, a dashboard, and billing.** Those are a week of web
work, not an engineering problem. The engine is done.

---

## The minimum cloud

A hosted MCP endpoint with a token per user. That is the whole product:

```
https://api.example.com/mcp      with  Authorization: Bearer <their token>
```

A user signs up, gets a token, pastes it into their agent, and their agent has a browser. Nothing
else is required for a basic cloud — no dashboard, no UI, no sessions list.

**Build that first.** Everything else is a reason not to have shipped.

---

## The machine, for free

**Oracle Cloud Always Free** is the only free tier that genuinely fits, and it is not close.

- Ampere A1: **4 OCPU, 24 GB RAM**, free forever, not a trial
- The other candidates do not work: **Render's 512 MB will be killed by Chrome**, Fly's default
  VM will OOM, and Railway's credit runs out

### The sizing arithmetic, because it decides everything

One headless Chromium with a page open sits around **1.4 GB**. That single number is the whole
capacity plan:

```
24 GB total
 − 1 GB  OS and the binary
 − 1 GB  headroom so the OOM killer stays away
─────────
 22 GB / 1.4 GB  ≈  15 concurrent browsers
```

**Fifteen concurrent sessions on one free machine.** With `workspace_idle_minutes: 15`, a session
is held for about fifteen minutes of real use, so one slot serves roughly **60 sessions a day** —
which is **500–900 sessions a day across the box**, and that is a real early-user tier, not a demo.

### The instance

```bash
# Ubuntu 22.04 or 24.04, Ampere A1, 4 OCPU / 24 GB, in your home region
sudo apt-get update && sudo apt-get install -y docker.io chromium
sudo usermod -aG docker $USER && newgrp docker

git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
docker build -t openwebhands .
```

### The configuration that makes it multi-tenant

```bash
docker run -d --restart=always --name owh -p 8080:8080 \
  -e OPENWEBHANDS_TOKENS="tok_alice:alice,tok_bob:bob,tok_carol:carol" \
  -e OPENWEBHANDS_MAX_WORKSPACES=15 \
  -e OPENWEBHANDS_WORKSPACE_IDLE_MINUTES=15 \
  -e METRICS_PORT=9090 \
  openwebhands
```

**Every one of those settings is doing work.** `TOKENS` is the tenant boundary.
`MAX_WORKSPACES=15` is what stops the sixteenth user from taking someone else's browser — without
it the box OOMs and *everyone* loses their session, which is how a free tier dies. `IDLE_MINUTES=15`
is what turns fifteen slots into hundreds of users a day.

Then TLS, because a token over plain HTTP is a token you have given away:

```
api.example.com {
    reverse_proxy localhost:8080
}
```

**And turn off buffering on the proxy.** `/live` is MJPEG and `/events` is SSE; a buffering proxy
makes both look broken while working perfectly.

---

## What a signup flow actually needs

Four endpoints. That is the whole backend:

| route | what it does |
|---|---|
| `POST /signup` | email in, token out. Rate-limited by IP, and by email domain |
| `GET /me` | how much of their quota is left, for the dashboard you have not built yet |
| `POST /rotate` | a new token, the old one dead — the first support request you will get |
| `GET /usage` | from the Prometheus counters, per tenant |

Store the tokens in a table, not an env var, the moment you have more than ten users. An env var
means a restart to add one.

---

## The economics, honestly

| | |
|---|---|
| **Cost at 0–200 users** | **₹0.** Oracle Always Free, one machine |
| **Cost at 200–2,000 users** | one paid box, roughly **$40–80/month** for 64 GB |
| **Cost at 2,000+** | you need a fleet, a session store, and a queue. That is a company |

**The free tier is real and it lasts until it does not.** The thing to understand is that your
cost is *memory per concurrent session*, not per user — so the number that matters is how long an
average session is held, and `workspace_idle_minutes` is the dial that controls it. Fifteen is
aggressive and correct for a free tier. Five is defensible.

---

## The problem that kills free browser clouds

**A free hosted browser is a free open proxy.**

People will use it to scrape sites that block them, to send spam, to run credential-stuffing
against a login form, and to launder traffic so it does not come from their IP. **Your IP becomes
their IP.** That is why Browserbase charges $0.02 an hour and has a trust-and-safety function, and
it is the single most important thing on this page.

**You cannot solve this by intending to be good.** Before you hand a stranger a browser, you need:

1. **A verified email per token.** Not perfect, but it removes the zero-effort abuse.
2. **Per-tenant request limits**, not just workspace limits. `Limits.Allow` already exists for this.
3. **A blocklist on destinations.** The `block` tool exists; wire it to a config you control, and
   block private IP ranges so nobody uses your box to reach its own cloud metadata service.
4. **Logs you can actually read.** Every action is already published to the event bus; keep them.
5. **A kill switch.** One command that revokes a token. Build it before you need it, at 2am.

**An abuse-report inbox and the authority to say no.** This is the part that is not engineering,
and it is the part that decides whether a free tier is viable.

---

## The order to do it in

**Week 1 — the endpoint.** One Oracle box, three tokens, TLS, `MAX_WORKSPACES` set. Hand it to five
people you know. Watch `:9090/metrics` and `docker stats`. You will learn more about capacity from
those five than from any plan.

**Week 2 — the front door.** Signup, token issue, rotate, usage. A single-page form and four
endpoints. No dashboard.

**Week 3 — the guardrails.** Per-tenant rate limits, the destination blocklist, private-IP
blocking, an abuse inbox, and the kill switch. **Do this before you tell anyone on the internet.**

**Week 4 — the dashboard.** A page that shows a session list, a live view, a replay, and remaining
quota. All four already exist as endpoints; you are writing the UI, not the service.

---

## What not to build

**Do not build a model gateway, a search API, or a fetch API.** Browserbase sells those because
they have a funded team and a sales motion. You have one free machine and a browser layer that is
genuinely better than theirs at one thing — the page is paid for once. **Ship that, and let the
rest be somebody else's product.**

**Do not build a scheduler or a workflow runner.** The engine refuses to own the control loop, and
a cloud that owns it becomes a different, harder product.

**Do not charge yet.** A free tier with a verified email and a kill switch is worth more to you
right now than ₹500 a month from four people, because it is the only thing that tells you whether
anyone wants this at all.

---

## Appendix: x402, which may delete half of this document

I wrote the signup flow, the dashboard and the kill switch above. Then I read Browserbase's
documentation and found **x402**, and it is worth a hard look before you build any of it.

The flow, from their docs:

```
POST /browser/session/create
{ "estimatedMinutes": 30 }

→ 402 Payment Required
→ pay in USDC on Base, from a wallet
→ session
```

**An agent pays for a browser with a stablecoin and gets one.** No account, no API key, no signup
form, no token table, no billing system, no dashboard — because there is nothing to show: the agent
paid and the session is running.

### Why this fits us better than it fits them

Browserbase sells a platform. Their business is accounts, tiers, invoices and a dashboard, and x402
is an extra payment rail bolted onto it.

**Our entire pitch is *no account, no key, nothing to sign up for.*** A hosted tier that needs a
signup form breaks that promise at the door. **x402 keeps it.** The agent arrives, pays a rupee for
five minutes of browser, and leaves. Same relationship as the self-hosted version, with money in it.

### What it does not solve

**Abuse.** A wallet is not an identity. x402 makes you *paid*, not *safe*, and the free-proxy
problem is unchanged — arguably worse, because a wallet is cheaper to obtain in bulk than an email.

**The guardrails are still week 3.** Per-tenant limits, a destination blocklist, private-IP
blocking, logs, and a kill switch. x402 removes the *signup* work, not the *trust-and-safety* work.

### So: a smaller cloud

| | with a signup flow | with x402 |
|---|---|---|
| Signup page | build it | **nothing** |
| Token table | build it | **nothing** |
| Token rotation | build it | **nothing** |
| Billing system | build it | **nothing** — payment is the request |
| Usage dashboard | build it | **nothing to bill against** |
| Rate limiting | per token | **per wallet**, plus per IP |
| Kill switch | revoke a token | **refuse a wallet** |
| Abuse defence | verified email | **unchanged, and weaker** |

**Two of the four weeks disappear.** What is left is the endpoint, the limits, and the guardrails —
which was never the optional part.
