# ---- build agentbrowser ----
FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.work go.work.sum ./
RUN go work sync || true
COPY . .

# No BuildKit cache mounts here on purpose: Railway's Dockerfile parser rejects
# "--mount=type=cache" without an explicit id, and the plain form is portable to
# every builder. The Go module download lives inside this layer, so a cached
# layer still means no re-download.
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.Version=railway" \
      -o /out/agentbrowser ./apps/cli

# ---- runtime: the browser AND the tool, in one container ----
# A managed platform runs one container per service, so the Chrome sidecar that
# docker-compose.yml uses cannot come along. This image carries both.
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates wget chromium \
 && rm -rf /var/lib/apt/lists/*

COPY --from=build /out/agentbrowser /usr/local/bin/agentbrowser
COPY deploy/railway/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

# CDP_URL is deliberately NOT set: the entrypoint derives it from the browser it
# just started. A static value cannot work — see the entrypoint's comment.
ENV HEADLESS=true \
    AGENTBROWSER_ALLOW_LOCALHOST=true \
    CDP_PORT=9222 \
    BROWSER_LAUNCH_MODE=attach

EXPOSE 8080
ENTRYPOINT ["/entrypoint.sh"]
