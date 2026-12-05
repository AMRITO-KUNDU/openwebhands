# Accessibility

OpenWebHands is a browser-control library, an MCP server and a CLI. It has no
graphical interface of its own. This note covers only project-owned surfaces; it
does not claim third-party websites, browsers, or assistive technologies are
accessible or compatible.

## Current state

The surfaces a person reads are the CLI output and the documentation. The
browser's own accessibility tree is what the product drives, which is why the
snapshot is built from roles and accessible names rather than from CSS classes:
an element a screen reader cannot name is an element an agent cannot name either.
No independent accessibility audit or blanket WCAG-conformance assessment has
been completed, so this project makes no conformance claim.

## Report a barrier

Use the [Accessibility report issue form](.github/ISSUE_TEMPLATE/accessibility_report.md)
for barriers in project-owned documentation, CLI output, or showcase UI. Include
the affected surface, what you expected, what happened, and concise reproduction
steps. Assistive-technology and environment details are optional.

Do not include passwords, API keys, cookies, session files, private URLs or query
strings, or unredacted page contents or logs. For a security vulnerability, follow
[SECURITY.md](SECURITY.md) and use its private reporting route instead.

## Checks for changes

For CLI changes, check that status and errors are explicit in text, that nothing
relies on colour alone, and that a failure says what to do next. For documentation,
use clear headings, descriptive links, and text alternatives for meaningful
images. Record applicable checks in the pull request; note when a check does not
apply.
