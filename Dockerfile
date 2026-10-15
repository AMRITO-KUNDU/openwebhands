# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY . .
# Build from the workspace root; ./apps/cli is the main binary.
RUN CGO_ENABLED=0 go build -ldflags "-s -w -X main.Version=docker" -o /out/agentbrowser ./apps/cli

# ---- runtime stage ----
FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=build /out/agentbrowser /usr/local/bin/agentbrowser
COPY config.yaml /etc/agentbrowser/config.yaml

WORKDIR /etc/agentbrowser
ENV HEADLESS=true
# The binary speaks MCP over stdio and connects to a CDP endpoint
# (default ws://127.0.0.1:9222). Point CDP_URL at your browser server.
ENTRYPOINT ["agentbrowser"]
