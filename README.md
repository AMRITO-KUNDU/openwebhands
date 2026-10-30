<div align="center">

<img src="assets/logo.png" alt="OpenWebHands branching mark in a square orange tile" width="76" height="76">

# OpenWebHands

**Real browser access for the agents you already run.**

Connect an external agent harness to Chrome or Chromium on infrastructure you manage. OpenWebHands handles browser I/O; your harness keeps control of the model, policies, and next step.

[Get started](#get-started) · [How it works](#how-it-works) · [Integrations](#integrations) · [Documentation](#documentation) · [Source code](https://github.com/AMRITO-KUNDU/openwebhands)

**Self-hosted · Open source · Apache-2.0**

<img src="assets/demo.gif" alt="OpenWebHands observing a page, acting on a requested control, and returning the page update" width="86%">

</div>

---

## Browser I/O, not another agent

OpenWebHands is a self-hosted browser layer for agent systems. It connects your harness to a real Chrome or Chromium session through MCP, a CLI, a Go SDK, or a lightweight Python client.

The boundary is deliberate: OpenWebHands observes pages and performs the browser actions your harness requests. It does not provide a model, plan a task, or decide what to do next.

## How it works

1. **Observe.** Get a structured description of the page, including accessible names, roles, and states.
2. **Act.** Request browser actions against the controls your harness has chosen. Ambiguous targets are not guessed.
3. **Review.** The first observation describes the page; later observations report page-state changes for your harness to evaluate.

OpenWebHands also supports common browser interactions such as navigation, forms, scrolling, keyboard input, hover, drag, file transfers, and tools a site exposes through WebMCP. Challenge answers can be handed to a person; authenticated HTTP tenants can also pause agent calls and operate accessible controls in the same workspace through `/takeover`. That remote panel is limited to named controls, expires after 15 minutes, and is not available to stdio-only sessions.

## Get started

Install the published Linux binary:

```bash
curl -fsSL https://raw.githubusercontent.com/AMRITO-KUNDU/openwebhands/main/install.sh | sh
```

Initialize a private configuration, then start the MCP server:

```bash
openwebhands init
openwebhands start
```

`init` generates the bearer token used by HTTP MCP. The server binds to loopback by default. Chrome or Chromium must be available on the machine running OpenWebHands. See the [deployment guide](docs/DEPLOYMENT.md) before exposing the server beyond loopback.

## Use the CLI

The CLI sends commands to a local daemon. Start it in one terminal and leave it running:

```bash
openwebhands serve
```

Then, from a second terminal, open a page and issue browser commands:

```bash
openwebhands open https://example.com
openwebhands look
openwebhands click --target "Sign in"
```

## Integrations

Choose the interface that fits your stack; each connects to the same browser layer.

| Interface | Use it to |
|---|---|
| **MCP** | Connect an MCP-capable external harness over stdio or protected HTTP. |
| **CLI** | Drive browser operations from a terminal, script, or agent tool. |
| **Go SDK** | Embed the browser interfaces from the repository's Go workspace. |
| **Python client** | Connect to the OpenWebHands binary from Python. |

See the [quickstart](docs/HARNESS.md), [API reference](docs/API.md), [Go SDK guide](docs/GO_SDK.md), and [Python client guide](sdk/python/README.md) for setup details and examples.

## Run it on your infrastructure

OpenWebHands and Chrome or Chromium run in an environment you choose. No hosted browser account or model-provider API key is required. HTTP MCP requires a bearer token even on loopback; `openwebhands init` creates a private configuration with a token. The browser makes requests to the sites you direct it to, and optional integrations can have their own data flows.

Read the [deployment guide](docs/DEPLOYMENT.md) and [production runbook](docs/RUNBOOK.md) before deploying beyond a local development environment.

## Project status

OpenWebHands is pre-1.0, and interfaces may evolve. Browser behavior depends on the site and the environment; validate your own workflows before relying on them in production.

## Documentation

- [Deployment and configuration](docs/DEPLOYMENT.md)
- [API reference](docs/API.md)
- [Harness integration guide](docs/HARNESS.md)
- [Production runbook](docs/RUNBOOK.md)
- [Plugin architecture](docs/PLUGINS.md)
- [Development and testing](docs/DEVELOPMENT.md)

## Contributing and license

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md), and report security issues using the process in [SECURITY.md](SECURITY.md).

OpenWebHands is licensed under [Apache-2.0](LICENSE).
