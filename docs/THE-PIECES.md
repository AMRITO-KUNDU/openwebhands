# The pieces, observed

*Browserbase is connected now. I created a real session, read every URL it returned, opened the
debugger it handed me, and released it. This is the architecture as it actually behaves — not as
the marketing describes it.*

---

## One API call, and the whole architecture is in the response

```
BROWSERBASE_TOOL_CREATE_SESSION  { browserSettings: { solveCaptchas: false }, timeout: 120 }
```

```json
{
  "id":               "e07b8c72-2fae-45b9-beed-36bc6c2fed0f",
  "status":           "RUNNING",
  "region":           "us-west-2",
  "projectId":        "65bbd7fa-2ae1-4f71-a734-f8f9bc1ed2a1",
  "createdAt":        "2026-10-24T13:07:48.330512+00:00",
  "startedAt":        "2026-10-24T13:07:48.323+00:00",
  "expiresAt":        "2026-10-24T13:09:48.323+00:00",
  "keepAlive":        false,
  "proxyBytes":       0,
  "connectUrl":       "wss://connect.usw2.browserbase.com/?signingKey=…",
  "seleniumRemoteUrl":"http://connect.usw2.browserbase.com/webdriver",
  "signingKey":       "…"
}
```

**Read that object and you have read their product.** Eight of the ten fields are things I had
listed as separate features in the teardown: regions, projects, keep-alive, proxy metering, session
timeouts. They are not features — **they are fields on a session.**

### The five things it tells you

**1. The default session is 120 seconds.** `startedAt` 13:07:48 → `expiresAt` 13:09:48. **Two
minutes**, and billing is rounded up to whole minutes with a one-minute minimum. So a session that
does nothing costs a minute; the timeout is the unit of billing.

**2. Region is `us-west-2`.** I predicted no India region from their pricing page. This is the
confirmation, from a live session: **my browser ran in Oregon.**

**3. There are two control protocols, not one.** A `connectUrl` for **CDP over WSS**, and a
`seleniumRemoteUrl` for **WebDriver**. They are not a CDP-only product — anything that speaks
Selenium can drive a Browserbase session, which is a much larger audience than CDP alone.

**4. The signing key is a separate secret from the connect URL.** The CDP endpoint is
`connect.usw2.browserbase.com/?signingKey=…` — the key is a query parameter on the WebSocket, not a
header. That is worth knowing if you are writing a client: **the auth is in the URL, so the URL is
the credential.**

**5. `proxyBytes` is metered per session, starting at 0.** Not per account — per session. That is
consistent with $12/GB and it means the meter is running the whole time, not at the end.

---

## The debugger is a hosted DevTools, per page

```
BROWSERBASE_TOOL_GET_SESSION_DEBUG_URLS  { id: "e07b8c72-…", expiresIn: 300 }
```

```json
{
  "debuggerUrl":           "https://www.browserbase.com/devtools/inspector.html?wss=connect.browserbase.com/debug/<session>/devtools/page/<page>?t=…&debug=true",
  "debuggerFullscreenUrl": "https://www.browserbase.com/devtools-fullscreen/inspector.html?…",
  "wsUrl":                 "wss://connect.browserbase.com/debug/<session>/devtools/browser/<browser>?t=…",
  "pages": [
    { "id": "B3F64D2FD640416A2254E36380D73336", "title": "about:blank",
      "url": "about:blank", "faviconUrl": "" }
  ]
}
```

**This is the piece I would not have guessed.** They do not send you a screenshot, and they do not
give you a VNC. **They host the Chrome DevTools frontend on their own domain and point it at your
session over WSS.**

That is elegant, and it explains three things I had catalogued as separate products:

- **Session Inspector** — it is Chrome DevTools, proxied. Nothing was built.
- **Live view** — the same page, `debug=true`, fullscreen.
- **Per-tab replay** — note the `pages` array: **every tab gets its own `debuggerUrl`**, its own
  page id, and its own token. That is exactly why their replay documentation says *"each tab's
  recording gets its own playlist."* The per-tab structure is in the session, not in the player.

**And a token with a lifetime.** `expiresIn` takes up to 21,600 seconds — six hours — and the URL
carries `?t=<JWT>`. **A debugger URL is a time-limited credential**, which is the right design and
one worth copying.

---

## The release, and what it cost

```
BROWSERBASE_TOOL_RELEASE_SESSION  { id: "e07b8c72-…" }
→ status: COMPLETED, endedAt: 13:08:09.141Z
```

**21 seconds of real browser time**, ended 99 seconds before it would have expired. The tool
description is explicit about why you would call it: *"ending it before its configured timeout to
avoid further charges."*

**`RELEASE_SESSION` is not a nicety. It is a billing control**, and a client that forgets it pays
for two minutes every time it needed twenty seconds. **That is a six-fold overcharge for a bad
client, and it is entirely the client's fault.**

---

## The three stacks, piece by piece

| piece | **Browserbase** | **browser-use** | **OpenWebHands** |
|---|---|---|---|
| **How you drive it** | CDP over WSS **and** WebDriver | their Python agent, or MCP | CDP, MCP, CLI, Go SDK |
| **Session handle** | `id` + `signingKey` in the URL | cloud API session | your own Chrome |
| **Where the browser runs** | us-west-2 (US only) | their cloud, or your machine | **your machine** |
| **Default lifetime** | **120 seconds** | per-session, keep-alive | as long as you want |
| **Live view** | **hosted DevTools, per tab** | their dashboard | `/live` MJPEG + `/events` SSE |
| **Replay** | HLS per tab, MP4 download | session recording | frames + manifest, MP4 with ffmpeg |
| **Proxies** | built-in residential, $12/GB, metered per session | $5/GB, **on by default** | **none — by choice** |
| **CAPTCHA** | on by default, paywalled below $20/mo | offered as a solution | two types free, no account |
| **Stealth** | Basic at $20, **Advanced at Scale only** | "no stealth surcharge" | UA-level only |
| **Identity** | Verified: real-fingerprint Chromium, + Web Bot Auth | none | none |
| **Concurrency** | by plan (3 → 250+) | **by lifetime spend** ($0 → 10, $25k → 1,000) | `max_workspaces`, your box |
| **Auth to the browser** | **signing key in the WebSocket URL** | API key | token map, per tenant |
| **On-prem** | **refused** | desktop app | **it is the product** |
| **Region for India** | **none** | none | **yours** |

---

## What I would take, and what I would not

### Take: the hosted DevTools trick

**They did not build a session viewer. They proxied Chrome's own.** One iframe pointing at
`inspector.html?wss=…` gives you a full debugger, a live view, and per-tab inspection, for the cost
of a reverse proxy.

**We already emit `/live` as MJPEG and `/events` as SSE.** A page that iframes
`chrome://inspect`-style DevTools over our CDP port would give the same thing, from the same browser,
with no new engine. **That is a small piece of work with a large return**, and it is the one thing
in their stack I would copy outright.

### Take: a short-lived debugger token

Their debug URLs expire and take an `expiresIn`. Ours are open on the same port as everything else.
**A debugger URL should be a credential, not a URL.**

### Take: the release-before-timeout discipline

Their own tool documents `RELEASE_SESSION` as a way to stop paying. **Our `workspace_idle_minutes`
does the same thing, but as a background sweep rather than an explicit call.** Worth exposing as a
verb so a client can say "I am done" and free the slot immediately.

### Do not take: the 120-second default

It is a billing decision dressed as a default. **A two-minute session is the wrong shape for the
work this category does** — a research agent reading twelve pages, a checkout flow, a form. Our
idle-based recycling is the honest version of the same idea: **hold the browser while it is being
used, release it when it is not**, rather than charging by the clock.

### And the honest gap

**They hand you a browser in Oregon with a residential proxy and a real fingerprint. We hand you
your own machine with none of those.** For an Indian agent reading a public page, ours is faster and
free. **For an agent that has to look American, we have nothing**, and no amount of payload
efficiency closes that. The proxy network is the one thing on this page we cannot answer, and it is
where their margin lives.
