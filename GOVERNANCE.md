# Governance

OpenWebHands is a local-first browser I/O and control layer for external harnesses.
The harness owns goals, policies, and decisions; this repository does not include
an autonomous planner or hosted browser service. Enterprise API-key management
and proprietary commercial services are maintained separately in a private
repository and are outside this project.

## Roles and decisions

GitHub's current repository permissions are authoritative. The checked-in
`CODEOWNERS` file names `@AMRITO-KUNDU` as the default code owner; it does not
establish the full set of people with administrative or merge rights. Maintainers
with repository write or administrative access make merge and release decisions.

For routine changes, propose a pull request with the project's checklist and
evidence. For changes to the project boundary, public APIs, or Constitution, open
an issue first when practical so the trade-offs can be discussed. Maintainers
should explain material decisions in the related issue or pull request. This is a
maintainer-led project; there is no formal voting process or guaranteed response
time documented here.

## Access, review, and continuity

Grant repository and workflow permissions only as needed. Contribution does not
itself grant write access. Branch-protection, required-review, signed-commit,
secret-scanning, and vulnerability-alert settings are controlled in GitHub and
are not asserted by this document; maintainers should inspect those settings
directly and keep them aligned with project needs. Do not force-push or change
repository visibility as part of routine development.

This checkout does not identify a backup maintainer or promise response coverage.
Maintainers should periodically review access and document a continuity contact
if one is established. Security reports must use the private process in
[SECURITY.md](SECURITY.md).
