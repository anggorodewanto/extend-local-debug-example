#!/bin/bash
# Start mitmproxy with auto-resolved backend IP
#
# Usage:
#   ./start-proxy.sh <backend_host> [mode] [port]
#
# Example:
#   ./start-proxy.sh your-namespace.internal.gamingservices.accelbyte.io mitmweb 443
#
# Or set environment variable:
#   export BACKEND_HOST=your-namespace.internal.gamingservices.accelbyte.io
#   ./start-proxy.sh

# Get backend host from argument or environment variable
BACKEND_HOST="${1:-$BACKEND_HOST}"

if [ -z "$BACKEND_HOST" ]; then
    echo "Error: BACKEND_HOST is required"
    echo ""
    echo "Usage: $0 <backend_host> [mode] [port]"
    echo "   or: BACKEND_HOST=<host> $0 [mode] [port]"
    echo ""
    echo "Example:"
    echo "   $0 your-namespace.internal.gamingservices.accelbyte.io mitmweb 443"
    exit 1
fi

# Shift arguments if backend_host was provided as first arg
if [ -n "$1" ] && [ "$1" = "$BACKEND_HOST" ]; then
    shift
fi

# Resolve IP using external DNS (bypasses hosts file)
echo "Resolving $BACKEND_HOST via external DNS..."

# Try dig first (more reliable parsing)
BACKEND_IP=$(dig +short "$BACKEND_HOST" @8.8.8.8 2>/dev/null | grep -E '^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$' | head -1)
echo "dig result: '$BACKEND_IP'"

# If dig didn't work, try nslookup
if [ -z "$BACKEND_IP" ]; then
    echo "dig failed, trying nslookup..."
    # Get all Address lines, filter out the DNS server address, take first IP
    BACKEND_IP=$(nslookup "$BACKEND_HOST" 8.8.8.8 2>/dev/null | \
        grep -E "Address:.*[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+" | \
        grep -v "8.8.8.8" | \
        head -1 | \
        grep -oE '[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+')
    echo "nslookup result: '$BACKEND_IP'"
fi

# Fallback if resolution failed
if [ -z "$BACKEND_IP" ]; then
    echo "Error: DNS resolution failed for $BACKEND_HOST"
    echo "Please check the hostname or set BACKEND_IP environment variable manually."
    exit 1
fi

echo "Backend IP: $BACKEND_IP"

# Export for proxy.py to use
export BACKEND_IP
export BACKEND_HOST

# Start mitmproxy
# Use 'mitmweb' for web UI, 'mitmproxy' for TUI, 'mitmdump' for headless
MODE="${1:-mitmweb}"
PORT="${2:-443}"

echo "Starting $MODE on port $PORT..."
echo "Web UI available at http://127.0.0.1:8081"
echo ""

# Run in reverse mode - proxy.py handles Host header and SNI
MITM_ARGS="-s proxy.py --mode reverse:https://$BACKEND_IP/ -p $PORT"
MITM_ARGS="$MITM_ARGS --ssl-insecure"
MITM_ARGS="$MITM_ARGS --set upstream_cert=false"
MITM_ARGS="$MITM_ARGS --set connection_strategy=lazy"

echo "Command: $MODE $MITM_ARGS"

if [ "$PORT" -lt 1024 ]; then
    sudo -E $MODE $MITM_ARGS
else
    $MODE $MITM_ARGS
fi
