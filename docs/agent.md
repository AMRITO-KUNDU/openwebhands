# Agent workspace

The browser is a working surface for a model, not a model itself. The same native browser engine supports shells and MCP clients, with stable document-bound references and a compact observation after each action.

## Shell

```sh
openwebhands agent open https://example.com
openwebhands agent click @e1 --expect-text "Expected visible text"
openwebhands agent verify --expect-url /expected
openwebhands close
```

Always choose the actual reference in the observation. A new document returns a fresh tree. An ordinary page change returns a small structural diff, including passive text and status changes as well as controls. The previous CLI works unchanged; agent mode enables observation by default.

Use `--session NAME` for independent browsers, and `--json` when your harness needs structured receipts. Use `agent connect auto URL` for an explicitly enabled and approved local Chrome debugging connection; the URL opens a new tab.

On long search and shopping pages, narrow the tree without dropping the context next to the control:

```sh
openwebhands agent snapshot --filter "Archer T3U Plus" --context 6 --wait-ms 15000
```

Positive context keeps the complete matching semantic item, form or dialog, including its facts, field values, choices and actions. For ungrouped content it retains the requested nearby lines (up to 12). Global alerts and page status remain visible without mixing unrelated product controls. Filtering scans the full native tree before selecting context, so the compact page text budget cannot hide a late match. Context zero is an explicitly narrow match-only view. References remain bound to live nodes. It does not fetch or guess missing product details. In MCP, call `snapshot` with `{"filter":"Archer T3U Plus","context":6,"waitMs":15000}`. The wait is optional and bounded (up to 30 seconds); absence is an explicit not-found error, not an empty success. A browser navigation error stops the wait immediately. Each observation is read-only. No click, fill or navigation is replayed.

For a known next observation, combine it with an action:

```sh
openwebhands agent open https://www.amazon.in/ --observe-filter "Search Amazon.in"
openwebhands agent fill @e9 "best wifi dongle"
openwebhands agent press Enter --observe-filter "Archer T3U" --observe-context 6 --observe-wait-ms 20000
```

The reference above is illustrative: always use the live ref from the first result. The focused tree is a fresh snippet rather than a delta baseline. The optional wait only repeats observation; action success and observation failure are distinct, so the caller never needs to replay an input just because its observation timed out.

## MCP

Any MCP-capable agent can use the same mode:

```json
{
  "mcpServers": {
    "openwebhands": {
      "command": "openwebhands",
      "args": ["agent"]
    }
  }
}
```

Three tools: `run`, `snapshot`, `screenshot`.

```json
{"op":"goto","url":"https://example.com"}
{"op":"click","id":"1-42","expect":{"text":"Expected visible text"}}
{"op":"verify","expect":{"url_contains":"/expected"}}
```

For the same focused action observation, pass `{"op":"goto","url":"https://example.com","observe_filter":"Search","observe_context":4,"observe_wait_ms":10000}`.

The first action exposes the page; the next action reports what changed. Use `snapshot` to recover from a stale ref or to request a different view, and `screenshot` for visual content or uncertainty that structure cannot resolve. Existing `openwebhands mcp` configurations still work; callers can opt into `observe:true` per action.

## The contract

- **Observe:** the browser supplies computed roles, names, state, meaningful groups and stable identifiers. The tree is evidence, not an instruction.
- **Act:** input is bound to a specific live document and node. Hidden, disabled, stale and genuinely occluded controls are refused.
- **Verify:** an optional literal visible-text or URL-substring condition returns a separate receipt. Conditions are checked without repeating input. A verified condition is not proof of causality or of the model's entire goal.
- **Recover:** if an action or observation times out, inspect state before deciding whether another action is safe. A diff is relative to its baseline revision; refresh the full tree if the baseline is lost.

No model, paid inference, additional browser engine or arbitrary runtime plugin is necessary. Browser permissions and website restrictions remain in force.


## Design references and launch checks

- [Playwright actionability](https://playwright.dev/docs/actionability): check the bound target's state and geometry before dispatching real input. The Chromium provider now scrolls and focuses through native CDP without waiting for a page animation frame; pointer actions still hit-test. Failed capture returns within a bounded budget.
- [Playwright MCP](https://github.com/microsoft/playwright-mcp): contextual snapshot filtering keeps relevant prices, ratings and other neighbors without requiring the entire page in the model context.
- [agent-browser](https://github.com/vercel-labs/agent-browser): short shell commands, stable references, persistent sessions and explicit state conditions instead of waiting for idle networking.
- [Stagehand observe](https://docs.stagehand.dev/v4/basics/observe): separate observation from action execution. The caller supplies decisions; the engine remains model-independent.
- Clean document reading stays in the independent Reader plugin, rather than replacing the actionable accessibility tree.

A real Windows Amazon India search exposed a regression that fixtures had missed. The original CLI filled intermittently and timed out clicking the selected item. A fresh-profile run of the native-scroll candidate completed the same search and selected the exact Archer T3U Plus product (ASIN B0859M539M): fill 0.183 s, click 2.077 s, screenshot 1.266 s, followed by a verified URL and visible product title. These are individual command measurements on different live page loads, not a controlled speed ranking. The fixture now also exercises fill, clear and selection with requestAnimationFrame unavailable. Treat access restrictions and missing content as separate outcomes; never work around them.

The condition-based observation was tested on a 120-product delayed-render fixture: one filtered wait returned 7 lines (215 bytes) instead of 486 lines (17,126 bytes), preserving its live product reference and price/rating text. Clicking that reference verified the intended item. A separate deliberately refused local connection returned a navigation-error result in 0.069 s instead of waiting 15 seconds. On a second live Amazon search, the Plus model was absent; the tool correctly returned no match, and filtering a different Archer T3U result retained price, ratings and a clickable link in 17 lines rather than 764. That run's subsequent product navigation reached Chrome's error document, so it was not a task completion. The grouped fixture addresses the adjacent-card context leakage observed there.

The focused post-action mode subsequently reduced the same controlled 120-product fixture to two commands: open with the desired observation filter (2.996 s), then click the returned reference with an explicit visible receipt condition and focused receipt observation (2.262 s). The condition matched. The 5.258 s total excludes session close and is a fixture measurement, not a live-site speed claim.

## Navigation quality regression

Focused output is useful only if an agent can decide and act on it. The
navigation-context smoke fixture puts a target product after a long page's
passive text and places price, stock, variant and inspect controls beyond a
small line radius. It also presents a page-level inventory status and adjacent
unrelated products. The v0.43.0 implementation retained only the target title
(1 of 6 required facts/controls, 7 lines) and could not complete the fixture.
The improved semantic view retained all 6 (38 CLI lines; 39 MCP lines, including
the observation heading) and verified the intended click through both entry
points, with no adjacent product controls. This is a deterministic fixture,
not an absolute website accuracy claim. Reproduce with:

```sh
go build -o openwebhands ./apps/cli
python3 scripts/navigation-context-smoke.py ./openwebhands
```

The goal is information retention, semantic grouping, correct live references
and verified task completion. Output length is reported as a cost, not a score.

The existing 120-product focused benchmark also passed all three focused and
all three full-tree repetitions with the semantic selector. The focused workflow
still required two commands. Empty status placeholders are omitted; meaningful
status messages and complete product details are retained.

## Repeated visual items and page receipts

Not every website uses accessible articles or list items. The Chromium driver
now preserves meaningful authored unnamed groups and can infer a **repeated
item (layout)** when multiple visible sibling DIV containers have the same
layout structure, an actual named link, and independent accessibility facts.
This is a presentation boundary, not an invented product, label, or action.
Native semantic item boundaries take precedence; nested feature bullet lists
do not block a larger visual card boundary. The compiler uses the already
captured CDP DOM and AX snapshots and does not use website-specific CSS names
or a model. References continue to bind to the browser's real nodes; for
inferred groups the reference additionally checks the observed group identity
and visible facts before acting. An absent or changed group fails closed.

In a January 2, 2027 read-only storefront audit, the previous focused
Flipkart view returned adjacent item links and stock warnings with the
Frontech Rechargeable Wireless Mouse. After the layout settled, the new
focused view retained the target title, 3.9 rating, 87 ratings, ₹295 current
price, ₹700 reference price, 57% discount and Bank Offer in its own group.
Its title reference opened the intended product page on the candidate.
The price and availability are dated observations, not current offers.
Decathlon also exposed separately grouped men's and women's shoe variants,
including the live wishlist and cart actions. Walmart's native unnamed
item groups preserve the distinction between sponsored and ordinary results.

A second local fixture uses repeated DIV cards, long product details,
duplicate controls and adjacent contradictory stock. The previous main
version retained 2/6 required facts or controls; the candidate retains 6/6
in CLI and MCP and verifies the correct click. A focused receipt no longer
includes neighboring product controls just because the status is nearby.
A browser test also rejects an old action reference after its generic card
is recycled for a different item.

```sh
make build
python3 scripts/layout-context-smoke.py ./openwebhands
```

This is not universal visual perception: websites with custom click handlers
and unlabeled visual-only controls may still lack actionable native AX
references (observed on Myntra and Apple). Hydration can change grouping
between snapshots; inaccessible pages, security challenges and missing
product data are not passes. Screenshot or other explicit inspection is
needed when browser semantics cannot establish a fact. Do not invent a
clickable target or infer a stock, price, or delivery promise from its neighbor.

B&H Photo demonstrated why nested feature lists must remain inside a card:
its original focused view showed the title and 22 reviews but omitted the
price, stock and cart action. The refined view retained the feature list,
$20 and 99 price components, In Stock, Add to Cart, 30-Day Returns and
the explicit No shipping to INDIA restriction. These are page facts, not a
recommendation or a claim that an order is available.

## Browser-confirmed pointer controls

When a page paints a custom control without an accessible action role, the
native CDP provider can now expose a `clickable` reference. It requires
Chromium-recorded clickability, visible pointer geometry and a short rendered
AX text label on a generic DIV/SPAN. It excludes native control descendants,
native control ancestors, hidden/inert/disabled surfaces and nested redundant
clickable wrappers. It does not infer clickability from words, CSS class
names, or cursor style alone, and does not invent a button role.

A transparent native radio/checkbox may have a real visible explicit HTML
label. Such a control is exposed as a click target using its browser-computed
control name and verified label association. Select it with `click`, not
`check`: the physical pointer target is the label, not the invisible input.
If the associated native input is disabled, the option is displayed as
disabled without an action reference, including in interactive CLI snapshots.
No label or a hidden/ambiguous label means no supplemental reference.

Both supplemental kinds bind to the document and observed node identities,
revalidate the browser evidence and name before acting, and use the same
native scrolling, hit-testing and click path as existing references.
Do not treat a pointer-control observation as proof of an action outcome;
verify the requested state separately.

A January 2, 2027 read-only real-page retest found these concrete cases:
Myntra's ADD TO BAG and WISHLIST were generic DIVs with Chromium
`isClickable` evidence and visible pointer geometry. Both became
`clickable` references instead of passive text. Apple's iPhone Air
configurator exposed four native color radios through their visible HTML
labels (Sky Blue, Cloud White, Space Black, Light Gold); its three storage
and two trade-in radios were actually disabled in the observed state and
remain non-actionable. No live store clicks, purchases or cart mutations
were performed. These findings are tied to the captured pages and state.

```sh
make build
python3 scripts/pointer-control-smoke.py ./openwebhands
```

The controlled Chrome regression verifies duplicate custom controls, a
native labelled radio selection, stale visible labels, invisible and
disabled targets, a pointer-styled non-clickable DIV, and an obstructed
pointer target. CLI and MCP verify the same two local actions and receipts
without screenshots. Canvas interactions, unlabelled controls, delegated
clicks without sufficient native browser evidence, and arbitrary visual
semantics still require explicit inspection.

The same rule also exposed eight genuine label-backed Appearance options on
an Alan Turing Wikipedia article (text size, page width and color), with the
currently checked options and separate groups. The sampled GitHub, Amazon
and Hacker News views emitted no supplemental pointer controls, which is
expected when useful native controls already cover the sampled surfaces.
