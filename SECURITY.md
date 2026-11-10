# Security policy

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Report it privately through GitHub's [private vulnerability
reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability)
(the **Security** tab → *Report a vulnerability*).

Please include: what you found, how to reproduce it, the version
(`openwebhands version`), and the impact you believe it has.

Acknowledgement and update timing depend on maintainer availability; no response
time is guaranteed. If a report results in a fix, reporters may be credited in
release notes unless they prefer not to be.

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
- **Access-control policy regressions** — reintroduced browser-fingerprint masking,
  automated challenge solving, or retries after an explicit denial.

## What is out of scope

- **A site blocking automation or presenting an unsupported challenge.** This is
  not itself a vulnerability. The project deliberately does not solve CAPTCHA or
  bypass bot protections and access controls.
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
