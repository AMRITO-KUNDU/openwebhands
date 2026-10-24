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
