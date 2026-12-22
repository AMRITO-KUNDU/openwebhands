## What this changes

<!-- One or two sentences. What and why. -->

## Checklist

- [ ] It is a **primitive**, not a decision — the control loop stays with the
      caller (Constitution, Article XIII).
- [ ] It fits behind a `contracts` interface (Article X).
- [ ] It does not evade bot protection, automate CAPTCHA challenges, rotate
      proxies to evade restrictions, or continue after explicit denial (Article VI).
- [ ] Actions still return a **delta**, not the whole page (Article V).
- [ ] It is exposed on the surfaces it should be (MCP tool, CLI verb, SDK).
- [ ] Docs updated: README, `docs/API.md`, and — if it is a command —
      `skills/openwebhands/SKILL.md`.
- [ ] The Constitution capability map is updated if this adds a capability.
- [ ] Tests added, and they run **without** a browser where possible.
- [ ] For showcase UI, docs, or CLI-output changes, check applicable keyboard/focus,
      semantics, reduced motion, and clear-text feedback; otherwise note why not.

## How I verified it

<!--
Be specific and be honest. "go build ./..." is not verification of browser
behaviour. Say what you ran, what you saw, and what you could not check.
-->

## Related issues

<!-- Fixes #... -->
