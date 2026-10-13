#!/bin/bash
# Run this when internet is available
# This script downloads and starts the Lightpanda browser

echo "Downloading Lightpanda browser..."
curl -L -o lightpanda https://github.com/lightpanda-io/browser/releases/download/nightly/lightpanda-x86_64-linux
chmod +x ./lightpanda
echo "Starting Lightpanda CDP server on ws://127.0.0.1:9222"
./lightpanda serve --host 127.0.0.1 --port 9222 &
echo "Lightpanda running on ws://127.0.0.1:9222"
