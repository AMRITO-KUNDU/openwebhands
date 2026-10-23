# Security policy

## Reporting a vulnerability

**Please do not open a public issue for a security problem.**

Report it privately through GitHub's [private vulnerability
reporting](https://docs.github.com/en/code-security/security-advisories/guidance-on-reporting-and-writing-information-about-vulnerabilities/privately-reporting-a-security-vulnerability)
(the **Security** tab → *Report a vulnerability*). If you cannot use that, email
the maintainer listed in [`GOVERNANCE.md`](GOVERNANCE.md).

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
  (`OPENWEBHANDS_HTTP_TOKEN`), TLS, session isolation between clients, and denial
  of service. An auth bypass, a weak or default token path, a way to reach another
  client's workspace, or a crash reachable from a request are all in scope. The
  `/healthz` and `/readyz` probes are intentionally unauthenticated — that is by
  design, not a finding.
- **Prompt-injection paths that cross a trust boundary** — for example a page
  causing the tool to act outside the workspace it was given.

## What is out of scope

- **Bot-detection evasion and CAPTCHA solving.** These are deliberately not
  features (Constitution, Article VI). A report that we *fail* to evade a
  detector is not a vulnerability.
- Sites behaving badly, or a site blocking automation.
- Vulnerabilities in Chrome, rod or third-party dependencies — report those
  upstream (though a heads-up is welcome if it affects us).

## Audit and attribution

Every tool call is written to an append-only JSON trail (tenant, tool, outcome,
timing). Tool **arguments are deliberately not logged**, because `browser_fill`
carries passwords — if you are reviewing this and expected argument capture,
that omission is intentional. See
[`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md#security--read-this-before-you-expose-it).

## Design notes for reviewers

- The daemon holds one browser and hands each client its own **workspace** (tab +
  mapper + refs). Isolation between clients is a security property; regressions
  there are in scope.
- `browser_block`, `browser_emulate` and the recipe runner take caller-supplied
  input. Treat all tool arguments as untrusted.
- We never store credentials; sessions are files the user chooses to write.
