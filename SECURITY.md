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
release notes unless they prefer not to.

## Supported versions

| Version | Supported |
|---|---|
| 0.4x (latest) | Yes |
| Older | No — upgrade to the latest release |

The project is pre-1.0: a fix lands on `main` and in the next release, and there
are no long-lived branches to back-port to.

## How it is exposed

There is no listener. The binary speaks MCP over **stdin/stdout only**: no port,
no socket, no HTTP transport, no bearer token. Whoever can run the process can
drive the browser, and nobody else can. That is the whole trust model, and it is
deliberately small.

The browser it drives is a Chrome or Chromium the process launches. A persistent
profile (`user_data_dir:`) keeps your logins in that browser, which is the point —
and means a page driven by a hostile instruction is a page driven inside your
session.

## What is in scope

- **Remote code execution** through a page, a selector or a tool argument.
- **Credential or session leakage** — cookies, storage or saved sessions leaving
  the machine, or being readable by a page that should not see them.
- **Prompt injection that crosses a trust boundary** — a page causing the tool to
  act outside what the caller asked for, or to exfiltrate page content somewhere.
- **Filesystem reach beyond the task** — an upload reads only the path a caller
  names, but a path that escapes what the caller intended is in scope.
- **A crash reachable from a tool call** — the server must not die on a bad
  argument or a hostile page.

## What is out of scope

- **A site blocking automation or presenting an unsupported challenge.** The
  project deliberately does not solve CAPTCHA or bypass bot protections.
- Vulnerabilities in Chrome, rod or third-party dependencies — report those
  upstream, though a heads-up is welcome if it affects us.

## Code mode

`allow_code: true` lets an agent run a script inside the page. That is a real
capability and it deserves a plain sentence: the script runs with the page's own
privileges, in the browser you are signed into, and can read anything that page
can read and send it anywhere that page can reach. It is not sandboxed from the
site and the site is not sandboxed from it.

It is on by default in the shipped config because it is what makes a hard page
solvable. Turn it off with `allow_code: false` or `OPENWEBHANDS_ALLOW_CODE=0` and
the agent keeps the small surface: click, fill, select, press, and the rest by
snapshot id. If you are driving a browser with credentials you care about, turn it
off, or run the whole thing in a profile that holds nothing else.

## What this does not claim

There is no audit log. Earlier versions of this file described an append-only
trail of every tool call; no such thing was ever implemented, and it is not
implemented now. If you need a trail, the MCP client is the place to keep one —
it sees every call and every result.

There is no sandbox around the browser beyond the one Chrome provides. Do not
run this against pages you would not open yourself.
