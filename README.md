# 🔌 Proxy Tester

A web-based proxy testing tool that verifies proxy connectivity using real browser engines (Chromium via [rod](https://github.com/nicedoc/rod)). Features live SSE log streaming and a clean dark-mode UI.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green)

## ✨ Features

- **Browser-based testing** — Uses real Chromium to verify proxy works end-to-end
- **Live log streaming** — Server-Sent Events (SSE) for real-time test progress
- **IP verification** — Confirms proxy IP via httpbin.org
- **Auth support** — Optional username/password proxy authentication
- **Engine adapter pattern** — Extensible for future engines (Camoufox planned)
- **Credential masking** — Proxy credentials are masked in all logs
- **Dark mode UI** — Clean, responsive interface with Tailwind CSS

## 📁 Project Structure

```
proxy-tester/
├── cmd/
│   └── main.go              # Entry point, HTTP server, embedded UI
├── internal/
│   ├── engine/
│   │   ├── engine.go         # Engine interface + Result type
│   │   ├── rod.go            # Rod (Chromium) engine implementation
│   │   ├── camoufox.go       # Camoufox stub (future)
│   │   └── engine_test.go    # Engine unit tests
│   ├── handler/
│   │   └── handler.go        # HTTP handlers (SSE streaming)
│   ├── logger/
│   │   └── logger.go         # Structured logger
│   └── proxy/
│       ├── proxy.go          # Proxy config parser & validator
│       └── proxy_test.go     # Parser unit tests
├── go.mod
├── go.sum
└── README.md
```

## 🚀 Quick Start

### Prerequisites

- **Go 1.22+**
- **Chromium** (or Google Chrome) installed on the system

```bash
# Ubuntu/Debian
sudo apt install -y chromium-browser

# macOS
brew install --cask chromium
```

### Install & Run

```bash
# Clone
git clone https://github.com/ArfanZaky/proxy-tester.git
cd proxy-tester

# Build
go build -o proxy-tester ./cmd/

# Run (default port 8899)
./proxy-tester

# Or with custom port
PORT=9090 ./proxy-tester
```

Open `http://localhost:8899` in your browser.

### Production Deploy

```bash
# Build optimized binary
CGO_ENABLED=0 go build -ldflags="-s -w" -o proxy-tester ./cmd/

# Run as background service
PORT=8899 nohup ./proxy-tester > /var/log/proxy-tester.log 2>&1 &

# Or with systemd (see Runbook below)
```

## ⚙️ Configuration

| Env Variable | Default | Description |
|---|---|---|
| `PORT` | `8899` | HTTP server listen port |

## 🔧 API

### `POST /api/test`

Test a proxy connection. Returns SSE stream.

**Request body:**
```json
{
  "host": "1.2.3.4",
  "port": "8080",
  "username": "user",
  "password": "pass",
  "engine": "rod"
}
```

**SSE Events:**
- `event: log` — Real-time log entries `{"time":"...","level":"info","msg":"..."}`
- `event: result` — Final result `{"success":true,"proxy_ip":"...","latency_ms":1234,"engine":"rod"}`
- `event: error` — Error `{"error":"..."}`

### `GET /api/health`

Health check endpoint.

```json
{"status": "ok"}
```

## 🔍 Troubleshooting

| Problem | Solution |
|---|---|
| `failed to launch browser` | Install Chromium: `apt install chromium-browser` |
| `no sandbox` error | Run with `--no-sandbox` flag (already set in code) |
| Port already in use | Change port: `PORT=9090 ./proxy-tester` |
| Proxy timeout | Check proxy is reachable from server; default timeout is 30s |
| Empty IP response | Proxy may block httpbin.org; check proxy whitelist |
| SSE not streaming | Ensure no reverse proxy is buffering (set `X-Accel-Buffering: no`) |

## 📋 Runbook

### Systemd Service (Production)

```ini
# /etc/systemd/system/proxy-tester.service
[Unit]
Description=Proxy Tester
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/proxy-tester
ExecStart=/opt/proxy-tester/proxy-tester
Environment=PORT=8899
Restart=on-failure
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now proxy-tester
sudo journalctl -u proxy-tester -f  # View logs
```

### Log Format

Runtime logs are structured JSON (slog):
```json
{"time":"2025-05-07T15:30:00Z","level":"INFO","msg":"Starting proxy test","host":"1.2.3.4","port":8080,"has_auth":false,"engine":"rod"}
```

### Error Format

User-facing errors follow this pattern:
```json
{"error": "Invalid proxy config: host is required"}
{"error": "failed to launch browser: exec: \"chromium-browser\": executable file not found"}
{"error": "navigation failed (proxy may be unreachable): context deadline exceeded"}
```

## 📝 License

MIT
