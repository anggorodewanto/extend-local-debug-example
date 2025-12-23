# Local Debug Setup Guide

This guide explains how to intercept traffic destined for the AGS backend and redirect specific endpoints to your locally running service using mitmproxy.

## Prerequisites

- Python 3.8+ installed
- Local service running on `localhost:8000`
- Your AGS backend hostname (e.g., `your-namespace.internal.gamingservices.accelbyte.io`)

## 1. Install mitmproxy

### Windows

```powershell
# Using pip
pip install mitmproxy

# Or using Chocolatey
choco install mitmproxy
```

### macOS

```bash
# Using pip
pip install mitmproxy

# Or using Homebrew
brew install mitmproxy
```

### Linux

```bash
# Using pip
pip install mitmproxy

# Or using package manager (Debian/Ubuntu)
sudo apt install mitmproxy
```

Verify installation:

```bash
mitmproxy --version
```

## 2. Backend IP Resolution

The AGS backend IP address may change over time. The wrapper scripts (`start-proxy.sh` / `start-proxy.ps1`) **automatically resolve the current IP** on startup using external DNS (Google 8.8.8.8), bypassing your local hosts file.

This means **the order of operations doesn't matter** - you can modify hosts first or start the proxy first.

### Check Current IP Manually

```bash
# Windows PowerShell
Resolve-DnsName <YOUR_AGS_HOST> | Select-Object -ExpandProperty IPAddress

# macOS / Linux
dig +short <YOUR_AGS_HOST> @8.8.8.8
# or
nslookup <YOUR_AGS_HOST> 8.8.8.8
```

## 3. Edit Hosts File

You need to redirect your AGS domain to localhost so traffic goes through mitmproxy.

Replace `<YOUR_AGS_HOST>` with your actual AGS hostname (e.g., `your-namespace.internal.gamingservices.accelbyte.io`).

### Windows

1. Open Notepad **as Administrator**
2. Open file: `C:\Windows\System32\drivers\etc\hosts`
3. Add this line at the end:
   ```
   127.0.0.1 <YOUR_AGS_HOST>
   ```
4. Save the file

**Alternative (PowerShell as Administrator):**

```powershell
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "`n127.0.0.1 <YOUR_AGS_HOST>"
```

### macOS

```bash
sudo nano /etc/hosts
```

Add this line:

```
127.0.0.1 <YOUR_AGS_HOST>
```

Save with `Ctrl+O`, exit with `Ctrl+X`.

Flush DNS cache:

```bash
sudo dscacheutil -flushcache; sudo killall -HUP mDNSResponder
```

### Linux

```bash
sudo nano /etc/hosts
```

Add this line:

```
127.0.0.1 <YOUR_AGS_HOST>
```

Save and exit. Flush DNS cache (if applicable):

```bash
# Ubuntu/Debian with systemd-resolved
sudo systemd-resolve --flush-caches

# Or restart nscd if installed
sudo systemctl restart nscd
```

## 4. Install mitmproxy CA Certificate

Install the mitmproxy CA certificate system-wide so **all clients** (including opaque binaries) trust mitmproxy's certificates. This is the recommended approach.

First, run mitmproxy once to generate the certificates:

```bash
mitmproxy --version
```

Certificates are created at:
- **Windows**: `%USERPROFILE%\.mitmproxy\`
- **macOS/Linux**: `~/.mitmproxy/`

### Windows (PowerShell as Administrator)

```powershell
certutil -addstore -f "ROOT" $env:USERPROFILE\.mitmproxy\mitmproxy-ca-cert.cer
```

### macOS

```bash
sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain ~/.mitmproxy/mitmproxy-ca-cert.pem
```

### Linux

```bash
# Copy the certificate
sudo cp ~/.mitmproxy/mitmproxy-ca-cert.pem /usr/local/share/ca-certificates/mitmproxy.crt

# Update system certificate store
sudo update-ca-certificates
```

> **Note:** After installing the CA certificate, any application using the system certificate store will trust mitmproxy. This works with opaque/binary clients that you cannot modify.

## 5. Run mitmproxy

The proxy must listen on **port 443** since that's where AGS clients connect. This requires elevated privileges.

Use the provided wrapper scripts that automatically resolve the backend IP via external DNS (bypassing the hosts file).

### Configuration

The proxy can be configured via environment variables:

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `BACKEND_HOST` | Yes | - | Your AGS hostname (e.g., `your-namespace.internal.gamingservices.accelbyte.io`) |
| `PATH_PREFIX` | No | `/ext-` | Requests starting with this prefix are redirected to local service |
| `LOCAL_PATH_PREFIX` | No | `/service` | Path prefix for the local service (replaces `PATH_PREFIX`) |
| `LOCAL_SERVICE_PORT` | No | `8000` | Port where your local service is running |

**Path Rewriting:**

Requests matching `PATH_PREFIX` are rewritten and sent to your local service:

```
https://<BACKEND_HOST>/<PATH_PREFIX>/foo/bar
    ↓ redirects to ↓
http://localhost:<LOCAL_SERVICE_PORT>/<LOCAL_PATH_PREFIX>/foo/bar
```

All other requests pass through to the real AGS backend.

### Linux / macOS

```bash
# Web interface mode (recommended)
./start-proxy.sh <YOUR_AGS_HOST> mitmweb 443

# Interactive TUI mode
./start-proxy.sh <YOUR_AGS_HOST> mitmproxy 443

# Headless mode
./start-proxy.sh <YOUR_AGS_HOST> mitmdump 443

# Or set environment variables
export BACKEND_HOST=<YOUR_AGS_HOST>
export PATH_PREFIX=/ext-myservice-      # Optional: incoming path prefix to match
export LOCAL_PATH_PREFIX=/myservice     # Optional: local service path prefix
./start-proxy.sh mitmweb 443
```

The script will:
1. Resolve the backend IP via Google DNS (8.8.8.8)
2. Start mitmproxy with the correct IP and configuration
3. Use `sudo` automatically for port 443

### Windows (PowerShell as Administrator)

```powershell
# Web interface mode (recommended)
.\start-proxy.ps1 -BackendHost <YOUR_AGS_HOST> -Mode mitmweb -Port 443

# Interactive TUI mode
.\start-proxy.ps1 -BackendHost <YOUR_AGS_HOST> -Mode mitmproxy -Port 443

# Headless mode
.\start-proxy.ps1 -BackendHost <YOUR_AGS_HOST> -Mode mitmdump -Port 443

# Or set environment variables
$env:BACKEND_HOST = "<YOUR_AGS_HOST>"
$env:PATH_PREFIX = "/ext-myservice-"      # Optional: incoming path prefix to match
$env:LOCAL_PATH_PREFIX = "/myservice"     # Optional: local service path prefix
.\start-proxy.ps1 -Mode mitmweb -Port 443
```

The web interface opens at `http://127.0.0.1:8081` for inspecting traffic.

### Manual Method (if scripts don't work)

If you prefer to run manually, first resolve the backend IP:

```bash
# Get IP via external DNS (replace with your AGS host)
nslookup <YOUR_AGS_HOST> 8.8.8.8
```

Then run mitmproxy with the IP directly:

```bash
# Linux/macOS (replace <IP> and <YOUR_AGS_HOST> with actual values)
export BACKEND_HOST=<YOUR_AGS_HOST>
sudo -E mitmweb -s proxy.py --mode reverse:https://<IP>/ -p 443 --ssl-insecure --set upstream_cert=false --set connection_strategy=lazy

# Windows (replace <IP> and <YOUR_AGS_HOST> with actual values)
$env:BACKEND_HOST = "<YOUR_AGS_HOST>"
mitmweb -s proxy.py --mode reverse:https://<IP>/ -p 443 --ssl-insecure --set upstream_cert=false --set connection_strategy=lazy
```

> **Important:** Do NOT use the hostname in `--mode reverse:` - it will resolve to localhost and create a loop.

## 6. Verify Setup

1. Ensure your local service is running on `localhost:8000`
2. Start mitmproxy (on port 443)
3. Run your client application
4. Or test with curl:

```bash
curl https://<YOUR_AGS_HOST>/ext-<YOUR_PATH_PREFIX>/test
```

You should see:
- The request logged in mitmproxy
- Traffic hitting your local service at `/service/test`

## 7. Cleanup

When done debugging, restore normal traffic flow.

### Remove Hosts Entry

#### Windows (PowerShell as Administrator)

```powershell
# Replace <YOUR_AGS_HOST> with your actual hostname
(Get-Content "C:\Windows\System32\drivers\etc\hosts") | Where-Object { $_ -notmatch "<YOUR_AGS_HOST>" } | Set-Content "C:\Windows\System32\drivers\etc\hosts"
```

#### macOS / Linux

```bash
# Replace <YOUR_AGS_HOST> with your actual hostname
sudo sed -i.bak '/<YOUR_AGS_HOST>/d' /etc/hosts
```

### Remove mitmproxy CA Certificate

#### Windows (PowerShell as Administrator)

```powershell
certutil -delstore "ROOT" mitmproxy
```

#### macOS

```bash
sudo security delete-certificate -c mitmproxy
```

#### Linux

```bash
sudo rm /usr/local/share/ca-certificates/mitmproxy.crt
sudo update-ca-certificates --fresh
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| `Address already in use` | Another process is using port 443. Stop it or check for existing web servers |
| `Permission denied` binding port 443 | Run with `sudo` (Linux/macOS) or as Administrator (Windows) |
| `dial tcp 127.0.0.1:443: connection refused` | mitmproxy not running on port 443 |
| SSL certificate errors | Install the mitmproxy CA certificate (see section 4) |
| 404 errors from backend | Ensure `proxy.py` is loaded (check logs for SNI/Host header settings) |
| Connection refused to local service | Ensure local service is running on `localhost:8000` |
| DNS not resolving to localhost | Flush DNS cache (see section 3) |
| Permission denied (hosts file) | Run editor/command as Administrator (Windows) or use `sudo` (macOS/Linux) |
| TLS handshake timeout | Backend IP might have changed; restart the proxy to re-resolve |

### Alternative: Skip TLS Verification (Development Only)

If you cannot install the CA certificate system-wide, some clients support skipping TLS verification. For the TUI client, set the environment variable:

```bash
# Linux/macOS
INSECURE_SKIP_TLS=true ./tui-client

# Windows PowerShell
$env:INSECURE_SKIP_TLS="true"; .\tui-client.exe
```

> **Warning:** This only works for clients you can configure. For opaque binaries, you must install the CA certificate.

## Quick Reference

```bash
# Set your AGS hostname
export BACKEND_HOST=your-namespace.internal.gamingservices.accelbyte.io

# Install CA certificate (Linux)
sudo cp ~/.mitmproxy/mitmproxy-ca-cert.pem /usr/local/share/ca-certificates/mitmproxy.crt && sudo update-ca-certificates

# Add hosts entry (Linux/macOS)
echo "127.0.0.1 $BACKEND_HOST" | sudo tee -a /etc/hosts

# Run proxy with web UI (Linux/macOS)
./start-proxy.sh $BACKEND_HOST mitmweb 443

# Run proxy with web UI (Windows - run PowerShell as Administrator)
.\start-proxy.ps1 -BackendHost $env:BACKEND_HOST -Mode mitmweb -Port 443

# Test endpoint (no -k flag needed if CA is installed)
curl https://$BACKEND_HOST/ext-your-path/test

# Cleanup (Linux)
sudo rm /usr/local/share/ca-certificates/mitmproxy.crt && sudo update-ca-certificates --fresh
sudo sed -i.bak "/$BACKEND_HOST/d" /etc/hosts
```
