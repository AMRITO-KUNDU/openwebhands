# Resilience: what "works everywhere" actually takes

This is the plan for making openwebhands work on real pages — shopping, forms,
mock tests, PDFs, multi-page flows — and it starts with an honest sentence.

**Nothing works on 99 of 100 pages.** Playwright, browser-use and every
commercial tool in this space break on real sites, which is why they all ship
retry logic, self-healing selectors and a support queue. A promise of 100% is a
promise to be wrong later. What *is* achievable, and what this document is about,
is raising the rate from "breaks on the first real page" to "works on almost all
of them, and fails in a way you can act on".

The good news, from this project's own evidence: **every failure we found on a
real page was a resilience failure, not a missing feature.** The verbs were
enough. What was missing was never giving up at the wrong moment.

## The evidence

Running a corpus of five real pages and three fixtures, before and after:

| | before | after |
|---|---|---|
| pages passing open + look + read + find | 2/8 | **8/8** |
| github.com | 71s, then failed | **20s, passed** |
| huggingface.co | 36s, partial | **15s, passed** |

Every one of those wins came from resilience work. Not one new tool was added.

## What the failures actually were

Five bugs, all found by real pages, none by the fixtures:

1. **The daemon died after 30 seconds.** rod's `page.Timeout(d)` sets an *absolute*
   deadline from the moment it is called, so the tab's page context expired for
   good. Every later call failed instantly. A long-lived daemon was unusable, and
   no unit test could see it.
2. **An action could hang forever.** An element resolved through the deep path
   does not inherit the page timeout, so rod waited with no bound at all.
3. **`read` failed on any long page.** It used rod's `Element("body")`, which waits
   for visibility and stability — which a tall article never satisfies — so
   Wikipedia timed out while its text sat there, 20,000 characters of it.
4. **A slow load was treated as a failure.** Real pages never finish loading.
5. **The page was scanned twice per action**, doubling the cost on exactly the
   heavy pages that needed the budget.

Notice the shape: **nothing was missing. Things were giving up, hanging, or
looking in the wrong place.**

## The ladder (what we do now)

Modelled on what Playwright proved works, implemented in our own terms:

- **Never hang.** Every action is bounded at the one point all actions pass
  through, and the bound is a fresh context per call — never an absolute deadline
  baked into a long-lived object.
- **Actionability before action.** Visible, enabled, not still moving, and
  *receiving the pointer*. rod implements all four; we were using two. An element
  under an overlay is not clickable however visible it looks, and a transient
  overlay is waited out rather than reported.
- **Escalate the locator.** Exact name → substring → significant words. "the Email
  field" resolves to the Email field, because that is how a model phrases a target.
- **Refuse rather than guess.** An ambiguous name returns the candidates and their
  landmarks and clicks nothing. A covered element is not clicked through. A
  misclick is a failure, not a cost of doing business.
- **A slow load is a success if we arrived.** What matters is being on the URL with
  a usable DOM, which the next command proves anyway.
- **Scan once per action.** The delta's "before" is what the caller last saw, kept
  in memory, not a second page scan.

## The parts we chose, and why

Where a part already has a best-in-the-world implementation, we use it, behind the
interface it belongs to. A part, not the whole: swapping one is a new plugin.

| Part | Chosen | Measured | Why this one |
|---|---|---|---|
| **Main-content extraction** | `go-trafilatura` (pure Go) | F1 **0.960** article benchmark; strongest precision of the heuristic family on WCXB (2,008 mixed pages) | Best-measured open extractor. Precision is what an agent needs — boilerplate costs context and misleads. Pure Go: no subprocess, no runtime. Bundles Readability + Dom Distiller as fallbacks. |
| **Page representation** | Chrome's **accessibility tree** via CDP | — | Already computed by the browser for screen readers, so it is free, and it is what the field converged on: Playwright MCP, chrome-devtools-mcp and cdp-browser-mcp all read it rather than walking the DOM. It filters decoration and hidden subtrees for free. |
| **Actionability** | rod's own waits (Playwright's model) | — | Visible, enabled, stable, and *receiving the pointer* — the four checks Playwright standardised. rod implements all four; we were using two. |

Rejected, for now, with reasons:

- **A DOM walk for element discovery.** It duplicates what the AX tree already
  knows and is the slow half of a scan. Kept only as the deep path for what the
  accessibility tree omits.
- **`DOMSnapshot.captureSnapshot` for layout and computed styles.** A single call
  returns the whole tree with styles in ~60 ms, against 500–1,500 ms for per-node
  `CSS.getComputedStyleForNode` (Lighthouse's own measurement). Worth doing when
  layout data is needed in bulk; not yet needed, because visibility is decided in
  one in-page pass.
- **Swapping rod for chromedp.** Every rod problem so far was our misuse, and its
  actionability helpers are the thing we most needed.

### The numbers

| | before | after |
|---|---|---|
| `read` on Wikipedia | 20,359 chars, including nav and footer | 17,588 chars of article |
| `look` on Wikipedia | 135,885 bytes / 2,469 lines | **47,878 bytes / 1,208 lines** |
| `look` whitespace | 43% of output | 19% |

## What to take from the battle-tested projects

Our plugin architecture makes each of these a swap, not a rewrite — the browser
is behind `contracts.Browser`.

| Take | From | Why |
|---|---|---|
| **Actionability semantics** | Playwright | The gold standard. rod already implements them; we now use them. **Done.** |
| **Auto-waiting + retry with escalation** | Playwright, Stagehand | The single biggest lever on success rate. **Done.** |
| **Self-healing locators** | Stagehand, Playwright | When a ref dies, re-find by role+name rather than failing. Partly done (we re-resolve on retry); extend it. |
| **Download handling** | Playwright, Puppeteer | Receipts, statements, exports. **Done (v0.27).** |
| **PDF text extraction** | `pdf.js`, or a Go reader | "PDF anything" needs reading PDFs, not only printing them. Not built. |
| **Popup / new-tab following** | Playwright | **Done (v0.28).** |
| **A page corpus** | nobody, honestly | The incumbents' numbers are self-reported. A public, reproducible corpus is the one credibility asset nobody has. Started: `scripts/corpus-test.py`. |

**On swapping rod for chromedp:** I would not, yet. rod gave us three bugs, but
each was a *misuse* on our side (an absolute deadline, a missing bound, a wait we
did not need), and rod's actionability helpers are the thing we most needed. A
swap is a large rewrite with no guaranteed payoff. If rod does become the
limiter, the contract already makes `browser-chromedp` an additive plugin rather
than a migration.

## What we will not do

**Evasion is not on this list, and not only for principle.** Article VI forbids
it, and it is also the wrong bet: detection is an arms race you fund forever,
against a vendor whose whole product is detecting you. A tool that depends on
being undetectable is a tool that breaks on a Tuesday. Resilience — waiting
properly, retrying, resolving the way a person would — is work that keeps its
value. If a site blocks automation outright, that is a support conversation, not
an engineering problem we will win by escalation.

## How to know it works

```bash
python3 scripts/corpus-test.py     # a pass rate over real pages
python3 scripts/live-test.py       # 29 behavioural checks, offline
```

The corpus is the honest instrument. **Grow it.** Every page that fails becomes a
regression test, and the score becomes the claim. A number from a corpus anyone
can run is worth more than any benchmark we could quote.

## What I would build next, in order

1. **Grow the corpus to 50+ pages** across the categories that matter. Five real
   pages and six fixtures is a start, not a score. The corpus is the instrument;
   everything else is measured by it.
2. **Read PDFs**, not just print them — "PDF anything" needs both.
3. **Self-healing locators** — when an element dies mid-flow, re-find it by
   description instead of failing the run.
4. **File chooser** — some uploads go through a native dialog rather than an
   `<input type=file>`.

The first item is the one that makes the rest measurable. Everything after it is
ordinary work with a scoreboard.
