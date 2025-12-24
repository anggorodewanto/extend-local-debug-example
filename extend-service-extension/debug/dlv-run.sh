#!/bin/sh
set -e

# Delve run script
# Runs the Go application under Delve debugger in headless mode

APP_PATH="${APP_PATH:-/app/server}"
DLV_PORT="${DLV_PORT:-2345}"

echo "Starting Delve debugger..."
echo "  Binary: $APP_PATH"
echo "  Debug port: $DLV_PORT"
echo "  Mode: headless, accept-multiclient, continue on start"

exec dlv exec "$APP_PATH" \
    --headless \
    --listen=:${DLV_PORT} \
    --api-version=2 \
    --accept-multiclient \
    --continue
