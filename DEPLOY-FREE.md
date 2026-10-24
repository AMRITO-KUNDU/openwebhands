# Where to deploy it, when you have no card and no money

*You can only give UPI and a debit card, and there is no money on it. That rules out most of the
"free" hosting on the internet, and it rules out Oracle — which is what I recommended earlier. Here
is what actually works.*

---

## The short answer

| | where | free? | card? | works? |
|---|---|---|---|---|
| **The website** | **Vercel Hobby** | yes | **no** | **already live** |
| **The cloud, for real** | **your own machine + Cloudflare Tunnel** | yes | **no** | **yes** |
| **The cloud, for demos** | **GitHub Codespaces** | yes, 60h/month | **no** | yes, but it stops when you close the tab |

**Nothing else.** Not because I have not looked, but because of one number: **a headless Chromium
needs about 1.4 GB**, and every genuinely free, no-card container host on the market gives you
**256 MB to 512 MB.**

---

## Why Oracle is out, and I was wrong to recommend it

I put Oracle Cloud Always Free at the top of the runbook. **It cannot work for you**, and Oracle
says so in their own FAQ:

> **"We accept credit cards and debit cards that function like credit cards. We do not accept debit
> cards with a PIN** or virtual, single-use, or prepaid cards."

**An Indian debit card with a PIN is explicitly refused.** Oracle also places a **$1 authorization
hold** at signup — refunded in 3–5 days, but it needs $1 available on the card, and you have said
there is no money on it.

So the 4 cores and 24 GB are real and free, and **you cannot get through the door.** I should have
checked this before writing a runbook around it.

*(The one exception: if you sign up through **Oracle Academy** as a student or educator, Oracle says
"no requirement to enter a credit card." If you have any student status, that door is open.)*

## And Hugging Face is out too, since 2026

I also listed Hugging Face Spaces. **Their Hub docs now say:**

> "Gradio and Docker Spaces run on compute and **require a paid plan to create**: PRO for personal
> accounts."

**Docker Spaces are no longer free.** Static Spaces are — but a static page cannot run a browser.

## The rest, and the one number that kills them all

| host | card? | RAM | verdict |
|---|---|---|---|
| **Render** | **yes**, even for free web services | 512 MB | card, **and** too small |
| **Koyeb** | usually no, "some regions require" | 512 MB | **too small for Chrome** |
| **Back4app** | **no card at all** | **256 MB** | **Chrome will not start** |
| **Google Cloud Run** | yes (billing account) | — | card |
| **Railway** | no card for the $5 trial | — | **30 days, then gone** |
| **Fly.io** | yes for most accounts | — | card |
| **Cloudflare Workers** | no | V8 isolate, not a container | **cannot run Chrome** |

**Back4app is the frustrating one.** It is genuinely free with no card, which is exactly what you
asked for — and 256 MB is a quarter of what one browser needs. **It is not close, and no amount of
configuring fixes it.**

---

## What to do instead, in order

### 1. The website — Vercel Hobby

**Free, no card, and you have already done it.** It is live at `openwebhands-docs.vercel.app`.

Vercel Hobby is free forever for personal projects and **never asks for a card.** One thing to
remember: it is licensed for **non-commercial** use. That is fine now, and it is the first thing to
change if this ever makes money.

**The only action:** set Root Directory to `site` in the project settings, because the site moved.
Then every push deploys.

### 2. The cloud — your own machine

**This is the real answer, and it is not a consolation prize.**

```bash
git clone https://github.com/AMRITO-KUNDU/openwebhands
cd openwebhands
docker compose up -d          # the engine + Chrome, from the repo's own compose
```

Your laptop has **8 or 16 GB of RAM** — more than every free host on that list combined, and more
than Hugging Face's 16 GB once you subtract the shared overhead. **It runs as many browsers as your
machine can hold, forever, for nothing.**

Then give it a public HTTPS address with a **Cloudflare Quick Tunnel**. This is the best find in
this document, and it is better than I expected:

```bash
# install cloudflared, then ONE command:
cloudflared tunnel --url http://localhost:8080
```

Cloudflare's own docs, on Quick Tunnels: **"No account, no domain, no cost."** It prints a random
`trycloudflare.com` URL and your engine is on the internet, with TLS, **without you creating an
account, entering a card, or owning a domain.**

**And since `cloudflared` 2026.9.3 you can lock it to yourself, still accountless:**

```bash
cloudflared tunnel --url http://localhost:8080 --allowed-mail you@example.com
```

Visitors prove they own an allowed address with a one-time PIN, and **nobody on either side needs a
Cloudflare account.** That is a public URL only the people you name can open — which is exactly what
you want while you are showing this to five people.

**The tunnel is outbound-only**, so you do not need a static IP, port forwarding, or a router you can
configure. That is the part that usually stops people, and it is solved for free.

**Two caveats, and the second one matters.** Quick Tunnels have a **200 concurrent request limit**,
and **they do not support Server-Sent Events.** So `/events`, the engine's SSE stream, **will not
work through a Quick Tunnel.** MCP, the live view and the dashboard will. If you need `/events`, a
named tunnel does support it — but that needs a domain on Cloudflare, and a domain costs money. **For
now, know that one endpoint is unavailable and everything else works.**

**The honest caveats:** it is up when your machine is up, and your home upload speed is the
ceiling. For early users and demos, that is a real limitation. **It is also the only option that
actually works**, and it has an advantage the clouds cannot match: **your latency, your region, your
data.** Browserbase has no India region. You are in India.

### 3. For showing people — GitHub Codespaces

**Free, no card, and it runs Docker.** GitHub's own words: *"GitHub will provide users in the free
plan 120 core hours or 60 hours of run time on a 2 core codespace, plus 15 GB of storage each
month."* That is 8 GB of RAM and enough for about five browsers.

**And it cannot surprise you with a bill.** From the billing docs: *"If your account does not have a
valid payment method on file, usage is blocked once you use up your quota."* **No card means it
stops, not that it charges you.** That is the right behaviour and worth knowing.

```bash
# in a Codespace on the repo
docker compose up -d
# then forward port 8080, and Codespaces gives you a public HTTPS URL
```

**The catch, and it is a big one: a Codespace stops when you close it**, and the free hours are a
monthly pool. **This is a demo machine, not a service.** Use it to show someone the thing working,
not to host it.

**One more honest warning:** Codespaces gives a URL that anyone can reach while it is running. Do
not leave an unauthenticated engine exposed on it. Set `OPENWEBHANDS_TOKENS` first.

---

## What this means for the cloud plan

**The free tier I designed assumed Oracle, and Oracle is closed to you.** So the plan changes:

| | was | now |
|---|---|---|
| **Machine** | Oracle Always Free, 24 GB | **your own machine** |
| **URL** | an Oracle public IP | **Cloudflare Tunnel** |
| **Cost** | ₹0 | **₹0** |
| **Always on** | yes | **only when your machine is on** |
| **Capacity** | ~15 browsers | **as many as your RAM holds** |
| **Region** | your Oracle home region | **your room** |

**Nothing in `cloud/` changes.** It was built to not care where the engine runs — that is what the
boundary is for. Point `OPENWEBHANDS_URL` at `localhost:8080` instead of a cloud host and the whole
stack works unchanged. **The two-sandbox separation you asked for is exactly what makes this
swap free.**

## The one thing worth spending money on, when you have some

**A ₹500/month VPS from an Indian provider** — E2E Networks, DigitalOcean's Bangalore region, or
Hetzner. **Indian providers take UPI**, which the American clouds do not, and ₹500 buys 4 GB, which
is enough for two or three browsers.

**That is the first real upgrade**, and it is worth knowing the number: **₹500/month, payable by
UPI, is the point at which this stops being a laptop and becomes a service.** Until then, the laptop
is genuinely fine, and it is free.
