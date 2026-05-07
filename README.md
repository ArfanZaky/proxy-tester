# 🔍 Proxy Tester

Web-based proxy testing tool using real browser engines (Rod/Chromium). Test HTTP proxy connectivity with live streaming logs and IP detection.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green)

## Features

- 🌐 **Real Browser Testing** — Uses Rod (Chromium) to test proxies through actual browser navigation
- 🔐 **Auth Support** — Optional username/password authentication
- 📡 **Live Streaming Logs** — Real-time SSE log panel in the browser
- 🎯 **IP Detection** — Shows the proxy's exit IP via httpbin.org
- ⏱️ **Latency Measurement** — Measures proxy response time
- 🛡️ **Credential Masking** — Proxy credentials are never exposed in logs
- 🔌 **Engine Adapter Pattern** — Extensible architecture (Camoufox planned)

## Quick Start

### Prerequisites

- Go 1.22+
- Chromium browser (`chromium-browser` or `google-chrome`)

### Install & Run

```bash
git clone https://github.com/ArfanZaky/proxy-tester.git
cd proxy-tester
go mod tidy
go build -o proxy-tester ./cmd/
./proxy-tester
```

Open `http://localhost:8899` in your browser.

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT`   | `8899`  | HTTP server port |

### Run with custom port

```bash
PORT=3000 ./proxy-tester
```

## Usage

1. Enter proxy **Host** and **Port**
2. Optionally enter **Username** and **Password** for authenticated proxies
3. Select **Engine** (Rod/Chromium available, Camoufox coming soon)
4. Click **🚀 Test Proxy**
5. Watch live logs and see the result banner

## API

### Health Check
```
GET /api/health
→ {"status": "ok"}
```

### Test Proxy (SSE Stream)
```
POST /api/test
Content-Type: application/json

{
  "host": "1.2.3.4",
  "port": "8080",
  "username": "",
  "password": "",
  "engine": "rod"
}
```

Response: Server-Sent Events stream with `log`, `result`, and `error` events.

## Project Structure

```
proxy-tester/
├── cmd/
│   └── main.go              # Entry point + embedded UI
├── internal/
│   ├── proxy/
│   │   ├── proxy.go          # Proxy config parser & validator
│   │   └── proxy_test.go     # Unit tests (20 cases)
│   ├── engine/
│   │   ├── engine.go         # Engine interface
│   │   ├── rod.go            # Rod (Chromium) adapter
│   │   ├── camoufox.go       # Camoufox stub
│   │   └── engine_test.go    # Credential masking tests
│   └── handler/
│       └── handler.go        # HTTP handler + SSE streaming
├── docs/
│   └── PRD.md                # Product Requirements Document
├── go.mod
├── go.sum
└── README.md
```

## Testing

```bash
# Run all tests
go test ./... -v

# Run proxy parser tests only
go test ./internal/proxy/ -v

# Run engine tests only
go test ./internal/engine/ -v
```

## Troubleshooting

| Problem | Solution |
|---------|----------|
| `failed to launch browser` | Install Chromium: `apt install chromium-browser` |
| `port already in use` | Change port: `PORT=9000 ./proxy-tester` |
| `navigation failed` | Check proxy is reachable, verify host:port |
| `page load failed` | Proxy may be down or blocking HTTPS |
| Timeout after 30s | Proxy too slow or unreachable |

## Logging

Runtime logs are structured JSON to stdout:

```json
{"time":"2026-05-07T15:30:40Z","level":"INFO","msg":"Proxy Tester starting","addr":":8899"}
{"time":"2026-05-07T15:30:45Z","level":"INFO","msg":"Starting proxy test","host":"1.2.3.4","port":8080,"has_auth":false,"engine":"rod"}
```

## Architecture

```
Web UI (HTML/Tailwind/JS)
    ↓ POST /api/test
HTTP Handler (validation + dispatch)
    ↓
Engine Adapter (Rod/Camoufox)
    ↓
IP Check Service (httpbin.org)
```

## License

MIT

---

Built with ❤️ by enowX AI
