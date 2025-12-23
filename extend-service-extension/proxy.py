"""
mitmproxy script to redirect specific paths to local service.

Usage:
    mitmproxy -s proxy.py -p 443 --ssl-insecure
"""

import os
import socket
import subprocess
from mitmproxy import http, ctx

# Configuration - set via environment variables
BACKEND_HOST = os.environ.get("BACKEND_HOST", "")
PATH_PREFIX = os.environ.get("PATH_PREFIX", "/ext-")
LOCAL_PATH_PREFIX = os.environ.get("LOCAL_PATH_PREFIX", "/service")
LOCAL_SERVICE_HOST = "localhost"
LOCAL_SERVICE_PORT = int(os.environ.get("LOCAL_SERVICE_PORT", "8000"))
BACKEND_PORT = 443

# Fallback IP (used if DNS resolution fails)
FALLBACK_BACKEND_IP = os.environ.get("BACKEND_IP", "")


def resolve_via_external_dns(hostname: str, dns_server: str = "8.8.8.8") -> str | None:
    """Resolve hostname using external DNS server, bypassing hosts file."""
    try:
        result = subprocess.run(
            ["dig", "+short", hostname, f"@{dns_server}"],
            capture_output=True,
            text=True,
            timeout=5
        )
        for line in result.stdout.strip().split("\n"):
            line = line.strip()
            # Check if it looks like an IP address
            if line and line[0].isdigit() and "." in line:
                return line
    except Exception:
        pass

    # Fallback to nslookup
    try:
        result = subprocess.run(
            ["nslookup", hostname, dns_server],
            capture_output=True,
            text=True,
            timeout=5
        )
        lines = result.stdout.split("\n")
        for line in lines:
            if "Address:" in line and dns_server not in line and "#" not in line:
                ip = line.split("Address:")[-1].strip()
                if ip and ip[0].isdigit():
                    return ip
    except Exception:
        pass
    return None


def resolve_backend_ip() -> str:
    """Resolve the backend hostname to IP address."""
    try:
        ip = socket.gethostbyname(BACKEND_HOST)
        # Check if hosts file is redirecting to localhost
        if ip.startswith("127."):
            ctx.log.warn(f"Hosts file redirects {BACKEND_HOST} to {ip}, using external DNS...")
            external_ip = resolve_via_external_dns(BACKEND_HOST)
            if external_ip:
                ctx.log.info(f"Resolved via external DNS: {BACKEND_HOST} -> {external_ip}")
                return external_ip
            ctx.log.warn(f"External DNS failed, using fallback IP: {FALLBACK_BACKEND_IP}")
            return FALLBACK_BACKEND_IP
        ctx.log.info(f"Resolved {BACKEND_HOST} -> {ip}")
        return ip
    except socket.gaierror as e:
        ctx.log.error(f"Failed to resolve {BACKEND_HOST}: {e}")
        return FALLBACK_BACKEND_IP


class LocalRedirectAddon:
    def __init__(self):
        self.backend_ip = None

    def load(self, loader):
        """Called when the addon is loaded. Resolve backend IP."""
        if not BACKEND_HOST:
            ctx.log.error("BACKEND_HOST environment variable is required!")
            ctx.log.error("Set it to your AGS URL, e.g.: export BACKEND_HOST=your-namespace.internal.gamingservices.accelbyte.io")
            return
        self.backend_ip = resolve_backend_ip()
        ctx.log.info(f"Configuration:")
        ctx.log.info(f"  BACKEND_HOST: {BACKEND_HOST}")
        ctx.log.info(f"  BACKEND_IP: {self.backend_ip}")
        ctx.log.info(f"  PATH_PREFIX: {PATH_PREFIX}")
        ctx.log.info(f"  LOCAL_PATH_PREFIX: {LOCAL_PATH_PREFIX}")
        ctx.log.info(f"  LOCAL_SERVICE_PORT: {LOCAL_SERVICE_PORT}")
        ctx.log.info(f"  Routing: {PATH_PREFIX}* -> localhost:{LOCAL_SERVICE_PORT}{LOCAL_PATH_PREFIX}*")

    def request(self, flow: http.HTTPFlow) -> None:
        # Resolve IP on first request if not already done
        if not self.backend_ip:
            self.backend_ip = resolve_backend_ip()

        path = flow.request.path

        if path.startswith(PATH_PREFIX):
            # Rewrite path: /<PATH_PREFIX>/foo -> /<LOCAL_PATH_PREFIX>/foo
            new_path = LOCAL_PATH_PREFIX + path[len(PATH_PREFIX):]

            ctx.log.info(f"REDIRECT: {path} -> {LOCAL_SERVICE_HOST}:{LOCAL_SERVICE_PORT}{new_path}")

            flow.request.host = LOCAL_SERVICE_HOST
            flow.request.port = LOCAL_SERVICE_PORT
            flow.request.scheme = "http"
            flow.request.path = new_path
        else:
            # Forward to original backend
            ctx.log.info(f"FORWARD: {path} -> {BACKEND_HOST} ({self.backend_ip})")

            # Set the Host/authority header (works for both HTTP/1.1 and HTTP/2)
            # This must be set BEFORE the request is sent
            flow.request.host_header = BACKEND_HOST

    def tls_start_server(self, data) -> None:
        """Set SNI for upstream TLS connection."""
        # Override the SNI to use the hostname instead of IP
        try:
            server_address = data.context.server.address
            ctx.log.info(f"TLS to server: {server_address}, setting SNI to: {BACKEND_HOST}")
            # Set the SNI
            data.context.server.sni = BACKEND_HOST
        except Exception as e:
            ctx.log.error(f"Error setting SNI: {e}")

    def responseheaders(self, flow: http.HTTPFlow) -> None:
        """Log response for debugging."""
        ctx.log.info(f"RESPONSE: {flow.response.status_code} for {flow.request.path}")


addons = [LocalRedirectAddon()]
