# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.25-bookworm AS build
ARG VERSION=docker
WORKDIR /src

# Warm the module cache first so a source-only change does not re-download.
COPY go.work go.work.sum ./
RUN go work sync || true
COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X main.Version=${VERSION}" \
      -o /out/agentbrowser ./apps/cli

# ---- runtime ----
# Distroless: no shell, no package manager, no libc to speak of, runs as non-root.
# The binary's own `healthcheck` subcommand is the probe, so the image needs
# neither curl nor a shell — nothing for an attacker to pivot through.
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="agentbrowser" \
      org.opencontainers.image.description="A browser for AI agents — MCP, CLI and an embeddable Go SDK." \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.source="https://github.com/AMRITO-KUNDU/agentbrowser"

COPY --from=build /out/agentbrowser /usr/local/bin/agentbrowser
COPY config.yaml /etc/agentbrowser/config.yaml

WORKDIR /etc/agentbrowser

# Configuration is environment-first so secrets never bake into the image.
#   CDP_URL                       where the browser listens
#   AGENTBROWSER_HTTP_TOKEN       bearer token required on /mcp
#   AGENTBROWSER_TLS_CERT/_KEY    serve HTTPS
#   AGENTBROWSER_MAX_WORKSPACES   concurrent-client cap
ENV BROWSER_LAUNCH_MODE=attach \
    CDP_URL=ws://127.0.0.1:9222 \
    HEADLESS=true \
    AGENTBROWSER_ALLOW_LOCALHOST=true

EXPOSE 8080 9090

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["agentbrowser", "healthcheck", "--url", "http://127.0.0.1:8080/healthz"]

# Default to the deployment mode; `docker run <image> serve` or plain stdio still
# work by overriding the command.
ENTRYPOINT ["agentbrowser"]
CMD ["mcp-http", "--addr", ":8080"]
