# Support

## Using agentbrowser

- **The skill is the manual.** [`skills/agentbrowser/SKILL.md`](skills/agentbrowser/SKILL.md)
  is written for the agent that will use the tool; it is also the best quick
  reference for a person.
- **`agentbrowser help`** lists every command. [`docs/API.md`](docs/API.md) has the
  full MCP and Go contract reference.
- **The design** is in [`docs/DESIGN.md`](docs/DESIGN.md); the reasoning behind the
  rules is in [`docs/CONSTITUTION.md`](docs/CONSTITUTION.md).

## Getting help

- **Questions and ideas** — open a [GitHub
  Discussion](https://github.com/AMRITO-KUNDU/agentbrowser/discussions) or an
  issue using the *Feature request* template.
- **Bugs** — use the *Bug report* template. Please include the output of
  `agentbrowser version`, your OS, and which browser and CDP endpoint you used.
  If it is a browser-behaviour problem, the page URL and the commands you ran are
  the most useful thing you can give us.
- **Security problems** — do **not** open a public issue. See
  [`SECURITY.md`](SECURITY.md).

## What we can and cannot help with

We can help with the framework: the tools, the refs, the waits, the transports,
the SDK. We generally cannot help with a specific website that blocks automation,
or with evading a bot detector — that is deliberately out of scope
(Constitution, Article VI).
