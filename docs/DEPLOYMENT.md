# Deployment guide

For operators. If you are an agent *using* the tool, read
[`../skills/openwebhands/SKILL.md`](../skills/openwebhands/SKILL.md). If you are
working on the code, read [`../AGENTS.md`](../AGENTS.md).

## The shapes you can deploy

| Shape | Command | Use it for |
|---|---|---|
| **stdio MCP** | `openwebhands` | One agent, one process, the agent spawns it. The default. |
| **CLI + daemon** | `openwebhands serve` | One machine, many shells sharing a browser over a Unix socket. |
| **HTTP MCP** | `openwebhands mcp-http --addr :8080` | Many agents, one daemon, over the network. **This is the deployment shape.** |
| **Embedded** | `openwebhands/sdk` | A Go service driving a browser in-process, no daemon at all. |

Everything below is about the HTTP shape.

## Architecture

```
 agents ──HTTPS──▶  ingress / LB  ──▶  openwebhands pod
                                        ├── openwebhands  (distroless, :8080, :9090)
                                        └── chrome        (sidecar, CDP on loopback)
```

The daemon is stateless between requests **except** for the browser: it holds one
Chrome and gives each client its own **workspace** (tab + refs). Two replicas do
not share sessions — if an agent logs in, it must stay pinned to one replica
(see *Scaling*).

## Security — read this before you expose it

**`/mcp` drives a real browser with real credentials. Treat it like SSH, not like
a metrics endpoint.**

- **Authentication.** Send `Authorization: Bearer <token>` on every request. Set
  `OPENWEBHANDS_HTTP_TOKEN` for one tenant, or `OPENWEBHANDS_TOKENS` (e.g.
  `tok1:team-a,tok2:team-b`) so each tenant has its own token — revoke one without
  touching the others. Every token is compared in **constant time with no early
  exit**, so a token cannot be probed by timing. Without either variable the server
  logs a warning and serves **unauthenticated**: a development default, not a
  deployment posture. `/healthz` and `/readyz` are intentionally open.
- **Audit trail.** Every tool call is written as one JSON line — timestamp,
  tenant, tool, status, duration, token count. Tool **arguments are deliberately
  excluded**: `browser_fill` carries passwords, and an audit log that records
  credentials is a liability rather than a control. Set
  `OPENWEBHANDS_AUDIT_FILE` for a file, or leave it unset and the trail goes to
  stderr, where a container runtime or log shipper already collects it. This is
  what makes a call attributable to a tenant.
- **TLS.** Terminate at the ingress (recommended), or set
  `OPENWEBHANDS_TLS_CERT` and `OPENWEBHANDS_TLS_KEY` to serve HTTPS directly.
- **Secrets.** The token and keys are read from the **environment**, never from a
  flag — flags leak through `ps`. Use a Kubernetes Secret or your platform's
  secret store. Nothing sensitive is baked into the image.
- **Host header.** The official MCP SDK adds no `Host`-header guard of its own, so
  behind an ingress that rewrites `Host` nothing is rejected — the previous
  library's localhost guard is gone and `OPENWEBHANDS_ALLOW_LOCALHOST` now has no
  effect on the MCP transport. The transport still requires a bearer token, so an
  unauthenticated request never reaches the tool surface. If you want
  DNS-rebinding protection, terminate at an ingress that sets `Host`.
- **Prompt injection is the real risk.** The browser returns untrusted content —
  page text, console output, network bodies — into a model that can act. Anything
  the browser reads is untrusted input. Run untrusted browsing in a throwaway
  workspace, keep credentials out of reach, and do not point an authenticated
  agent at pages you do not trust.
- **Blast radius.** A workspace holds cookies and storage. `OPENWEBHANDS_MAX_WORKSPACES`
  bounds concurrency, and idle workspaces are reaped
  (`OPENWEBHANDS_WORKSPACE_IDLE_MINUTES`), so a client that disappears cannot
  hold a tab forever.

### Hardening checklist

- [ ] `OPENWEBHANDS_HTTP_TOKEN` set to 32+ random bytes, from a secret store.
- [ ] TLS terminated, or cert/key configured.
- [ ] `OPENWEBHANDS_ALLOW_LOCALHOST=true` **only if** you are behind a proxy.
- [ ] Container runs non-root, read-only root filesystem, all capabilities dropped
      (the provided manifests do this).
- [ ] Chrome runs as a sidecar with its own limits and a ≥1Gi `/dev/shm`.
- [ ] Egress is understood — the browser must reach the internet. In a locked-down
      environment, route it through an egress gateway or proxy.
- [ ] NetworkPolicy restricts ingress to your ingress controller.
- [ ] Metrics scraping is authenticated or on a private network.

## Configuration

Every setting is environment-first. Precedence: defaults < `config.yaml` <
environment.

| Variable | Default | Meaning |
|---|---|---|
| `CDP_URL` | `ws://127.0.0.1:9222` | Where Chrome listens. |
| `OPENWEBHANDS_HTTP_TOKEN` | *(empty)* | Single-tenant bearer token for `/mcp`. **Set this**, or use the next row. |
| `OPENWEBHANDS_TOKENS` | *(empty)* | `tok1:team-a,tok2:team-b` — many tenants on one daemon. Takes precedence over `OPENWEBHANDS_HTTP_TOKEN`. |
| `OPENWEBHANDS_AUDIT_FILE` | *(empty → stderr)* | Append-only JSON audit trail of tool calls. |
| `OPENWEBHANDS_TLS_CERT` / `_KEY` | *(empty)* | Serve HTTPS directly. |
| `OPENWEBHANDS_ALLOW_LOCALHOST` | `false` | Disable the localhost/Host guard (set `true` behind a proxy). |
| `OPENWEBHANDS_MAX_WORKSPACES` | `0` (unlimited) | Concurrent clients per replica. |
| `OPENWEBHANDS_WORKSPACE_IDLE_MINUTES` | `30` | Idle workspaces are freed and their tabs closed. |
| `BROWSER_LAUNCH_MODE` | `attach` | `attach` to `CDP_URL`, or `launch` our own browser. |
| `PROXY_URL` | *(empty)* | Egress proxy (launch mode only). |
| `USER_AGENT` | *(empty)* | Override the user agent. |
| `HEADLESS` | `true` | Launch mode only. |
| `METRICS_PORT` | `9090` | Prometheus `/metrics` and `/healthz`. |

## Health, readiness and metrics

- **`GET /healthz`** — liveness. Always open. Returns `{"status":"ok","uptime":...}`.
- **`GET /readyz`** — readiness. Open. The browser connects lazily, so readiness
  means "able to accept work", not "a browser is attached".
- **`GET :9090/metrics`** — Prometheus: per-tool call counts, latency, token
  totals, and process uptime. Also `:9090/healthz`.
- **`openwebhands healthcheck`** — the probe the container uses. It needs no shell
  and no `curl`, which is what makes a distroless image workable.
- Every response carries `X-Request-Id`; a caller-supplied one is echoed.

## Capacity and sizing

Chrome is the cost, not the daemon. Rules of thumb:

- **Per workspace:** one tab in the shared Chrome — roughly 30–80 MB of page
  memory. Set `OPENWEBHANDS_MAX_WORKSPACES` to what your memory limit supports.
- **Per replica:** the sidecar wants `512Mi` to start and up to `2Gi` under load;
  give it a **1Gi `/dev/shm`** or Chrome will crash unpredictably.
- **CPU:** browsing is bursty. `100m` request / `1` limit for the daemon, `250m` /
  `2` for Chrome is a sane start.

## Scaling

- **Horizontal.** Add replicas behind the Service. The daemon holds no shared
  state, so this is safe **as long as a client stays on one replica**.
- **Sticky sessions matter.** A workspace lives in one process. If your ingress
  spreads a session's requests across replicas, refs resolve against the wrong
  tab. Pin by `Mcp-Session-Id` (or by client IP) with session affinity.
- **Don't autoscale aggressively.** Starting Chrome is expensive; the HPA in
  `deploy/k8s` scales down slowly on purpose.
- **Vertical.** Raising `OPENWEBHANDS_MAX_WORKSPACES` and the Chrome memory limit
  serves more clients on one replica and avoids the stickiness problem entirely.

## Upgrading

1. Roll the Deployment. `terminationGracePeriodSeconds: 30` lets in-flight tool
   calls drain — the HTTP server shuts down gracefully.
2. A rolling update **does** drop browser state: open tabs, refs and in-page
   sessions go away. Sessions saved with `browser_storage_save` survive; unsaved
   ones do not. Drain or accept that.
3. Refs are per page and per workspace, so a client that reconnects to a new
   replica must `map` again. Agents should treat refs as short-lived after a
   reconnect.

## Data handling and compliance

- **Nothing leaves your infrastructure.** There is no telemetry, no phone-home,
  and no cloud dependency. The daemon talks to Chrome and to the pages you visit,
  and nothing else.
- **Credentials stay put.** Sessions are files you choose to write. Credentials
  for 2FA are secrets you pass in; the framework does not store them.
- **No evasion.** The project does not defeat bot detection or solve CAPTCHAs
  (Constitution, Article VI). A site that blocks automation is a support problem
  we will not solve by evasion.
- **Licence:** Apache-2.0. Audit it, fork it, vendor it.

## Known limits — stated plainly

- **No per-tenant quotas.** `OPENWEBHANDS_MAX_WORKSPACES` is per replica, not per
  tenant — one busy tenant can consume the whole cap.
- **The audit trail records tool calls, not URLs.** Which pages a tenant visited
  is not recorded, because the URL travels as a tool argument and arguments are
  excluded on purpose. If you need visited-URL auditing, that is a deliberate
  trade to revisit, not an oversight.
- **Sticky sessions are required** for multi-replica deployments.
- **Browser behaviour is not live-verified in CI.** CI builds, vets, tests and
  smoke-tests the protocol; it does not drive a page. Verify on your own workload.

---

## Running it on your own machine, and reaching it from elsewhere

The smallest deployment is a PC, a Chrome and one command. This section is the version
for someone with no cloud account and no card — which rules out more than it sounds.

### First: on the same machine, there is nothing to expose

If the agent runs on the same computer as the browser, **do not tunnel anything.**

```bash
openwebhands init                      # writes config.yaml
openwebhands mcp-http --addr :8080     # serves MCP at /mcp, owns its own browser
```

Then point the agent at `http://127.0.0.1:8080/mcp`. That is the whole setup, and it is
the fastest path for one person on one machine.

**A tunnel is only for reaching the browser from somewhere else** — a phone, a laptop, a
friend's agent. Everything below is that case.

### A Quick Tunnel will not carry the MCP endpoint

Cloudflare's Quick Tunnels are free, need no account and no card, and are one command:

```bash
cloudflared tunnel --url http://localhost:8080
```

**They also do not support Server-Sent Events**, and this server's MCP transport answers
in SSE. Verified, not assumed:

```
$ curl -D- -X POST http://127.0.0.1:8080/mcp -H 'Authorization: Bearer ...' \
       -H 'Content-Type: application/json' -d '{"jsonrpc":"2.0","id":1,"method":"initialize"}'

HTTP/1.1 200 OK
Content-Type: text/event-stream
Mcp-Session-Id: Z5XJ2ZSC2NRIKJBGSV4SI3ABNI

event: message
data: {"jsonrpc":"2.0","id":1,"result":{"capabilities":...}}
```

`text/event-stream` is SSE. So a Quick Tunnel is likely to hang on every tool call.
**Test it in thirty seconds before building anything on it:**

```bash
cloudflared tunnel --url http://localhost:8080
# then, from another machine, against the trycloudflare URL it prints:
curl -sS -X POST https://<random>.trycloudflare.com/mcp \
     -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' \
     -d '{"jsonrpc":"2.0","id":1,"method":"initialize"}'
```

A JSON reply means it works. A hang means it does not, and you have lost nothing.

### What to use instead: Tailscale

**Free, no card, no domain, and it does not touch SSE.** It puts your machines on a private
network with stable names, so the address does not change when you restart.

```bash
# on the machine running the browser
curl -fsSL https://tailscale.com/install.sh | sh
sudo tailscale up

# find the name it gave you
tailscale status
#   my-pc   my-pc.tail1234.ts.net   linux   -

openwebhands mcp-http --addr :8080
```

The endpoint is now `http://my-pc.tail1234.ts.net:8080/mcp` from any device on your
tailnet, and nothing else on the internet can see it. **The agent gets a stable URL, the
stream is untouched, and there is no public surface to abuse.**

**Bind to the tailnet address rather than everything.** `--addr` takes one; give it the
`100.x.y.z` Tailscale address and the port is not open on your LAN either.

### If you want a public URL anyway

A **named** Cloudflare Tunnel does support SSE. It needs a domain on Cloudflare, and a
domain costs money — which is the one thing this section is written around. When you have
one, the difference from a Quick Tunnel is that it is a named tunnel with a DNS route:

```bash
cloudflared tunnel login
cloudflared tunnel create openwebhands
cloudflared tunnel route dns openwebhands api.example.com
cloudflared tunnel run --url http://localhost:8080 openwebhands
```

### Before you expose it at all

**A hosted browser is a browser somebody else can drive.** Set a token — without one,
`/mcp` drives a real browser for anyone who finds the URL:

```bash
OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)" openwebhands mcp-http --addr :8080
```

And on a public URL, keep `max_requests_per_minute` set. It defaults to 600, which is
generous; on a personal machine behind a tunnel, 60 is plenty.

