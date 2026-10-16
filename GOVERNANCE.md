# Governance

## The Constitution governs

This project is unusual in one respect: it has a written constitution, and it is
the highest authority — above any individual, including the maintainer.

[`docs/CONSTITUTION.md`](docs/CONSTITUTION.md) records the principles the project
holds (structure over pixels, refs over selectors, cheap by default, evidence over
claims, and so on), the ideas borrowed from other projects and from whom, and the
one rule that defines the project: **it is a browser *for* agents, not an agent**
(Article XIII).

A change that violates the Constitution is out of order, however useful it looks.
A change that *should* alter the Constitution must amend it explicitly, in the
same pull request, with the reasoning written down.

## Roles

- **Maintainer** — [`@AMRITO-KUNDU`](https://github.com/AMRITO-KUNDU). Merges
  changes, cuts releases, holds the constitution.
- **Contributors** — anyone whose pull request is merged. There is no formal
  ladder yet; sustained, good-faith contribution is the path to more trust.

## How decisions are made

1. **Small changes** — open a pull request. Review is against the Constitution and
   the [principles audit](docs/PRINCIPLES-AUDIT.md).
2. **New capabilities** — open an issue first. A capability is admitted only if it
   (a) fits behind a `contracts` interface, (b) respects the Articles, and (c) can
   be measured. See the checklist in [`AGENTS.md`](AGENTS.md).
3. **Changes to the Constitution** — propose the amendment in the pull request,
   with the reasoning. It is merged only with an explicit note in the changelog.
4. **Disagreement** — argue it in the open, on the issue or pull request, against
   the text of the Constitution. "Everyone else does it this way" is not an
   argument the Constitution accepts.

## Releases

Pre-1.0, versions move in minor steps. Every release gets a
[`CHANGELOG.md`](CHANGELOG.md) entry and a git tag (`vX.Y.Z`). The changelog is
written for the reader, not generated from commit subjects.

## What we will not do

- We will not add bot-detection evasion or CAPTCHA defeating (Article VI).
- We will not add a goal loop, planner, or autonomous task runner (Article XIII).
- We will not publish a benchmark number we cannot reproduce (Article XI).

## Bus factor

The project currently has one maintainer, which is its largest structural risk —
the same risk that leaves other projects in this space unmaintained. The
mitigation is deliberate: the Constitution, the design docs and the tests are the
project's memory, so the work is legible to whoever picks it up next.
