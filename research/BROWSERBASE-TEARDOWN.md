# How Browserbase works

*Written from their public documentation and their llms.txt, October 2026. This is analysis in
our own words — not their code, and not their copy. Nothing here was lifted; the only things
quoted are feature names, which are facts about their product.*

---

## What they are now, versus what they were

They started as **cloud browsers**. Headless Chrome, one API key, spin up a session, connect
Playwright or Puppeteer over CDP. That was the whole product, and it was a good one.

They are no longer that. Their own framing now:

> **Browsers remain the core.** Search, Fetch, Agent Identity, Functions, and the Model Gateway
> are the supporting primitives that make browser agents fast, reliable, and cheap to run.

**The strategic move is worth studying, because it is the move we have to decide about.** They
noticed that teams building browser agents were stitching together five vendors — search, fetch,
browsers, models, deployment — and they decided to sell all five under one key. Their words for
why: *"APIs see ~15% of the web; agents need the other 85%."*

That is the same thesis we hold. They are monetising it as a platform; we are shipping it as a
library.

---

## The stack, as they describe it

| piece | what it is | what it competes with |
|---|---|---|
| **Browsers** | Fleets of headless sessions, 2 vCPU each, globally distributed, isolated, SOC-2 | Steel, Hyperbrowser, Anchor, our own browser plugin |
| **Search API** | Web search built for agents, one query in, results out | Exa, Tavily, Brave, Serp |
| **Fetch API** | URL → clean markdown or JSON, **through a proxy network** | Firecrawl, Jina Reader |
| **Agent Identity** | Partnerships (Cloudflare, Stytch, Fingerprint, Vercel) plus 1Password for credentials — *"moving from sneaky/undetected to upfront and credential-first"* | Nobody sells this well yet |
| **Functions** | Run your code next to the browser, <5ms, no queue to maintain | Vercel, Cloudflare Workers, but browser-adjacent |
| **Model Gateway** | Their key gives access to major models, one bill | OpenRouter |
| **Stagehand** | The SDK: `act`, `extract`, `observe`, self-healing, **action caching** | Playwright, and us |
| **Contexts** | Persistent cookies, localStorage, auth state across sessions | Our profile support |
| **Observability** | Logs, live view, session replay | Our live view, recording and SSE |

Scale, as they state it: **35M browser sessions a month, 10,000+ companies**, Ramp, Microsoft,
Vercel, Commure, Lovable among them.

---

## Four things they do that we should learn from

**1. "Agent Identity" is the sharpest idea in the category.**

Everyone else solves bot walls by being sneakier — fingerprint randomisation, residential
proxies, patched Chrome. Browserbase is doing the opposite: **partnerships with the companies
that run the walls** (Cloudflare, Stytch, Fingerprint), plus a credential manager, so an agent
arrives *identified* rather than disguised. Their line is exactly that — from sneaky to
credential-first.

That is a genuinely different bet, and it is the one that scales. It also reframes the whole
CAPTCHA conversation: the answer may not be "solve it better", it may be "be someone the site
already trusts."

**We cannot do this alone** — it needs commercial agreements. But it is the thing to watch, and
it is the argument for a hosted tier eventually.

**2. Action caching is a shipped, quantified win.**

Stagehand's automatic action caching: *"up to 2x faster, ~30% cost reduction on repeated
actions."* That is the deterministic action cache I cancelled twice as the biggest speed lever
left. They shipped it and put a number on it. **That should move up our list.**

**3. The site is a machine for one sentence.**

Their homepage structure, in order:

1. Hero: *"Give your agents access to the whole web"* + one line + two CTAs
2. Platform tabs: Browsers / Stagehand / Templates / Docs
3. **"10,000+ companies building beyond the API"** — social proof immediately, before features
4. "See what agents can do" — Search, Fetch, Browser-as-a-Service, each with *Try for free*
5. "Use the whole web like it's an API" — the thesis, in five bullets
6. **Eight use-case cards**, each ending in *Get started* — job applications, price watching,
   form filling, broken-flow detection, research at scale
7. **"There's a template for that"** — 30+ ready-made starting points
8. "Zero setup. Real results." — three steps, no jargon
9. Footer, with a giant wordmark

**The pattern: proof before features, and a call to action every single screen.** Our site leads
with the idea and the benchmark, which is right, but we have **no templates and no per-use-case
cards**. Both are cheap to add and both are what a visitor is actually looking for.

**4. "Try for free" appears seven times on the homepage.**

No pricing page needed in the first scroll — just an invitation, repeated. We have a single
"Start for free" in the nav.

---

## Where we genuinely differ, and it is not a small thing

**They run the browser for you. We run it on your machine.**

That is the whole difference, and it cuts both ways:

| | Browserbase | OpenWebHands |
|---|---|---|
| Where the browser runs | their cloud | your hardware |
| Who holds the credentials | them, via 1Password | you, in your own profile |
| Proxies and stealth | included | you buy them |
| Anti-bot | partnerships + identity | we clear the two free challenge types |
| Cost | per session | free |
| Air-gapped | impossible | works |
| Data residency | theirs | yours |

**Their model cannot work air-gapped, and ours cannot work at 35M sessions a month without
infrastructure we do not have.** Those are not the same product with different prices; they are
answers to different questions.

**The honest read: they are selling convenience and reach; we are selling control and cost.**
Both are real markets. Ours is smaller and harder to monetise, and it is the one where nobody
can revoke your access.

---

## What I would take, ranked

1. **Action caching.** They quantified it; we have not built it. Biggest speed lever left.
2. **Per-use-case cards on the homepage**, each with its own call to action. Eight of them on
   theirs. We have three paragraphs in a Solutions page.
3. **Templates.** "There's a template for that" is doing enormous work on their site. We have a
   demo and a corpus; we could ship the corpus as templates.
4. **A "Try for free" repeated down the page** rather than once in the nav.
5. **The persistent-context idea made explicit.** We have profiles; we have never once said
   "your agent stays signed in, and the cookie never leaves your machine."
6. **Watch Agent Identity.** If credential-first becomes the way sites accept agents, a
   self-hosted layer with no identity story has a ceiling.

---

## What I did not do, and will not

**I did not save their HTML or CSS into this repository.** Reading a public page to study its
structure is one thing; committing another company's code into your project is copyright
infringement, and it is the same reason the site copy is written from scratch rather than
substituted.

**The palette and the layout pattern are fair to follow** — colours and section order are not
protectable. Their source files are.

---

## Appendix: what the pages actually look like, rendered

*I could not reach these sites from the sandbox, and Browserbase and Firecrawl are not
connected to this agent. What I do have is Cloudflare's browser rendering, so both pages were
rendered with a real browser at 1366×900 and captured full-page — browserbase.com at
1366×7986 and browser-use.com at 1366×5531 — along with their markdown.*

### Both use the same orange

Browserbase: `#ED4304` on a periwinkle halftone ground. Browser-use: a near-identical orange
on black. **Two of the loudest products in this category independently arrived at the same
accent**, which is worth knowing if we ever pick a different one.

### Browserbase's most identifiable device is a highlight box

The headline is not orange text. It is **black text inside a solid orange rectangle** —
"Give your agents access to the whole web", with the box breaking across two lines. The same
treatment repeats in section headings, where only the operative words sit in orange
("See what *agents can do* on the web"). It is the thing you would recognise from a thumbnail.

The rest of the hero is a **halftone-dithered mountain** — a deliberate art direction, not a
screenshot, and the same treatment runs through the whole page.

### Browser-use puts the product inside the hero

Their hero is an illustrated scene with the headline on the left and, on the right, **a
browser mockup of the agent solving a CAPTCHA** — "Select every square with a bridge" with
the correct squares ticked. The product is demonstrated before it is described.

Underneath: an orange primary button and a dark secondary one, then "$1 free credit for
eligible signups. No card." Then a logo row — Amazon, Anthropic, Apple, Datadog, DeepMind,
DHL, FedEx, Flexport.

### The shared skeleton

Both, in this order:

1. Nav with a primary pill on the right
2. Hero: big headline, one sub-line, **two CTAs**, a visual that shows the product
3. **Logo row** — proof before features
4. A section heading where the operative words are accented
5. Feature blocks, each with its own call to action
6. Templates or use cases
7. Footer

### What we changed as a result

Our hero was plain black text on white with a benchmark chart under it. It now uses **the
highlight box on the last word** ("the page. *Once.*") and shows **the demo running in the
hero** instead of a scoreboard. The chart moved down into its own section, because a hero
should show the product and a benchmark is evidence for later in the page.

**The one thing we cannot copy is the logo row.** Both of them lead with named customers.
We have none, and inventing them would be the single most damaging thing we could put on that
page.

---

## Appendix 2: from their actual documentation

*Scraped with Firecrawl: 247 documentation URLs mapped, eight read in full. Everything below is
from their published docs.*

### "Verified" is a browser, not a partnership

I had this wrong in the first version. I described Agent Identity as partnerships — Cloudflare,
Stytch, Fingerprint — and left it there. It is also a **product**:

> *Verified sessions use a purpose-built Chromium browser with real browser fingerprints that
> Browserbase's bot protection partners recognize.*

**Real fingerprints, not randomised ones.** That is a different engineering bet from everyone else
in the category, who generate a plausible-looking fingerprint and hope. Theirs is a Chromium they
build, with fingerprints their partners have agreed to recognise. Scale plan only, and **Verified
sessions default to Windows while non-Verified always use Linux** — which tells you how much of
"looking real" is the operating system.

### Web Bot Auth: agents that sign their own traffic

> *Identify your browser traffic with cryptographic signatures so participating websites can
> recognize it.*

This is the thing to watch. Not a disguise — **a signature**. An agent arrives saying who it is,
verifiably, and a participating site lets it in. That is the whole "sneaky to credential-first"
argument in one feature, and it is an open standard rather than a product.

**If Web Bot Auth becomes how sites accept agents, a self-hosted layer with no identity story has a
ceiling.** Not today. But it is the direction, and it is the one thing here I would watch monthly.

### The rest, briefly

| | |
|---|---|
| **CAPTCHA** | on **by default for every session**, up to 30 seconds, pairs with proxies, custom selectors for non-standard ones. Their own docs carry a compliance line: use it only for workflows users and site owners authorise |
| **Proxies** | managed residential, `proxies: true`, **200+ countries**, geolocation by country / US state / city, and routing is *best effort* — the closest proxy is used if none exists locally |
| **Session replay** | **HLS per tab** for embedded playback, **MP4** download, and an inspector in the dashboard beside the network log |
| **Concurrency** | two limits, not one: **max concurrent browsers**, and a **session creation rate per 60 seconds**. Both return 429 |
| **x402** | see below — this one matters most |

### x402 is the interesting one

```
POST /browser/session/create
{ "estimatedMinutes": 30 }

→ 402 Payment Required
→ pay in USDC on Base, from a wallet
→ session
```

**An agent pays for a browser with a stablecoin and gets one. No account. No API key. No signup.**

That is not a gimmick. It is a different answer to "who is this and how do they pay", and for a
product whose entire pitch is *no account, no key*, it is the only hosted tier that keeps that
promise.

---

## What this changes for us

**1. `max_workspaces` is half a limit.** They rate-limit **session creation** as well as concurrency,
and we only cap concurrency. Someone can create and drop sessions in a tight loop, and the
concurrency cap never fires because nothing is ever concurrent. **That is a real hole in the cloud
plan**, and it is a small fix.

**2. Web Bot Auth is the strategic risk.** Not this year. But if sites start accepting signed agent
traffic, "we run on your machine and sign nothing" stops being a virtue.

**3. x402 may delete the entire signup flow.** See `CLOUD.md`.
