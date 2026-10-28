# Partial real-world browser-interface benchmark snapshot — 28 October 2026

> **PARTIAL — NOT A COMPLETE MULTI-SYSTEM BENCHMARK.** This note summarizes saved results from six selected browser interfaces and six public workflows. It does not claim that the broader multi-system benchmark or the full competitor landscape is complete. The saved evidence contains 72 scheduled trial rows across two bounded workflow slices, plus one separately recorded retry. No further trials are included.

## Quick read

The raw scheduled results contain **55 task passes out of 72**, **16 interface/controller failures**, and **one infrastructure failure**. A same-configuration retry of that infrastructure-failed slot passed all **5/5** of its checkpoints. If that passing retry is used to adjudicate the slot, the saved slice becomes **56/72** successful task slots; the original raw failure remains visible in the data.

Within this limited task set, OpenWebHands passed 12/12 runs; Stagehand 10/12; Chrome DevTools MCP 9/12 raw (10/12 with the separate retry); Browser Use 8/12; Playwright MCP 8/12; and BrowserMCP 8/12. These are results for one fixed external controller and these particular workflows—not a ranking of autonomous agents, planning quality, market share, or general product quality.

## Task outcomes

Each cell is **passes / two scheduled runs**. `*` marks the Chrome DevTools MCP Gutenberg infrastructure event; its separate same-config retry passed.

| Public workflow | OpenWebHands | Browser Use | Playwright MCP | Chrome DevTools MCP | BrowserMCP | Stagehand |
|---|---:|---:|---:|---:|---:|---:|
| [arXiv advanced search](https://arxiv.org/search/advanced) — constrain a two-term paper query and inspect its abstract | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 |
| [Project Gutenberg](https://www.gutenberg.org/ebooks/) — find an English Austen edition and read its online text | 2/2 | 2/2 | 2/2 | 1/2* | 2/2 | 2/2 |
| [PyPI httpx](https://pypi.org/project/httpx/) — inspect release-integrity details | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 | 2/2 |
| [Wikipedia: Chandrayaan-3](https://en.wikipedia.org/wiki/Chandrayaan-3) — inspect the article and its history link | 2/2 | 0/2 | 0/2 | 2/2 | 0/2 | 2/2 |
| [MDN: AbortController](https://developer.mozilla.org/en-US/docs/Web/API/AbortController) — find `abort()` and inspect browser compatibility | 2/2 | 2/2 | 0/2 | 0/2 | 0/2 | 0/2 |
| [GOV.UK search](https://www.gov.uk/search/all) — find adult passport-renewal guidance and fees | 2/2 | 0/2 | 2/2 | 2/2 | 2/2 | 2/2 |

The tested paths were [OpenWebHands](https://github.com/AMRITO-KUNDU/openwebhands), [Browser Use’s direct browser harness](https://github.com/browser-use/browser-harness/blob/main/docs/MCP.md), [Playwright MCP](https://playwright.dev/mcp/introduction), [Chrome DevTools MCP](https://github.com/ChromeDevTools/chrome-devtools-mcp), [BrowserMCP](https://browsermcp.io/docs), and [Stagehand’s deterministic Page API](https://docs.stagehand.dev/v4/reference/page). Browser Use’s Agent/planner and Stagehand’s AI `act`/`observe` methods were not used.

## Checkpoints

Across the 72 raw rows, **283/284 evaluated checkpoint assertions passed**. Early interface/controller errors often stopped a run before a checkpoint was evaluated, so checkpoint counts alone are not a task-success rate. The only evaluated checkpoint miss was BrowserMCP’s second MDN run, which did not reach the search result/autocomplete destination.

| Interface | Raw checkpoint passes / evaluated | Separate retry |
|---|---:|---:|
| OpenWebHands | 56/56 | — |
| Browser Use | 46/46 | — |
| Playwright MCP | 48/48 | — |
| Chrome DevTools MCP | 41/41 | 5/5 on Gutenberg retry |
| BrowserMCP | 46/47 | — |
| Stagehand | 46/46 | — |

By workflow, raw checkpoint counts were: arXiv 48/48; Gutenberg 55/55 (plus the retry’s 5/5); PyPI 60/60; Wikipedia 54/54; MDN 26/27; and GOV.UK 40/40. Including the retry as an additional attempt gives 288/289 checkpoint assertions passed.

## Failures and their causes

- **Wikipedia (six failures):** Browser Use could not resolve the “View history” link on both runs. Playwright MCP and BrowserMCP both tried stale snapshot references for that link on both runs.
- **MDN (eight failures):** Playwright MCP could not resolve the `AbortController.abort()` link on both runs. Chrome DevTools MCP could not find the Search field on both runs. BrowserMCP could not resolve the `AbortController` result/link on both runs; its second run also missed the search-result checkpoint. Stagehand encountered two identically named “Search the site” buttons on one run and could not find the Search field on the other.
- **GOV.UK (two failures):** Browser Use could not find the “Reject additional cookies” button on either run.
- **Gutenberg (one raw infrastructure event):** Chrome DevTools MCP’s second run returned a 10-second navigation timeout and then measured a 1280×899 viewport rather than the frozen 1280×900. The original row is kept as infrastructure failure, not silently rewritten. The same task/arm/repeat/order retry, with no code or benchmark changes, reached the online edition and passed all five checkpoints.

There were no raw task failures on the arXiv or PyPI workflows. The retry is an adjudication record, not a new scheduled workflow or evidence that the broader benchmark is complete.

## Conditions and limits

The two saved slices used the same fixed external controller (SHA-256 `971df9679fcbdc78773573b9b55833973f72feaa58582c81a37aae383af8e157`) and frozen task suite (SHA-256 `398c5dc188b2c9206db735aa0ed86ff9f3c1c9d0e7e81677a4e09fb1226c29f4`). Runs used fresh anonymous browser profiles, 1280×900, `en-US`, UTC, public read-only workflows, no CAPTCHA solver or stealth mode, and one scored run at a time. The scoring required all current-native-target checkpoints and the latest current-page native-read checks; early errors failed the task.

The scored competitor versions were Browser Use 0.13.14, Playwright MCP 0.0.83, Chrome DevTools MCP 1.12.0, BrowserMCP 2.1.0 (source commit `5f50da7c9fde7bd4a6cbc6f34696e7840037e824`), and Stagehand 4.3.0. The tested OpenWebHands release archive SHA-256 was `fc13ace586380e909d771b7e070817307d02251f048530aec030a2538ab82af2`.

Skyvern was identified but **not scored**: the isolated SDK check stopped before browser attachment because its local extra was absent; scoring would have required adding that runtime or switching to a planner/API-backed path. This is not a failed trial. The older payload-per-look figures elsewhere in the README are a separate experiment and should not be combined with these workflow outcomes.

## Saved evidence

- [Frozen task definitions](data/2026-10-28/frozen-tasks.json)
- [First three-workflow slice: raw results](data/2026-10-28/three-workflow-slice-results.json) · [run manifest](data/2026-10-28/three-workflow-slice-run-manifest.json)
- [Second three-workflow slice: raw results](data/2026-10-28/three-challenge-workflow-slice-results.json) · [run manifest](data/2026-10-28/three-challenge-workflow-slice-run-manifest.json)
- [Environment fingerprint](data/2026-10-28/environment-fingerprint.json)
- [Gutenberg retry adjudication](data/2026-10-28/gutenberg-infrastructure-retry-adjudication.json)
