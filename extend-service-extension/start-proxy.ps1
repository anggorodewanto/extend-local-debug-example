# Start mitmproxy with auto-resolved backend IP
# Run as Administrator for port 443
#
# Usage:
#   .\start-proxy.ps1 -BackendHost <host> [-Mode mitmweb] [-Port 443]
#
# Example:
#   .\start-proxy.ps1 -BackendHost your-namespace.internal.gamingservices.accelbyte.io
#
# Or set environment variable:
#   $env:BACKEND_HOST = "your-namespace.internal.gamingservices.accelbyte.io"
#   .\start-proxy.ps1

param(
    [string]$BackendHost = $env:BACKEND_HOST,
    [string]$Mode = "mitmweb",
    [int]$Port = 443
)

if (-not $BackendHost) {
    Write-Host "Error: BackendHost is required" -ForegroundColor Red
    Write-Host ""
    Write-Host "Usage: .\start-proxy.ps1 -BackendHost <host> [-Mode mitmweb] [-Port 443]"
    Write-Host "   or: `$env:BACKEND_HOST = '<host>'; .\start-proxy.ps1"
    Write-Host ""
    Write-Host "Example:"
    Write-Host "   .\start-proxy.ps1 -BackendHost your-namespace.internal.gamingservices.accelbyte.io"
    exit 1
}

$BACKEND_HOST = $BackendHost

# Resolve IP using external DNS (bypasses hosts file)
Write-Host "Resolving $BACKEND_HOST via external DNS..."

# Try nslookup with external DNS
try {
    $result = nslookup $BACKEND_HOST 8.8.8.8 2>$null
    # Get all Address lines, filter out the DNS server, take the first IP
    $BACKEND_IP = ($result | Select-String -Pattern "Address:\s+(\d+\.\d+\.\d+\.\d+)" -AllMatches |
                   ForEach-Object { $_.Matches } |
                   Where-Object { $_.Groups[1].Value -ne "8.8.8.8" } |
                   Select-Object -First 1).Groups[1].Value
    Write-Host "nslookup result: '$BACKEND_IP'"
} catch {
    $BACKEND_IP = $null
}

# Fallback if resolution failed
if (-not $BACKEND_IP) {
    Write-Host "Error: DNS resolution failed for $BACKEND_HOST" -ForegroundColor Red
    Write-Host "Please check the hostname or set BACKEND_IP environment variable manually."
    exit 1
}

Write-Host "Backend IP: $BACKEND_IP"

# Set environment variables for proxy.py
$env:BACKEND_IP = $BACKEND_IP
$env:BACKEND_HOST = $BACKEND_HOST

Write-Host "Starting $Mode on port $Port..."
Write-Host "Web UI available at http://127.0.0.1:8081"
Write-Host ""

$mitmArgs = @(
    "-s", "proxy.py",
    "--mode", "reverse:https://${BACKEND_IP}/",
    "-p", $Port,
    "--ssl-insecure",
    "--set", "upstream_cert=false",
    "--set", "connection_strategy=lazy"
)

Write-Host "Command: $Mode $($mitmArgs -join ' ')"

& $Mode @mitmArgs
