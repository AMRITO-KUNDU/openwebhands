# CLAUDE.md

Claude Code reads this file. Everything you need is in
[`AGENTS.md`](AGENTS.md) — read it first; it is the single source of truth for
working in this repository.

A few Claude-specific notes on top of it:

- **The rule that matters most**: this is a browser *for* agents, not an agent
  (Article XIII). Do not add a planner, a goal loop, or an `Agent` type — a test
  fails the build if you do. If you are unsure whether something is a *primitive*
  or a *decision*, it is a decision if it picks the next action; leave it out.
- **Vet and test per module.** `go vet all` and `go test ./...` fail at the
  workspace root. Use the loops in `AGENTS.md` § "Build, test, vet", or `make check`.
- **Update the skill.** `skills/openwebhands/SKILL.md` is the agent-facing surface.
  A test (`apps/cli/skill_test.go`) fails if a command is missing from it. When you
  add a verb, add it there too.
- **Keep the docs honest.** The "Project status" section of `README.md` records what
  is verified and what is not. If you verify something new, update it; if you cannot
  verify something, say so there rather than implying it works.
- **Do not run a browser in CI.** Live browser work needs a real Chrome and is run
  manually — see [`docs/RUNBOOK.md`](docs/RUNBOOK.md).
- Prefer a test that runs without a browser. Most of the important logic (refs,
  deltas, retries, the plugin registry, the HTTP transport) is testable offline.
