# Reuse mature projects behind native plugin contracts

A lightweight single binary is a delivery constraint, not a reason to implement
standard algorithms ourselves. The source of truth is the dependency lockfiles,
the actual linked module graph, the licenses in NOTICE, and live regression
tests. Avoid a Node/Python worker or a second browser solely to reuse a library.

| Layer | Reused implementation | Decision |
|---|---|---|
| Chromium, CDP, input and capture primitives | [Rod](https://github.com/go-rod/rod) v0.116.2 (MIT) | Already integrated into browser-cdp; retain. |
| MCP protocol and transport | [Official Go MCP SDK](https://github.com/modelcontextprotocol/go-sdk) v1.8.0 (MIT/Apache transition) | Already used; keep three tools rather than duplicate protocol stack. |
| YAML | [go-yaml](https://github.com/goccy/go-yaml) v1.19.2 (MIT) | Already used. |
| Retry/backoff | [backoff](https://github.com/cenkalti/backoff) v7.0.1 (MIT) | Already used. |
| Readable Markdown | [html-to-markdown](https://github.com/JohannesKaufmann/html-to-markdown/tree/v2.5.2) v2.5.2, [dom](https://github.com/JohannesKaufmann/dom) v0.3.1 (MIT) | Integrated as reader-markdown. v2.5.3 needs Go 1.26; retain Go 1.25.5 and pin compatible v2.5.2. |
| HTTP, JSON, crypto, PNG, filesystem | Go standard library | Keep, no additional runtime. |

## Candidates, not yet imported

- [go-trafilatura](https://github.com/markusmobius/go-trafilatura) extracts
  article/main text from HTML; evaluate a separate optional article reader on
  long articles, ecommerce and app pages before adopting. Do not apply it to
  interactive snapshots: aggressive pruning can remove controls and context.
  The old go-shiori/go-readability repository is archived.
- [Chromedp](https://github.com/chromedp/chromedp) is an alternative native
  Chromium driver. Consider as a replacement driver only when a real capability
  or measured reliability gap justifies that effort; do not run two CDP drivers
  concurrently for the same command.
- Browser-native CDP already supplies PDF, screenshot, trace, profiler, network
  and emulation. Wrapping mature browser primitives is preferable to duplicating
  those features with other processes.

The main differentiator remains actionable perception: the browser's computed
AX names, safe live identities, grouping, precise status, bounded hints for
ambiguous controls, and selected scope. A generic document-to-Markdown converter
cannot act on a DOM node and must not be used as the action renderer. The
reader plugin uses the same live session and can be replaced with
`EnginePlugins.Reader` without changing transport logic.
