# How the rivals actually work, driven live

*Browserbase and browser-use are not connected to this agent. Firecrawl is — and Firecrawl's
interact tool opens a real remote browser with a CDP endpoint and a live view. So I drove one.*

---

## I was the harness

`firecrawl_firecrawl_interact` returned a live session:

```
sessionId             01a16df3-beb9-7324-9e1d-e0f6fed3524d
cdpUrl                wss://hangar.firecrawl.dev/cdp?token=...
liveViewUrl           https://hangar.firecrawl.dev/live#...
interactiveLiveViewUrl  (the same, with input)
```

That is a real Chrome on someone else's machine, addressable over the Chrome DevTools Protocol,
with a URL a person can watch. I navigated, scrolled and read the accessibility tree off it — the
`stdout` in the result is the AX tree, with `ref=e18` style node ids, which is the same shape
OpenWebHands emits. **The thing we built is the thing that was driving them.**

---

## Browserbase: the whole ladder, read off the live pricing page

| | **Free** | **Developer** | **Startup** | **Scale** |
|---|---|---|---|---|
| Price | $0/mo | **$20/mo** | **$99/mo** | Custom |
| Concurrent browsers | **3** | 25 | 100 | 250+ |
| Browser hours | **1** | 100, then **$0.12/hr** | 500, then **$0.10/hr** | usage |
| Agent runs | 3 | 15 | 50 | custom |
| Search calls | 1,000 | 1,000, then $1–7/1k | same | usage |
| Fetch calls | 1,000 | 1,000, then $1/1k | 10,000, then $0.50/1k | usage |
| **Proxies** | **none** | **1 GB, then $12/GB** | 5 GB, then **$10/GB** | usage |
| **CAPTCHA solving** | **NO** | Yes | Yes | Yes |
| **Stealth mode** | **No** | Basic | Basic | **Advanced** |
| Data retention | **7 days** | 30 days | 30 days | 30+ |
| Model Gateway | $5 tokens | pay as you go | pay as you go | pay as you go |

### What that table actually says

**CAPTCHA solving, proxies and stealth are the paywall.** The free tier has none of the three, and
"Basic" stealth only arrives at $20. **Advanced stealth is Scale-only.** So the three things that
make an agent actually get through a hard site are exactly the three things you cannot try for free.
That is a deliberate funnel, and it is the most useful thing on this page.

**Proxies at $12/GB is where the margin is.** Browser hours are $0.10–0.12. A single gigabyte of
residential proxy costs **a hundred times a browser hour**. Their own marketing pushes you toward
proxies ("pairing with proxies improves success rates"), and the pricing makes it the real revenue
line. **Browser time is the loss leader; proxy traffic is the business.**

**No Asia Pacific region.** US East, US West, EU Central, UK — and *"Asia Pacific: available upon
request for enterprise customers."* **There is no India region.** Every Indian agent using
Browserbase is reaching a browser in Virginia or Frankfurt.

**No on-prem, ever.** Their FAQ is direct: *"we don't offer on-prem deployment."* For customers who
need it they offer *"consulting services to help architect hybrid deployments."* **That is the gap
OpenWebHands lives in**, and it is not a gap they intend to close.

**Their own capacity maths, from their page:** *"A typical web scrape runs in under 2 minutes. 100
hours is roughly 3,000 page-level tasks."* One free hour is therefore **~30 page tasks.**

---

## browser-use: a different shape entirely

| | |
|---|---|
| **Browsers** | **$0.02 / hour**, plus **$5/GB** residential proxy (on by default) |
| **Browser Agents** | model cost **+ 20%** |
| **Own / direct proxy** | $0.20 / GB |
| **Minimum top-up** | $5, unlocks every model |
| **Credits expire** | Never |
| **Free** | $1 once, per person, no card |
| **Billing granularity** | rounded up to whole minutes, 1-minute minimum |

**Concurrency is sold by total paid, not by month:**

```
$0 paid      →  10 concurrent sessions
$100 paid    →  50
$1,000 paid  →  250
$5,000 paid  →  500
$25,000 paid →  1,000
```

**That is a different business model from Browserbase and worth understanding.** Browserbase sells
a monthly subscription with an included allowance. browser-use sells **prepaid credit and gates
concurrency on lifetime spend** — so a $25,000 customer gets 1,000 parallel browsers with no monthly
fee, and a $100 customer gets 50. It rewards commitment rather than use, and it means their revenue
is a balance sheet item rather than a subscription.

**They also run a model gateway at market price + 20%.** A browser company selling tokens with a
20% markup, alongside a browser at two cents an hour, tells you which line item they expect to
matter.

**And proxies are on by default at $5/GB** — cheaper than Browserbase's $12, and the same insight:
the traffic is the product.

---

## WhatsApp, which is the most instructive thing here

browser-use ship `examples/apps/msg-use` — an agent that logs into WhatsApp Web and schedules
messages. Their README says:

> **Persistent session (no repeated QR scanning)**

The code says something else. From `login.py`:

```python
browser_session = BrowserSession(
    headless=False,          # Show browser
    user_data_dir=...,       # persistent profile
    storage_state=... if exists else None,
)

task = """
3. If you see a QR code, tell the user to scan it with their phone
4. Wait patiently for the login to complete
"""
...
print("Note: For now, you'll need to scan the QR code each time.")
print("We'll improve session persistence in a future update.")
```

**Four things, and the last one is the story:**

1. **`headless=False`** — a visible browser. Not a cloud session, not a screenshot.
2. **The prompt tells the LLM to say "scan it."** The agent's contribution to the hardest part of
   the problem is a sentence asking the human to do it.
3. **A person at the machine, with a phone.** The QR is not read, not relayed, not solved.
4. **The code prints, in the same file that claims persistence, that persistence does not work.**

**The README and the program disagree, and the program is right.** That is not a criticism of
browser-use — WhatsApp Web has no API and no QR relay, so there is genuinely nothing else to do
without a phone. **It is the honest boundary of the whole category**, and it is worth knowing
because it is the exact case our `browser_ask` flow was built for.

---

## What this means for us

**1. CAPTCHA, proxies and stealth are the paywall — and we give two of the three away.** We clear
Cloudflare interstitials and the reCAPTCHA / hCaptcha / Turnstile checkbox with no account. That is
a **$20/month feature at Browserbase** and it is free here. Lead with that.

**2. Proxies are the real revenue line, and we have none.** $12/GB at Browserbase, $5/GB at
browser-use, and we ship no proxy network by choice. That is honest but it means **we cannot compete
on the hard-target use case at all** — the one where the money is. Know it rather than discover it.

**3. There is no India region.** Both are US and EU. For an Indian user, that is 150–250ms of
latency on every action, on top of the payload cost. **"Runs on your machine, in your region, at
your latency" is a real argument that neither can answer.**

**4. On-prem is refused, permanently.** Their FAQ says so and offers consulting instead. This is
the single clearest differentiator in either document.

**5. WhatsApp is winnable.** Their answer is a prompt and a person, and their own code admits the
session does not persist. **Our `browser_ask` shows a live crop of the QR, takes the answer back
through the same uniform ask path, and our profile persists.** On this specific, hard, high-demand
task we are not behind — we are ahead.

---

## Appendix: what their pages say that their docs do not

*Four screenshots of the live sites — both homepages, browser-use's expanded footer, and their
GitHub README. Screenshots are not a substitute for a page, but a homepage says things a docs site
never will.*

### browser-use attacks the paywall by name

Right on the homepage, under a heading about bot walls:

> **"The cloud browser that gets past bot walls. $0.02 an hour.**
> **No stealth surcharge, no proxy surcharge."**

That is not a feature list. **That is Browserbase's pricing table, described as a defect.** I worked
out from the docs that CAPTCHA, proxies and stealth are Browserbase's paywall; browser-use worked it
out too and put it in a headline. Alongside it, a comparative claim in large type:

> **3.0% — Headless Chrome**  vs  **90.5% — Browser Use**

A raw headless Chrome versus their stack, on whatever access test that is. **The framing is the
whole argument of the category**: plain headless gets you 3% of the way, and everything above that
is somebody's product.

### They also sell a speed claim and a cost claim

A ticker at the top of the page:

> **"SUPERFAST mode. Typical task: 14s, $0.003 in model cost. Join the waitlist."**

**Fourteen seconds and a third of a cent.** That is the number to beat on the agent side, and it is
the number our own benchmark does not measure, because we are not an agent.

### Their footer is the strategy document

Expanded, browser-use's sitemap has **seven columns and roughly seventy links**, and three things in
it are worth more than the rest:

**1. Integrations are named browsers, not protocols:**
`Claude in Chrome` · `Claude Code browser` · `Codex browser` · `Cursor browser` · `Gemini browser`
· `OpenClaw` · `MCP server` · `Browser for coding agents`

**They are not selling a browser. They are selling the browser inside each of the assistants.** One
page per coding agent, because that is where the users are.

**2. Comparisons name their rivals:**
`vs Playwright MCP` · `vs Chrome DevTools MCP` · `vs agent-browser` · `Browserbase alternatives` ·
`Kernel alternatives`

**Two of the five are competitor-alternative pages** — they have built landing pages targeting
Browserbase's and Kernel's own customers by name. That is a growth channel we have not touched.

**3. Solutions are jobs, and one of them is ours:**
`Anti-detect browser` · `CAPTCHA solving` · `Proxies` · `Login automation` · `Browser for voice
agents` · `Web scraping` · `Form filling` · `Automated testing`

### Their GitHub README shows how they segment the product

A four-way diagram, `Which Browser Use do I need?`:

```
Full Agent   →  AI Agent (LLM)      ← the hosted cloud
             →  Browser Use CLI     ← a shell
             →  Python library      ← a program
```

**Same engine, three doors, one diagram.** And a **Related Repositories** table that reveals they
are no longer one project:

| repo | what it is |
|---|---|
| **Kernel** | **cloud browser infrastructure for browser agents** |
| Browser Use Desktop | personal browser agent on desktop |
| Browser Use CLI | CLI to control browser agents |
| Web-UI | full browser control, session management, files |
| macOS Use | desktop automation for macOS |
| Browser Use Benchmark | benchmark against other platforms |

**Kernel is a whole second company**, and browser-use's own comparison page targets it. The pattern
is unmistakable: **the agent layer is the loss leader, and the infrastructure underneath it is the
business.**

They also carry **SOC 2, HIPAA, Zero data retention and a DPA** in the Company column — the
enterprise paper we do not have and are not close to.

### Browserbase's homepage is a scale argument

Where browser-use argues on access and price, Browserbase argues on size:

> **"100% of the web at production scale."**
> **"Don't use the web. Scale it."**
> **"08,760+ years saved"**

**Eight thousand seven hundred and sixty years** of browser time, saved, in the largest type on the
page. Their logos are **Microsoft, Shopify, Ramp, Lovable, Coinbase** — a funding-round wall, not a
developer wall. **browser-use shows Amazon, Anthropic, Apple, Datadog, DeepMind, DHL and FedEx.**

**Neither list has a single customer either of us could get next month.** That is the actual
competitive picture, and it is worth being clear-eyed about: they are selling to companies with a
platform team, and we are not in that conversation.

---

## The two homepages, side by side

| | **browser-use** | **Browserbase** |
|---|---|---|
| The argument | **access and price** | **scale** |
| Headline | "Agents that use the browser" | "Give your agents access to the whole web" |
| Proof | 90.5% vs 3.0% headless, $0.02/hr, no surcharges | 08,760+ years saved, 10,000+ companies |
| Logos | Amazon, Anthropic, Apple, DeepMind, DHL, FedEx | Microsoft, Shopify, Ramp, Lovable, Coinbase |
| Hero visual | **the product working** — a flight-booking agent | **a halftone mountain**, the mountain as metaphor |
| Accent | the same orange, on black | the same orange, on white |
| Sells to | developers and coding agents | platform teams and enterprises |

**Both lead with a number, and neither number is auditable.** 90.5% on an unnamed test; 8,760 years
on an unstated arithmetic. **The one thing we have that they do not is a benchmark anyone can
re-run**, and that is the only card worth playing against two companies with better logos.

### What we should take, and what we should not

**Take:** the competitor-alternative page pattern. They built pages targeting Browserbase's and
Kernel's customers. **`openwebhands alternatives` is a page we can write today**, honestly, because
we are the free self-hosted answer to both.

**Take:** the one-page-per-assistant integration pattern. We have an MCP server; they have a page
each for Claude Code, Codex, Cursor and Gemini. **Four pages, same content, different door.**

**Do not take:** the unverifiable headline numbers, and the logo wall. We have no logos, and
inventing a 90.5% would destroy the one advantage we actually hold.
