# Focused agent workflow: reproducible comparison

This is a deterministic browser task benchmark, not a model evaluation or a
claim about every site. It checks whether the tool returns the evidence and
reference needed to select one product from a long, delayed-render page, then
verifies that exactly the intended item was clicked.

## Reproduce

Use Python 3, Go 1.25.5, Node/npm and the same installed Chrome or Chromium
executable for every mode. The pinned rivals are Vercel agent-browser 0.45.1 and
Playwright MCP 0.0.88. Install in a temporary folder; no inference or paid API is
needed. From the repo root:

```sh
go build -trimpath -ldflags '-s -w' -o ./openwebhands ./apps/cli
npm install --prefix /tmp/owh-bench --save-exact --no-audit --no-fund agent-browser@0.45.1 @playwright/mcp@0.0.88
python3 benchmarks/ab-runtime/focused.py \
  --owh ./openwebhands \
  --ab /tmp/owh-bench/node_modules/.bin/agent-browser \
  --playwright-mcp /tmp/owh-bench/node_modules/@playwright/mcp/cli.js \
  --chrome /path/to/installed/chrome \
  --repeat 3 --out ./focused-evidence
```

Use a fresh output folder. You can omit either rival to run a subset. The
script uses normal browser sandboxing by default; the explicit
`--no-sandbox` option is for an isolated, trusted local fixture on a restricted
test host only, not for general browsing. Use `--require-pass` if any failed or
blocked run should make the invocation exit nonzero.

[Hosted benchmark workflow](../../.github/workflows/ab-runtime.yml) performs the
same task plus the existing 72-check command suite. The output directory and
workflow artifact contain the fixture, versions and SHA-256 hashes, the exact
CLI argv or MCP request, stdout/stderr and raw replies, distinct setup and
cleanup, task-level metrics, per-attempt results and browser-observed state.
Review failures and raw outputs; summaries give medians across **successful**
runs only. The fixture is served locally, 120 list items appear after 1.4 s,
and a local endpoint records the exact click. The visible receipt is rendered
only after the independent endpoint accepts the click record.

The task knows the product name, not a CSS selector or ordinal. A valid
observation must include the target's rating/price and actionable reference.
The caller extracts the actual reference from each run's output. Success
requires receipt text plus exactly one audited click on the target. The full
CLI routes use open/wait/snapshot/click/wait/snapshot. OpenWebHands focused
combines the first three and the last three operations into two native
invocations. Vercel's own native batch route also allows two invocations; it is
included rather than assuming the rival must perform six separate calls.
Playwright uses its actual stdio MCP tools (navigation, explicit text wait,
snapshot or native `browser_find`, click), counting any necessary fallback.
A fresh temporary home/profile/session is used for each run, and mode order is
rotated. No screenshots, model, DOM evaluation or private web pages are used.

## Release-day hosted confirmation (January 1, 2027)

The original cloud Unix-socket blocker is resolved: both standard Linux GitHub Actions runs used installed Google Chrome 159.0.8154.112 at release commit [`8baa0bf`](https://github.com/AMRITO-KUNDU/openwebhands/commit/8baa0bf5cb99ef9cebb569620f23acc7205a738a). Each workflow ran three fresh sessions per mode: **36/36 successful attempts across two runs**. These are separate run medians, not pooled statistics.

| Workflow | Verified across both runs | Calls | Target lines | Target UTF-8 bytes | Main run median | Tag run median |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| OpenWebHands focused | 6/6 | 2 | 7 | 216 | 3.000 s | 2.756 s |
| OpenWebHands full | 6/6 | 6 | 485 | 17,080 | 2.778 s | 2.521 s |
| Vercel agent-browser native batch | 6/6 | 2 | 729 | 24,808 | 2.193 s | 1.980 s |
| Vercel agent-browser full | 6/6 | 6 | 724 | 24,719 | 2.188 s | 2.026 s |
| Playwright MCP native find | 6/6 | 4 | 16 | 531 | 3.408 s | 3.207 s |
| Playwright MCP full | 6/6 | 4 | 491 | 20,838 | 3.419 s | 3.216 s |

Vercel's native batch matches OpenWebHands focused at two calls and was faster in both hosted runs. OpenWebHands focused returned the smallest target observation: 216 bytes versus 24,808 for Vercel batch and 531 for Playwright find, without losing the independently audited correct click. Playwright MCP setup is excluded from task times and separately recorded. Neither lines nor bytes are model tokens.

The 72-check CLI command fixture passed **72/72 for both** OpenWebHands and Vercel in each run. In the tag run, median cold open was OpenWebHands 376.106 ms vs Vercel 473.584 ms; warm snapshot 18.288 vs 30.763 ms; warm eval 6.565 vs 12.471 ms. These are fixture timings, not universal speeds.

Sources: [Main run and artifacts](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/53135400014), [tag run and artifacts](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/53135566909), [machine-readable logged summaries](focused-hosted-release-measurements.json). Artifacts contain raw calls and outputs, subject to GitHub's retention window.

### Live-site snapshot transport comparison (separate)

A single fresh-session full snapshot capture per tool and site, [run 53135567012](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/53135567012). cl100k_base token counts from the workflow; these are not task success or accuracy scores. The content can differ between live sessions, especially for shopping and social sites.

| Site | OpenWebHands tokens | Vercel tokens | OWH snapshot ms | Vercel snapshot ms |
| --- | ---: | ---: | ---: | ---: |
| github | 9,769 | 13,290 | 168.709 | 148.686 |
| wikipedia | 23,437 | 36,714 | 353.214 | 239.601 |
| hacker-news | 5,976 | 7,694 | 64.955 | 47.519 |
| amazon | 2,852 | 5,395 | 120.861 | 49.496 |
| reddit | 86 | 111 | 17.867 | 8.467 |
| youtube | 222 | 350 | 62.315 | 19.102 |

OpenWebHands emitted fewer full-snapshot tokens on all six captures; Vercel returned the full snapshot faster on all six. Do not infer equivalent page content or superiority from token counts alone.

## Preliminary restricted-host result: January 1, 2027

Tested OpenWebHands **0.43.0**, implementation commit
[`0c91d0b`](https://github.com/AMRITO-KUNDU/openwebhands/commit/0c91d0be63f87e9654e9c66a4748e2eaea40245a).
Linux x86-64, Google Chrome for Testing Headless Shell 159.0.8154.112, fresh
profiles, 1280×800, DPR 1 and actual identical HeadlessChrome/159 user agent for
all successful runs. Three repeats for each workflow (12 successes in 12
runnable attempts, 6 additional blocked attempts). Restricted test host used
the explicitly recorded flags `--disable-dev-shm-usage`,
`--window-size=1280,800`, `--no-sandbox`.

| Workflow | Pass / attempts | CLI commands / MCP calls | Target response lines | Target response UTF-8 bytes | Median task tool time |
| --- | ---: | ---: | ---: | ---: | ---: |
| OpenWebHands focused | 3/3 | 2 | 7 | 216 | 3.735 s |
| OpenWebHands full | 3/3 | 6 | 485 | 17,080 | 4.387 s |
| Playwright MCP native find | 3/3 | 4 | 16 | 531 | 3.451 s |
| Playwright MCP full | 3/3 | 4 | 490 | 20,806 | 3.957 s |
| agent-browser 0.45.1 full | 0/3 blocked | — | — | — | — |
| agent-browser 0.45.1 native batch | 0/3 blocked | — | — | — | — |

Vercel could not bind its daemon's private Unix socket on this particular host
(`Operation not permitted`); it never reached the page. That is a test
environment blocker, **not** evidence of a product failure. Re-run on a standard
host or the public benchmark runner before claiming its focused task timings.

Playwright's native find was slightly quicker than OpenWebHands focused on this
fixture. These times sum actual task command/tool-call wall times from navigation
through receipt. OpenWebHands starts the browser inside its first command;
Playwright MCP uses a persistent tool server and starts Chromium during the
navigation. MCP initialize and tool enumeration are excluded from task time,
recorded separately (median 1.074 s full / 0.943 s find in these samples).
Session close is excluded for all. Target response bytes/lines measure the
observed textual representation (Playwright includes its response headings),
not model tokens; total stdout bytes, including protocol envelopes, are also
recorded. Host load, small sample size, strategy and transport differences
matter. There is no universal speed or token claim.

**[Machine-readable recorded measurements](focused-launch-measurements.json)**,
including all observations' per-run metrics, exact binary and fixture hashes,
browser state and blocked outcomes. The benchmark script generates full raw
outputs and records every command. The included measurements omit local
absolute paths and private host details; the source fixtures contain no
external page data.

### Side-by-side target observations (actual unmodified text)

OpenWebHands focused, run 1:

```text
- page "Delayed shopping results" [focused]
  - main
    - list
      - listitem
        - heading "Target dongle" [level=2]
        - text "4.3 stars | 1799 rupees"
        - button "Inspect Target dongle" [ref=e68]
```

Playwright MCP `browser_find`, run 1 (same task and fixture):

```text
### Result
Found 2 matches for "Target dongle":

- main [ref=e2]:
  - list [ref=e4]:
    - listitem [ref=e269]:
      ...
      - paragraph [ref=e271]: 3.9 stars | 1065 rupees
      - button "Inspect Item 66" [ref=e272]
    - listitem [ref=e273]:
      - heading "Target dongle" [level=2] [ref=e274]
      - paragraph [ref=e275]: 4.3 stars | 1799 rupees
      - button "Inspect Target dongle" [ref=e276]
    - listitem [ref=e277]:
      - heading "Item 68" [level=2] [ref=e278]
      - paragraph [ref=e279]: 3.9 stars | 1067 rupees
```

Both returned the safe target's price/rating and clickable reference,
and both verified the same correct click. OpenWebHands focuses within the
matching list-item boundary; Playwright find also returned adjacent-item
context. In other tasks, adjacent context may be useful, so smaller output is
not intrinsically better.

## Historical Vercel and website checks

The earlier [December 30 hosted benchmark](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/52680434090)
at OpenWebHands commit `865dcfec` used agent-browser 0.45.1 and the same
normalized Chrome 159.0.8154.58. Both CLIs passed 72/72 command checks.
Median of five local fixture repeats: OWH cold open 504.737 ms vs Vercel
554.038 ms, warm snapshot 24.478 vs 25.747 ms, warm eval 7.375 vs 12.043 ms.
Those builds predate the focused feature measured above. [Reproduce the
pinned command benchmark](README.md) or view the [earlier live snapshot run](https://github.com/AMRITO-KUNDU/openwebhands/actions/runs/52680434037).
The live snapshots included unequal content, blocked Reddit and logged-out
pages; they are descriptive, not an absolute accuracy score.

Three additional real Windows tasks on implementation commit `0c91d0b`,
using native browser controls and no screenshots, completed in the following
measured successful runs:

| Task | CLI commands | Tool time |
| --- | ---: | ---: |
| Amazon India: search best wifi dongle, open a non-sponsored Archer T3U product | 4 | 14.327 s |
| GitHub: open repository Issues | 2 | 6.991 s |
| Wikipedia: find Alan Turing and open article | 5 | 7.033 s |

Each had a visible/page-state receipt. Amazon's 11-line focused product
search observation included a price, rating and reference. Actual website
content and network conditions change. Failed attempts included an Amazon
network error and stale Wikipedia header reference; the successful-run
measurements exclude those earlier attempts. The earlier separate in-app
browser run of the Amazon task took about 152 seconds over seven main-flow
calls, but used a different Chromium session and product listing (Archer T3U
Plus). That is **not a paired speed comparison**. Do not combine these live
successful-run timings into the controlled fixture score.

The selected approach combines native action checks, a simple CLI and grouped
observations and receipts. The calling model remains external. Use the
fixture and replayable raw evidence to test the claim, not an absolute
"fastest browser" headline.
