# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.25-bookworm AS build
ARG VERSION=docker
WORKDIR /src

# The module cache is a mount rather than a layer, so it survives across builds
# and a source-only change never re-downloads a dependency. The earlier attempt
# to warm it with `go work sync` before the sources were copied did nothing: the
# workspace lists module directories that did not exist yet, and `|| true` hid it.
COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 go build -trimpath \
      -ldflags "-s -w -X github.com/AMRITO-KUNDU/openwebhands/sdk.Version=${VERSION}" \
      -o /out/openwebhands ./apps/cli

# ---- runtime ----
# Distroless: no shell, no package manager, no libc to speak of, runs as non-root.
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="openwebhands" \
      org.opencontainers.image.description="A browser for agents, over MCP." \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/AMRITO-KUNDU/openwebhands"

COPY --from=build /out/openwebhands /usr/local/bin/openwebhands
COPY config.yaml /etc/openwebhands/config.yaml
COPY LICENSE NOTICE /usr/share/licenses/openwebhands/

WORKDIR /etc/openwebhands

# The server speaks MCP over stdio. Run it attached to an agent:
#
#   docker run -i --rm --network host openwebhands
#
# Configuration is environment-first, so nothing secret bakes into the image.
ENV OPENWEBHANDS_HEADLESS=true \
    OPENWEBHANDS_ARGS=no-sandbox

# No EXPOSE and no HEALTHCHECK: there is no port to publish and no HTTP endpoint
# to probe. The process is healthy when it answers MCP on stdin.
ENTRYPOINT ["openwebhands"]
