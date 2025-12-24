# Debug Container Setup

This directory contains files for building a debug-enabled Docker image with SSH and Delve debugger support.

## Quick Start

### 1. Start the debug container

```bash
docker compose -f docker-compose.debug.yaml up --build -d
```

Or use VS Code task: **Docker Debug: Start**

### 2. Attach debugger

**Option A: Direct Connection (Recommended for local)**

1. In VS Code, select **"Attach to Docker Debug (Direct)"** from the Run & Debug dropdown
2. Press F5

**Option B: Via SSH Tunnel (for testing K8s-like workflow)**

This method mirrors how you would connect to a K8s pod where the Delve port isn't directly exposed.

**Step 1:** Start the SSH tunnel task
- Press `Ctrl+Shift+P` (or `Cmd+Shift+P` on macOS)
- Type "Tasks: Run Task"
- Select **"ssh-tunnel-start"**
- Enter password `debug` when prompted
- Keep the terminal open (tunnel runs in background)

**Step 2:** Attach the debugger
- Go to Run & Debug panel (Ctrl+Shift+D)
- Select **"Attach to Docker Debug (via SSH Tunnel)"**
- Press F5

**Step 3:** When done, close the SSH tunnel terminal

Or manually via command line:
```bash
# Terminal 1: Start tunnel
ssh -L 12345:localhost:2345 root@localhost -p 2222 -N
# Password: debug

# Then in VS Code: attach to "Attach to Docker Debug (via SSH Tunnel)"
```

Note: Uses port 12345 locally to avoid conflict with Docker's direct port mapping (2345).

### 3. Set breakpoints and debug

Set breakpoints in your Go code and they will be hit when the code executes.

### 4. Stop the container

```bash
docker compose -f docker-compose.debug.yaml down
```

Or use VS Code task: **Docker Debug: Stop**

## Ports

| Port | Service | Description |
|------|---------|-------------|
| 6565 | gRPC | Main gRPC server |
| 8000 | HTTP | gRPC-Gateway HTTP API |
| 8080 | HTTP | Prometheus metrics |
| 2345 | TCP | Delve debugger |
| 2222 | SSH | SSH server (maps to container port 22) |

## SSH Access

Default credentials:
- **Username:** root
- **Password:** debug

To use SSH key authentication instead, either:

1. Set the `AUTHORIZED_KEYS` environment variable in docker-compose.debug.yaml:
   ```yaml
   environment:
     - AUTHORIZED_KEYS=ssh-rsa AAAAB3... your-email@example.com
   ```

2. Or mount a keys file:
   ```yaml
   volumes:
     - ./debug/authorized_keys:/etc/debug-keys/authorized_keys:ro
   ```

## VS Code Configuration

### Launch Configurations

- **Debug: Service (Local)** - Run and debug locally without Docker
- **Attach to Docker Debug (Direct)** - Attach to running debug container
- **Attach to Docker Debug (via SSH Tunnel)** - Attach via SSH tunnel (starts tunnel automatically)

### Tasks

- **Docker Debug: Start** - Build and start the debug container
- **Docker Debug: Stop** - Stop the debug container
- **Docker Debug: Logs** - Follow container logs

## Troubleshooting

### Can't connect to debugger

1. Check container is running:
   ```bash
   docker compose -f docker-compose.debug.yaml ps
   ```

2. Check logs:
   ```bash
   docker compose -f docker-compose.debug.yaml logs
   ```

3. Verify Delve is listening:
   ```bash
   nc -zv localhost 2345
   ```

### Source mapping issues

If breakpoints aren't hit, check the `substitutePath` in `.vscode/launch.json`:
```json
"substitutePath": [
  {
    "from": "${workspaceFolder}",
    "to": "/build"
  }
]
```

The `to` path must match where the source code is located during the Docker build.

### SSH connection refused

1. Check SSH port is mapped:
   ```bash
   nc -zv localhost 2222
   ```

2. Check SSH logs in container:
   ```bash
   docker compose -f docker-compose.debug.yaml logs | grep sshd
   ```

## Files

- `Dockerfile.debug` - Multi-stage debug image with SSH + Delve + Supervisor
- `supervisord.conf` - Supervisor configuration to run SSH and app
- `entrypoint.sh` - Container entry point script
- `dlv-run.sh` - Delve wrapper script
