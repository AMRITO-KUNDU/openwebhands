#!/bin/sh
set -eu

CDP_PORT="${CDP_PORT:-9222}"
PROFILE_DIR="${PROFILE_DIR:-/tmp/chrome-profile}"

echo "==> chromium on 127.0.0.1:$CDP_PORT"
chromium \
  --headless=new \
  --no-sandbox \
  --disable-gpu \
  --disable-dev-shm-usage \
  --disable-setuid-sandbox \
  --no-first-run \
  --no-default-browser-check \
  --remote-debugging-address=127.0.0.1 \
  --remote-debugging-port="$CDP_PORT" \
  --user-data-dir="$PROFILE_DIR" \
  about:blank &

# A static CDP_URL cannot work: the WebSocket path carries a UUID regenerated on
# every browser launch, so the container has to discover it at boot.
i=0
while [ "$i" -lt 60 ]; do
  URL=$(wget -qO- "http://127.0.0.1:$CDP_PORT/json/version" 2>/dev/null \
        | sed -n 's/.*"webSocketDebuggerUrl" *: *"\([^"]*\)".*/\1/p')
  if [ -n "$URL" ]; then
    export CDP_URL="$URL"
    echo "==> CDP_URL=$CDP_URL"
    break
  fi
  i=$((i + 1))
  sleep 0.5
done

if [ -z "${CDP_URL:-}" ]; then
  echo "chromium never exposed a debugger URL" >&2
  exit 1
fi

echo "==> openwebhands mcp-http on :${PORT:-8080}"
exec openwebhands mcp-http --addr ":${PORT:-8080}"
