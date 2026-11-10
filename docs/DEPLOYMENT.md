# Deployment guide

For operators. If you are an agent *using* the tool, read
[`../skills/openwebhands/SKILL.md`](../skills/openwebhands/SKILL.md). If you are
working on the code, read [`../AGENTS.md`](../AGENTS.md).

## The shapes you can deploy

| Shape | Command | Use it for |
|---|---|---|
| **stdio MCP** | `openwebhands` | One agent, one process, the agent spawns it. The default. |
| **CLI + daemon** | `openwebhands serve` | One machine, many shells sharing a browser over a Unix socket. |
| **HTTP MCP** | `openwebhands mcp-http --addr :8080` | Many agents, one daemon, over the network. A bearer token is mandatory. |
| **Embedded** | `openwebhands/sdk` | A Go service driving a browser in-process, no daemon at all. |

Everything below is about the HTTP shape.

## Architecture

```
 agents ──HTTPS──▶  ingress / LB  ──▶  openwebhands pod
                                        ├── openwebhands  (distroless, :8080, :9090)
                                        └── chrome        (sidecar, CDP on loopback)
```

The daemon gives each authenticated HTTP tenant an isolated **workspace** (incognito
browser context + tab + refs). Tenant cookies and site storage last only as long as that
workspace; idle reaping closes the context. The HTTP endpoint preserves stateful MCP
sessions for older supported clients and routes protocol `2026-07-28` requests through
the stateless per-request handler. Browser workspaces remain in process memory, so requests
for the same tenant must stay pinned to one replica (see *Scaling*).

## Security — read this before you expose it

**`/mcp` drives a real browser with real credentials. Treat it like SSH, not like
a metrics endpoint.**

- **Authentication.** Send `Authorization: Bearer <token>` on every API request. Set
  `OPENWEBHANDS_HTTP_TOKEN` for one tenant, or `OPENWEBHANDS_TOKENS` (e.g.
  `tok1:team-a,tok2:team-b`) so each tenant has its own token — revoke one without
  touching the others. Without either variable, the HTTP server refuses to start,
  including on loopback. The CLI defaults to a loopback bind, but that does not
  replace authentication because a local tunnel or proxy can expose it remotely.
  `/healthz` and `/readyz` are intentionally open. Browser-view routes can use a token
  query parameter because images and browser forms cannot set Authorization headers;
  those URLs are sensitive and should not be shared. The takeover page and its state
  view follow that rule; takeover POST controls require a bearer header. MCP POST bodies
  are capped at 10 MiB.
- **Tenant isolation.** Each authenticated HTTP tenant gets a separate Chrome
  incognito browser context, isolating cookies and site storage as well as its tab.
  Contexts are ephemeral: reaping a workspace closes the context and clears its
  browser data. Browser views, replay frames, human challenges, challenge answers,
  and event streams are tenant-scoped. If allocation fails, tool calls fail closed
  rather than using the shared default tab. The process-global `browser_tabs` tool
  is unavailable to HTTP tenants, so they cannot list, switch to, or close one
  another's tabs. These contexts still share one Chrome process and OS account; for
  hostile trust boundaries, use a separate browser process/container per tenant.
  The `/takeover` panel resolves controls only within the authenticated tenant's
  workspace. `browser_pause` blocks new MCP calls, refuses to race an in-flight
  operation, and expires after 15 minutes; the panel can click, fill, select,
  check/uncheck, or submit accessible controls in that same tab. It does not provide
  arbitrary coordinate control for canvas-only or unnamed targets. Pause state is
  in-process memory, so keep the tenant pinned to the same replica and explicitly
  resume when finished; an idle workspace can still be reaped under the configured
  workspace TTL.
- **Filesystem.** Authenticated HTTP uploads are read only from a private per-tenant
  directory under `OPENWEBHANDS_HTTP_FILE_ROOT` (default: the process user's cache
  directory at `openwebhands/http-files`). Mount a writable volume there if clients
  need to upload staged files. HTTP `browser_download`, `browser_record`, and
  `browser_storage_save/load` are intentionally unavailable because their current
  underlying capture/session components are process-global, not tenant-aware.
- **Navigation.** Tenant-scoped HTTP clients can directly navigate only to HTTP(S)
  URLs or `about:blank`; direct `file:`, script, data, FTP, and browser-internal
  schemes are rejected. This does not prevent HTTP(S) pages or redirects from
  reaching private services, so egress filtering remains necessary.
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
- **Host protection.** The MCP SDK's localhost/Host protection is enabled by
  default. `OPENWEBHANDS_ALLOW_LOCALHOST=true` disables it; only do that behind a
  trusted proxy that validates the expected Host and prevents DNS rebinding. Bearer
  authentication remains mandatory either way.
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
- [ ] Keep `OPENWEBHANDS_ALLOW_LOCALHOST=false` unless a trusted ingress validates
      Host and protects against DNS rebinding.
- [ ] Container runs non-root, read-only root filesystem, all capabilities dropped
      (the provided manifests do this).
- [ ] Chrome runs as a sidecar with its own limits and a ≥1Gi `/dev/shm`.
- [ ] Egress is understood — the browser must reach the internet, and HTTP(S) can
      still reach private services unless the network blocks it. In a locked-down
      environment, use an egress gateway or proxy with a destination policy.
- [ ] NetworkPolicy restricts ingress to your ingress controller.
- [ ] Metrics scraping is authenticated or on a private network.

## Configuration

Every setting is environment-first. Precedence: defaults < `config.yaml` <
environment.

| Variable | Default | Meaning |
|---|---|---|
| `CDP_URL` | `ws://127.0.0.1:9222` | Where Chrome listens. |
| `PINCHTAB_URL` | *(empty)* | Optional PinchTab mapper endpoint; empty uses the built-in DOM mapper. |
| `OPENWEBHANDS_HTTP_TOKEN` | *(empty)* | Single-tenant bearer token for `/mcp`. **Set this**, or use the next row. |
| `OPENWEBHANDS_TOKENS` | *(empty)* | `tok1:team-a,tok2:team-b` — many tenants on one daemon. Takes precedence over `OPENWEBHANDS_HTTP_TOKEN`. |
| `OPENWEBHANDS_HTTP_FILE_ROOT` | `$XDG_CACHE_HOME/openwebhands/http-files` or the user's cache directory | Writable parent for per-tenant HTTP upload directories. |
| `OPENWEBHANDS_AUDIT_FILE` | *(empty → stderr)* | Append-only JSON audit trail of tool calls. |
| `OPENWEBHANDS_TLS_CERT` / `_KEY` | *(empty)* | Serve HTTPS directly. |
| `OPENWEBHANDS_ALLOW_LOCALHOST` | `false` | Disable the SDK's localhost/Host protection; leave false unless a trusted proxy validates requests. |
| `OPENWEBHANDS_MAX_WORKSPACES` | `50` (`0` = unlimited) | Concurrent workspaces per replica. |
| `OPENWEBHANDS_WORKSPACE_IDLE_MINUTES` | `30` | Idle workspaces are freed and their tabs closed. |
| `OPENWEBHANDS_MAX_REQUESTS_PER_MINUTE` | `600` (`0` = off) | Per-tenant token-bucket request limit; burst may reach the configured limit. |
| `OPENWEBHANDS_MAX_CONCURRENT` | `20` (`0` = off) | Per-tenant requests in flight. |
| `BROWSER_LAUNCH_MODE` | `launch` | `launch` an owned browser, or `attach` to the browser at `CDP_URL`. |
| `PROXY_URL` | *(empty)* | Egress proxy (launch mode only). |
| `USER_AGENT` | *(empty)* | Override for compatibility testing, not to evade access controls. |
| `HEADLESS` | `true` | Launch mode only. |
| `METRICS_PORT` | `9090` | Prometheus `/metrics` and `/healthz`. |

The built-in quotas are in-memory and enforced per process/replica, not across a
cluster. Use a shared ingress limiter or external quota service when a tenant needs
a global rate or concurrency ceiling.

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

- **Tenant affinity is required.** A workspace lives in one process. Route every
  request for a tenant to the same replica, using a trusted tenant identity at the
  ingress or another stable affinity key. Modern `2026-07-28` clients do not receive
  an MCP session ID, so do not rely on `Mcp-Session-Id` for them.
- **Horizontal.** Add replicas only with tenant-aware routing; browser workspaces
  are not shared across replicas.
- **Vertical.** Raising `OPENWEBHANDS_MAX_WORKSPACES` and the Chrome memory limit
  serves more tenants on one replica, within the available resources.
- **Scale conservatively.** Starting Chrome is expensive; allow time for a replica
  to become ready before sending it traffic.

## Upgrading

1. Roll the Deployment. `terminationGracePeriodSeconds: 30` lets in-flight tool
   calls drain — the HTTP server shuts down gracefully.
2. A rolling update **does** drop browser state: open tabs, refs and in-page
   sessions go away. Sessions saved with `browser_storage_save` survive; unsaved
   ones do not. Drain or accept that.
3. Refs are per page and per workspace, so a client that reconnects to a new
   replica must call `browser_look` again. Agents should treat handles as short-lived
   after a reconnect.

## Data handling and compliance

- **Default data flow.** Browser requests go to the pages the caller selects through
  Chrome. In launch mode, the operator may configure one fixed egress proxy.
  OpenWebHands does not send CAPTCHA or access-challenge metadata to a solver service.
  Explicitly configured webhooks have their own event payloads; review those settings
  before deployment.
- **Credentials stay in operator control.** The framework does not persist account
  passwords or 2FA secrets. Session files are written only when requested and contain
  sensitive browser state, so protect them like credentials.
- **Respect access controls.** The framework has no built-in browser-fingerprint
  masking, CAPTCHA automation, proxy-pool rotation, or bot-wall retries. The optional
  User-Agent override is for compatibility testing, not a bypass. When a challenge or
  access denial is recognized, stop the workflow. A user-controlled session or proxy
  does not authorize ignoring a site's rules.
- **Licence:** Apache-2.0. Audit it, fork it, vendor it.

## Known limits — stated plainly

- **No per-tenant quotas.** `OPENWEBHANDS_MAX_WORKSPACES` is per replica, not per
  tenant — one busy tenant can consume the whole cap.
- **The audit trail records tool calls, not URLs.** Which pages a tenant visited
  is not recorded, because the URL travels as a tool argument and arguments are
  excluded on purpose. If you need visited-URL auditing, that is a deliberate
  trade to revisit, not an oversight.
- **Tenant affinity is required** for multi-replica deployments because workspaces
  are held in process memory; modern stateless MCP clients still need this affinity.
- **Browser behaviour is not live-verified in CI.** CI builds, vets, tests and
  smoke-tests the protocol; it does not drive a page. Verify on your own workload.

---

## Running it on your own machine, and reaching it from elsewhere

The smallest deployment is a PC, a Chrome and one command. This section is the version
for someone with no cloud account and no card — which rules out more than it sounds.

### First: on the same machine, there is nothing to expose

If the agent runs on the same computer as the browser, **do not tunnel anything.**

```bash
openwebhands init                      # writes config.yaml with a private random token
openwebhands mcp-http                   # loopback-only at 127.0.0.1:8080 by default
```

`init` stores a bearer token in `config.yaml`; configure the same token in the agent.
Then point it at `http://127.0.0.1:8080/mcp`.

**A tunnel is only for reaching the browser from somewhere else** — a phone, a laptop, a
friend's agent. Everything below is that case.

### Quick Tunnel compatibility

Cloudflare Quick Tunnels are one command, but proxy behavior depends on the MCP
transport mode. Older stateful clients may use session IDs and event streams;
`2026-07-28` clients use stateless per-request calls without a persistent session.
The proxy must still forward Authorization and MCP protocol headers correctly. Do
not infer full compatibility from a raw `initialize` request: test the actual MCP
client, token, and remote route you intend to use before relying on the tunnel.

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

export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"
TAILNET_IP="$(tailscale ip -4 | head -n1)"
test -n "$TAILNET_IP" || { echo "Tailscale IPv4 address not found" >&2; exit 1; }
openwebhands mcp-http --addr "${TAILNET_IP}:8080"
```

The endpoint is now `http://my-pc.tail1234.ts.net:8080/mcp` from any device on your
tailnet; configure the same bearer token in the agent. The tailnet reduces network
exposure but does not replace endpoint authentication.

**Bind to the tailnet address rather than everything.** The example uses the first
`100.x.y.z` address reported by Tailscale, so the port is not open on your LAN either.

### If you want a public URL anyway

A **named** Cloudflare Tunnel does support SSE. It needs a domain on Cloudflare, and a
domain costs money — which is the one thing this section is written around. When you have
one, the difference from a Quick Tunnel is that it is a named tunnel with a DNS route:

```bash
cloudflared tunnel login
cloudflared tunnel create openwebhands
cloudflared tunnel route dns openwebhands api.example.com
export OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)"
openwebhands mcp-http --addr 127.0.0.1:8080
cloudflared tunnel run --url http://127.0.0.1:8080 openwebhands
```

### Before you expose it at all

**A hosted browser is a browser somebody else can drive.** A token is required before
the HTTP server will start on any address:

```bash
OPENWEBHANDS_HTTP_TOKEN="$(openssl rand -hex 32)" openwebhands mcp-http --addr :8080
```

And on a public URL, keep `max_requests_per_minute` set. It defaults to 600, which is
generous; on a personal machine behind a tunnel, 60 is plenty.
