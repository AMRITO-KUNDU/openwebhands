# Measuring agentbrowser

A browser framework is only as good as its measured success on real pages
(Constitution, Article XI). This is how you produce a number.

## Recipes

A **recipe** is a named, replayable sequence of commands — a workflow you can run
again and again, and score. `assert` steps are pass/fail gates.

```json
{
  "name": "login flow",
  "steps": [
    {"op": "open", "args": {"url": "https://example.com/login"}},
    {"op": "map"},
    {"op": "fill", "args": {"ref": "1", "value": "alice@example.com"}},
    {"op": "fill", "args": {"ref": "2", "value": "hunter2"}},
    {"op": "click", "args": {"ref": "3"}},
    {"op": "assert", "args": {"condition": "location.pathname !== '/login'"}}
  ]
}
```

Each step is exactly a CLI command, so a recipe is just a recorded session.

## Run one recipe

```bash
agentbrowser serve &              # start the daemon once
agentbrowser run recipes/login.json
```

Output:

```
recipe: login flow
  [1/6] open      ok
  [2/6] map       ok
  [3/6] fill      ok
  [4/6] fill      ok
  [5/6] click     ok
  [6/6] assert    ok
  => PASS  6/6 steps
```

Exit code is 0 on PASS, 1 on FAIL — so it drops straight into CI.

## Run a whole benchmark

```bash
agentbrowser bench recipes/
```

It runs every `*.json` recipe in the directory and prints a score:

```
score: 3/3 recipes passed
```

That line is your benchmark number. Point `bench` at a directory of tasks and you
have a scoreboard.

## Recipes included

| Recipe | Needs a browser? | Shows |
|---|---|---|
| `recipes/smoke.json` | no | daemon health + TOTP |
| `recipes/login.json` | yes | open → map → fill → click → assert |
| `recipes/login-2fa.json` | yes | submit → wait → TOTP → assert |

## Toward a public benchmark

The recipes here are hand-written. To reproduce a published benchmark:

1. **WebVoyager / Online-Mind2Web** publish tasks as natural-language goals, not
   step lists, so they need an *agent* to turn a goal into steps. The path is:
   run the goal through a coding agent (Claude Code / Codex) that drives the CLI,
   and score the final state with a judge. That is the honest way to get a
   comparable number, and it is the next piece to build.
2. **Your own tasks** are the fastest signal: write a recipe per workflow you
   care about, put them in a directory, and watch `bench` score change as the
   framework improves.

## What is measured today

- **Recipe pass rate** — recipes passed / recipes run (`agentbrowser bench`).
- **Per-tool metrics** — calls, latency and token totals per tool, exposed at
  `/metrics` by the `observer-metrics` plugin.

Missing (Article XI, planned): a public-benchmark score. That requires the
goal-to-steps agent loop above, not more framework code.
