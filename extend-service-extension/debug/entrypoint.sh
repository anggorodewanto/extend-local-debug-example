#!/bin/sh
set -e

echo "=== Debug Container Starting ==="

# Load SSH keys from various sources
if [ -n "$AUTHORIZED_KEYS" ]; then
    echo "Loading SSH keys from AUTHORIZED_KEYS environment variable..."
    echo "$AUTHORIZED_KEYS" > /root/.ssh/authorized_keys
    chmod 600 /root/.ssh/authorized_keys
elif [ -f /etc/debug-keys/authorized_keys ]; then
    echo "Loading SSH keys from /etc/debug-keys/authorized_keys..."
    cp /etc/debug-keys/authorized_keys /root/.ssh/authorized_keys
    chmod 600 /root/.ssh/authorized_keys
elif [ -f /root/.ssh/authorized_keys ]; then
    echo "Using existing /root/.ssh/authorized_keys..."
    chmod 600 /root/.ssh/authorized_keys
else
    echo "No SSH keys configured. Using password authentication (root:debug)"
fi

echo ""
echo "=== Debug Endpoints ==="
echo "  Delve debugger: port 2345"
echo "  SSH server:     port 22 (password: debug)"
echo "  gRPC server:    port 6565"
echo "  HTTP Gateway:   port 8000"
echo "  Metrics:        port 8080"
echo ""
echo "To connect debugger directly:"
echo "  VS Code: Use 'Attach to Docker Debug' launch config"
echo ""
echo "To connect via SSH tunnel:"
echo "  ssh -L 2345:localhost:2345 root@localhost -p 2222"
echo "  Then attach VS Code to localhost:2345"
echo "========================"
echo ""

exec /usr/bin/supervisord -c /etc/supervisord.conf
