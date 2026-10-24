# Deploy

One binary, one Chrome, one container. This walks from "running on your laptop" to "a URL
other people can call", in the order you should do it — because the fastest way to lose a
weekend is to start with the hard part.

**The order matters:** get it running unauthenticated, confirm it works, *then* add the
token, *then* add anything multi-tenant. Every step below is reversible on its own.

---

## Step 0 — Run it locally first

```bash
make build
./openwebhands demo
```

If `demo` describes a page, the binary, the browser and the network are all fine, and every
problem after this is a deployment problem rather than a code problem. Do not skip this.

---

## Step 1 — The unauthenticated edition

For a laptop, a private network, or a demo. **Anyone who can reach the port can drive the
browser**, so do not put this on the public internet.

```bash
docker build -t openwebhands .
docker run --rm -p 8080:8080 openwebhands
```

That is it. The container starts Chromium, discovers its debugger URL, and serves:

| route | what it is |
|---|---|
| `/healthz` | liveness. Always open. |
| `/readyz` | readiness. Always open. Reports whether the browser is connected. |
| `/mcp` | the MCP endpoint over Streamable HTTP |
| `/live` | the browser, as MJPEG |
| `/events` | what the session is doing, as SSE |

Check it:

```bash
curl -s localhost:8080/healthz
curl -s localhost:8080/readyz
```

Then point an MCP client at `http://localhost:8080/mcp`.

### With the compose file

`deploy/docker-compose.yml` runs the binary and a Chrome sidecar as two containers, which is
closer to how you will run it in the cloud:

```bash
docker compose -f deploy/docker-compose.yml up
```

---

## Step 2 — Add the token

**Do this before the port is public.** One environment variable:

```bash
docker run --rm -p 8080:8080 \
  -e OPENWEBHANDS_HTTP_TOKEN=$(openssl rand -hex 32) \
  openwebhands
```

`/mcp` now requires `Authorization: Bearer <token>`. `/healthz` and `/readyz` stay open, on
purpose — the platform's health check has no token and should not need one.

To run several tenants off one instance, use a token *map* instead — each entry is its own
tenant with its own workspace, and you can revoke one without touching the others:

```bash
-e OPENWEBHANDS_TOKENS="tok_team_a:team-a,tok_team_b:team-b"
```

Every token is compared in constant time with no early exit, so a token cannot be probed by
timing.

> **If you skip this step on a public host, you have published a browser.** It can reach your
> internal network. Treat `/mcp` like SSH, not like a metrics endpoint.

---

## Step 3 — Deploy it somewhere free

**Read this before picking a host: Chrome needs memory.** A headless Chromium with a page
open sits around **1.4 GB**. That single number decides which free tiers can actually run
this, and it rules out most of them.

| host | free tier | will it run a browser? |
|---|---|---|
| **Oracle Cloud Always Free** | 4 ARM cores, 24 GB RAM, always free | **Yes** — the one that genuinely fits. Pick an Ampere A1 instance. |
| **Hugging Face Spaces** | Docker space, 2 vCPU, 16 GB | **Yes**, and it is the fastest way to a public demo URL |
| **Fly.io** | small shared VMs | Only if you raise the memory; the default will OOM |
| **Render** | 512 MB | **No** — Chrome will be killed. Fine for the binary alone, not for a browser. |
| **Railway** | trial credit, then paid | Works, but the credit runs out |
| **Cloud Run / App Runner** | generous, but you set the memory | Works at 2 GB; cold starts are slow because Chrome has to boot |

### Oracle Always Free, in full

The one that costs nothing forever and has the memory to match:

```bash
# on the instance
sudo apt-get update && sudo apt-get install -y docker.io chromium
sudo usermod -aG docker $USER && newgrp docker

git clone https://github.com/AMRITO-KUNDU/openwebhands && cd openwebhands
docker build -t openwebhands .

docker run -d --restart=always --name owh -p 8080:8080 \
  -e OPENWEBHANDS_HTTP_TOKEN=$(openssl rand -hex 32) \
  openwebhands
```

Then open port 8080 in the instance's security list, and **put it behind TLS** before you
send the token over it — Caddy is two lines:

```
your-domain.example {
    reverse_proxy localhost:8080
}
```

**Put a reverse proxy in front for streaming.** `/live` is MJPEG and `/events` is SSE; both
are long-lived. If your proxy buffers, they will look broken while working perfectly.

### Hugging Face Spaces, for a demo URL today

Create a Docker Space, point it at this repository, and set `OPENWEBHANDS_HTTP_TOKEN` as a
secret. The Space's 16 GB is enough for Chrome. It sleeps when idle and wakes on the next
request — fine for showing someone, not for production.

---

## Step 4 — Kubernetes, when a free tier is no longer enough

```bash
kubectl apply -k deploy/k8s
```

Nine manifests: namespace, configmap, secret, deployment, service, HPA, PDB, network policy.

**The one thing to understand:** sessions live in the process. The Service sets
`sessionAffinity: ClientIP` so a client keeps talking to the instance holding its browser. A
shared session store is what makes replicas interchangeable, and until that exists **one
replica is the honest answer** — the HPA is there for when you have moved the session out.

Set the token from a real secret, never in the manifest:

```bash
kubectl -n openwebhands create secret generic owh \
  --from-literal=OPENWEBHANDS_HTTP_TOKEN=$(openssl rand -hex 32)
```

---

## Step 5 — The dashboard, keys and everything after

There is no hosted dashboard, and that is a deliberate position rather than an omission: a
dashboard means a control plane, and a control plane means holding your credentials. What
you get instead is the same surface, exposed for you to put a UI on:

- **Prometheus metrics** on `METRICS_PORT` (default `9090`) — per-tool call counts, latency,
  token totals, process uptime. Point Grafana at it and you have a dashboard in an
  afternoon.
- **`/events`** — every action, as SSE, for a live activity view.
- **`/live`** — the browser itself, as MJPEG, for a live view.
- **Webhooks** — `OPENWEBHANDS_WEBHOOK` posts signed JSON on every action, so a backend can
  react without polling. Set `OPENWEBHANDS_WEBHOOK_SECRET` and verify the
  `X-Openwebhands-Signature` header.

### If you want to sell this

The honest shape: run one instance per tenant behind your own auth, give each tenant a token
from `OPENWEBHANDS_TOKENS`, and bill for the compute. **Do not put multi-tenant state in one
process** until the session store exists.

---

## Step 6 — What to watch once it is live

- **`/readyz`** is the one that matters. `/healthz` says the process is up; `/readyz` says the
  browser connected. A container that is up with no browser will fail every request.
- **Memory.** Chrome is the cost. One browser, one page ≈ 1.4 GB. Watch the container, not
  the binary.
- **Restart the container, not the browser.** Chromium leaks over a long life; a weekly
  restart is cheaper than debugging it.
- **Keep the token out of the URL.** Bearer header only — a token in a query string ends up
  in logs.

---

## Free, and what "free" honestly means

You can run this for nothing on Oracle Always Free, and for a demo on Hugging Face Spaces.
What you cannot get free is the thing the cloud vendors sell — **residential proxies,
managed stealth, and CAPTCHA solving at scale.** Those are networks and accounts, not code.
OpenWebHands clears the two challenge types that clear without an account and hands the rest
to a person; if you need more than that, you buy it, and this stays the part you own.
