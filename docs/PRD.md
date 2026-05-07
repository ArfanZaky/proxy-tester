# Proxy Tester — PRD & Technical Plan

## 1. Product Overview
Web-based tool to test HTTP/SOCKS proxy connectivity using real browser engines (rod/Chromium, camoufox planned). Users input proxy details, select engine, and get real-time results showing whether the proxy works and what IP it exposes.

## 2. Architecture

```
┌─────────────────────────────────────────────┐
│                  Web UI                      │
│  (host, port, user, pass, engine, test btn) │
│  + Real-time log panel (SSE)                │
└──────────────┬──────────────────────────────┘
               │ POST /api/test
               ▼
┌──────────────────────────────────────────────┐
│              HTTP Handler                     │
│  - Parse & validate input                    │
│  - Select engine adapter                     │
│  - Stream logs via SSE                       │
└──────────────┬───────────────────────────────┘
               │
    ┌──────────┴──────────┐
    ▼                     ▼
┌──────────┐      ┌────────────┐
│ Rod      │      │ Camoufox   │
│ Adapter  │      │ Adapter    │
│(Chromium)│      │ (planned)  │
└────┬─────┘      └────────────┘
     │
     ▼
┌──────────────────┐
│ IP Check Service │
│ (httpbin/ipinfo) │
└──────────────────┘
```

### Layers:
- **UI Layer**: Single-page HTML/JS, Tailwind CSS, SSE for live logs
- **Handler Layer**: Go net/http, input validation, engine dispatch
- **Engine Adapter**: Interface-based, rod (Chromium) implemented, camoufox stub
- **Validator**: Proxy config parser with auth support
- **Logger**: Structured JSON logger with SSE streaming

## 3. Module Contract

### Input (POST /api/test)
```json
{
  "host": "string (required, IP or hostname)",
  "port": "string (required, 1-65535)",
  "username": "string (optional)",
  "password": "string (optional)",
  "engine": "string (rod|camoufox)"
}
```

### Output (SSE stream)
```
event: log
data: {"time":"...","level":"info","msg":"Connecting to proxy..."}

event: result
data: {"success":true,"proxy_ip":"1.2.3.4","latency_ms":1234,"engine":"rod"}

event: error
data: {"error":"connection timeout after 30s"}
```

## 4. Milestones

### M1: Core Parser + Validator ✅
- Parse host:port with optional auth
- Validate IP/hostname, port range, auth completeness
- **AC**: Unit tests pass for valid/invalid/auth/no-auth cases

### M2: Rod Engine Adapter
- Launch Chromium via rod with proxy config
- Navigate to IP check endpoint
- Extract detected IP, measure latency
- **AC**: Returns correct proxy IP for known-good proxy

### M3: Web UI + SSE Streaming
- HTML form with all fields + engine dropdown
- Real-time log panel via SSE
- Test button triggers POST, streams results
- **AC**: User can test proxy and see live logs in browser

### M4: Error Handling + Logging
- Timeout (30s default), retry (1x), graceful browser cleanup
- Structured JSON logs, user-friendly error messages
- **AC**: Timeout/invalid/auth-fail all produce clear error messages

### M5: Testing + Review
- Unit tests: parser, validator
- Integration smoke test: rod + real proxy (or mock)
- Security review: no credential leaks in logs
- **AC**: All tests pass, no HIGH severity findings

### M6: Release + Deploy
- README with install/run/config/troubleshoot
- Deploy on server, accessible via public IP:port
- Push to GitHub
- **AC**: App accessible, README complete, repo public

## 5. Risk List

| # | Risk | Impact | Mitigation |
|---|------|--------|------------|
| 1 | Chromium not available on target | Blocker | Check at startup, clear error msg |
| 2 | Proxy auth leak in logs | Security | Mask credentials in all log output |
| 3 | Browser zombie processes | Resource | Defer browser.Close(), timeout kill |
| 4 | Camoufox binary not available | Feature gap | Stub adapter, clear "not implemented" |
| 5 | IP check service down | False negative | Fallback to multiple services |
| 6 | SSE connection drop | UX | Auto-reconnect in JS client |

## 6. Deliverable Checklist

- [ ] PRD document (this file)
- [ ] Proxy parser + validator with tests
- [ ] Rod engine adapter
- [ ] Web UI with SSE log streaming
- [ ] Error handling (timeout/retry/cleanup)
- [ ] Unit tests + integration smoke test
- [ ] Security review report
- [ ] README + deploy instructions
- [ ] Live deployment
- [ ] GitHub push
