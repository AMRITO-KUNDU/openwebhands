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
      -o /out/openwebhands ./apps/cli

# ---- runtime ----
# Distroless: no shell, no package manager, no libc to speak of, runs as non-root.
# Nothing for an attacker to pivot through.
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="openwebhands" \
      org.opencontainers.image.description="A local browser layer for AI agents, over MCP." \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/AMRITO-KUNDU/openwebhands"

COPY --from=build /out/openwebhands /usr/local/bin/openwebhands
COPY config.yaml /etc/openwebhands/config.yaml

WORKDIR /etc/openwebhands

# The server speaks MCP over stdio. Run it attached to an agent:
#
#   docker run -i --rm --network host openwebhands
#
# Configuration is environment-first, so nothing secret bakes into the image:
#   CDP_URL        where the browser listens
#   BROWSER_MODE   chrome (default) or extension
#   BROWSER_LAUNCH_MODE  launch (own the browser) or attach (drive one you run)
ENV BROWSER_MODE=chrome \
    BROWSER_LAUNCH_MODE=attach \
    CDP_URL=ws://127.0.0.1:9222 \
    HEADLESS=true

# No EXPOSE and no HEALTHCHECK: there is no port to publish and no HTTP endpoint
# to probe. The process is healthy when it answers MCP on stdin.
ENTRYPOINT ["openwebhands"]
