# Security policy

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Report it privately through GitHub's [private vulnerability
reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability)
(the **Security** tab → *Report a vulnerability*).

Please include: what you found, how to reproduce it, the version
(`openwebhands version`), and the impact you believe it has.

You can expect an acknowledgement within a few days. We will keep you informed as
we work on a fix and will credit you in the release notes unless you ask us not to.

## What is in scope

`openwebhands` drives a real browser and can hold credentials, so these matter:

- **Remote code execution or sandbox escape** through a page, a recipe, or a tool
  argument.
- **Credential or session leakage** — cookies, storage or saved sessions leaving
  the machine, or being readable by a page that should not see them.
- **The HTTP transport** (`mcp-http`): bearer-token authentication
  (`OPENWEBHANDS_HTTP_TOKEN`), TLS, tenant isolation, legacy session handling,
  stateless MCP requests, host protection, and denial of service. An auth bypass,
  a way to reach another tenant's workspace, or a crash reachable from a request
  is in scope. The `/healthz` and `/readyz` probes are intentionally unauthenticated.
- **Prompt-injection paths that cross a trust boundary** — for example a page
  causing the tool to act outside the workspace it was given.

## What is out of scope

- **A site blocking automation or an unsupported challenge.** This is not a
  vulnerability, and challenge handling is not guaranteed. The product includes
  bounded waiting and checkbox attempts, human handoff, and an optional configured
  2Captcha-compatible solver; these do not grant authorization to access a site.
  Reports that this path leaks a configured solver key, exposes challenge data to
  the wrong tenant, or injects a token into the wrong page are in scope.
- **Site-specific bypasses.** The project does not promise to defeat access controls
  or add site-specific workarounds. Reports about a failure to bypass a block are
  not security vulnerabilities.
- Vulnerabilities in Chrome, rod or third-party dependencies — report those
  upstream (though a heads-up is welcome if it affects us).

## Audit and attribution

Every tool call is written to an append-only JSON trail (tenant, tool, outcome,
timing). Tool **arguments are deliberately not logged**, because `browser_fill`
carries passwords — if you are reviewing this and expected argument capture,
that omission is intentional. See
`docs/RUNBOOK.md`.

## Design notes for reviewers

- The daemon holds one browser and hands each client its own **workspace** (tab +
  mapper + refs). Isolation between clients is a security property; regressions
  there are in scope.
- `browser_block`, `browser_emulate` and the recipe runner take caller-supplied
  input. Treat all tool arguments as untrusted.
- We never store credentials; sessions are files the user chooses to write.
