# Extend Local Debug Example

This repository demonstrates how to locally debug an [AccelByte Gaming Services (AGS) Extend Service Extension](https://docs.accelbyte.io/gaming-services/services/extend/service-extension/) while it's being called by a real client.

## Components

```
extend-local-debug-example/
├── extend-service-extension/   # The gRPC service you're developing
└── tui-client/                 # Terminal UI client that calls AGS backend
```

### extend-service-extension

A Go-based Extend Service Extension template with:
- gRPC server with REST gateway
- Built-in authentication via AccelByte IAM
- Observability (metrics, tracing, logging)
- Simple `/v1/hello` endpoint as a starting point

### tui-client

A Terminal UI client that:
- Authenticates against AGS backend
- Calls service extension endpoints
- Demonstrates real client behavior for debugging

## How Local Debugging Works

The challenge: Your Extend Service Extension runs locally, but the client connects to the AGS backend (not localhost).

The solution: Use **mitmproxy** to intercept traffic and redirect specific endpoints to your local service.

```
┌─────────────┐      ┌─────────────┐      ┌─────────────────────┐
│  TUI Client │ ──── │  mitmproxy  │ ──── │  AGS Backend        │
│             │      │  (port 443) │      │  (production)       │
└─────────────┘      └──────┬──────┘      └─────────────────────┘
                           │
                           │ /ext-* requests
                           ▼
                    ┌─────────────────────┐
                    │  Local Service      │
                    │  (localhost:8000)   │
                    └─────────────────────┘
```

**Traffic flow:**
1. Client connects to `https://your-namespace.gamingservices.accelbyte.io`
2. Hosts file redirects this domain to `127.0.0.1`
3. mitmproxy receives the request on port 443
4. If path matches `/ext-*`, redirect to your local service
5. All other requests pass through to the real AGS backend

This allows you to:
- Set breakpoints in your local service
- See real client requests
- Test authentication flows
- Debug without deploying

## Quick Start

### 1. Start your local service

```bash
cd extend-service-extension
cp .env.template .env
# Edit .env with your AGS credentials
docker compose up --build
```

### 2. Set up mitmproxy

Follow the detailed guide: [**LOCAL_DEBUG_SETUP.md**](extend-service-extension/LOCAL_DEBUG_SETUP.md)

Key steps:
1. Install mitmproxy
2. Install mitmproxy CA certificate (system-wide)
3. Add hosts file entry to redirect AGS domain to localhost
4. Run mitmproxy on port 443

### 3. Run the TUI client

```bash
cd tui-client
cp .env.example .env
# Edit .env with your AGS credentials and SERVICE_URL
go run .
```

## Environment Variables

### extend-service-extension

| Variable | Description |
|----------|-------------|
| `AB_BASE_URL` | AGS backend URL |
| `AB_CLIENT_ID` | OAuth client ID |
| `AB_CLIENT_SECRET` | OAuth client secret |
| `AB_NAMESPACE` | Game namespace |
| `BASE_PATH` | Service base path (default: `/service`) |

### tui-client

| Variable | Description |
|----------|-------------|
| `AB_BASE_URL` | AGS backend URL |
| `AB_CLIENT_ID` | OAuth client ID |
| `AB_CLIENT_SECRET` | OAuth client secret |
| `SERVICE_URL` | URL to call service (use AGS URL when debugging via proxy) |
| `INSECURE_SKIP_TLS` | Skip TLS verification (for proxy debugging) |

## License

MIT License - see [LICENSE.txt](extend-service-extension/LICENSE.txt)
