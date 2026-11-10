# Accessibility

OpenWebHands maintains a browser-control core, CLI and SDKs, documentation, and a
small showcase interface. This note covers only project-owned surfaces; it does
not claim third-party websites, browsers, or assistive technologies are accessible
or compatible.

## Current state

The showcase uses semantic tabs with keyboard navigation, and its example flow
advances only when a person selects a tab. Accessibility work is ongoing. No
independent accessibility audit or blanket WCAG-conformance assessment has been
completed, so this project makes no conformance claim.

## Report a barrier

Use the [Accessibility report issue form](.github/ISSUE_TEMPLATE/accessibility_report.md)
for barriers in project-owned documentation, CLI output, or showcase UI. Include
the affected surface, what you expected, what happened, and concise reproduction
steps. Assistive-technology and environment details are optional.

Do not include passwords, API keys, cookies, session files, private URLs or query
strings, or unredacted page contents or logs. For a security vulnerability, follow
[SECURITY.md](SECURITY.md) and use its private reporting route instead.

## Checks for changes

For showcase changes, check keyboard-only operation, visible focus, semantic names
and states, non-color cues, and reduced-motion behavior. For documentation, use
clear headings, descriptive links, and text alternatives for meaningful images.
For CLI and protocol changes, make status and errors explicit in text and do not
rely on color alone. Record applicable checks in the pull request; note when a
check does not apply.
