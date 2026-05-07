package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"proxy-tester/internal/handler"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8899"
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	publicIP := os.Getenv("PUBLIC_IP")
	if publicIP == "" {
		logger.Warn("PUBLIC_IP not set, noVNC URLs will use localhost")
	}

	mux := http.NewServeMux()

	h := handler.New(logger, publicIP)
	h.RegisterRoutes(mux)

	// Serve UI
	mux.HandleFunc("GET /", serveUI)

	addr := fmt.Sprintf("0.0.0.0:%s", port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second, // long for SSE streams
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		logger.Info("Shutting down...")
		h.Shutdown()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("Shutdown error", "error", err)
		}
	}()

	logger.Info("Proxy Tester starting", "addr", addr, "public_ip", publicIP)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("Server failed", "error", err)
		os.Exit(1)
	}
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, uiHTML)
}

const uiHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Proxy Tester</title>
<script src="https://cdn.tailwindcss.com"></script>
<style>
  .log-entry { animation: fadeIn 0.2s ease-in; }
  @keyframes fadeIn { from { opacity: 0; transform: translateY(-4px); } to { opacity: 1; transform: translateY(0); } }
  #log-panel::-webkit-scrollbar { width: 6px; }
  #log-panel::-webkit-scrollbar-thumb { background: #4b5563; border-radius: 3px; }
  .pulse { animation: pulse 2s infinite; }
  @keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.5; } }
</style>
</head>
<body class="bg-gray-950 text-gray-100 min-h-screen">
<div class="max-w-2xl mx-auto py-10 px-4">
  <h1 class="text-3xl font-bold text-center mb-2">🔌 Proxy Tester</h1>
  <p class="text-gray-400 text-center mb-8">Test & browse with your proxy using a real browser</p>

  <div class="bg-gray-900 rounded-xl p-6 shadow-lg border border-gray-800">
    <div class="grid grid-cols-2 gap-4 mb-4">
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Host</label>
        <input id="host" type="text" placeholder="1.2.3.4" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Port</label>
        <input id="port" type="text" placeholder="8080" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
      </div>
    </div>
    <div class="grid grid-cols-2 gap-4 mb-4">
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Username <span class="text-gray-600">(optional)</span></label>
        <input id="username" type="text" placeholder="user" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
      </div>
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Password <span class="text-gray-600">(optional)</span></label>
        <input id="password" type="password" placeholder="••••••" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
      </div>
    </div>
    <div class="grid grid-cols-2 gap-4 mb-4">
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Engine</label>
        <select id="engine" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
          <option value="rod">Rod (Chromium)</option>
          <option value="camoufox">Camoufox (coming soon)</option>
        </select>
      </div>
    </div>

    <!-- Action Buttons -->
    <div class="grid grid-cols-2 gap-3 mb-6">
      <button id="test-btn" onclick="runTest()" class="bg-blue-600 hover:bg-blue-700 text-white font-semibold py-2.5 px-4 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed">
        🧪 Quick Test
      </button>
      <button id="launch-btn" onclick="launchBrowser()" class="bg-green-600 hover:bg-green-700 text-white font-semibold py-2.5 px-4 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed">
        🌐 Open Browser
      </button>
    </div>

    <!-- Result Banner -->
    <div id="result-banner" class="hidden mb-4 p-4 rounded-lg text-center font-semibold"></div>

    <!-- Active Session Banner -->
    <div id="session-banner" class="hidden mb-4 p-4 rounded-xl bg-green-900/30 border border-green-700">
      <div class="flex items-center justify-between mb-2">
        <div class="flex items-center gap-2">
          <span class="w-2.5 h-2.5 bg-green-400 rounded-full pulse"></span>
          <span class="text-green-300 font-semibold">Browser Session Active</span>
        </div>
        <button onclick="stopSession()" class="text-red-400 hover:text-red-300 text-sm font-medium px-3 py-1 rounded border border-red-700 hover:bg-red-900/30 transition-colors">
          ✕ Stop
        </button>
      </div>
      <p class="text-gray-400 text-sm mb-2">Proxy: <span id="session-proxy" class="text-white font-mono"></span></p>
      <a id="session-link" href="#" target="_blank" class="inline-block bg-green-600 hover:bg-green-700 text-white font-semibold py-2 px-6 rounded-lg transition-colors text-sm">
        🖥️ Open Browser Window →
      </a>
    </div>

    <!-- Log Panel -->
    <div>
      <div class="flex justify-between items-center mb-2">
        <label class="text-sm font-medium text-gray-400">Live Logs</label>
        <button onclick="clearLogs()" class="text-xs text-gray-500 hover:text-gray-300 transition-colors">Clear</button>
      </div>
      <div id="log-panel" class="bg-gray-950 border border-gray-800 rounded-lg p-3 h-64 overflow-y-auto font-mono text-xs space-y-1">
        <div class="text-gray-600">Waiting for action...</div>
      </div>
    </div>
  </div>

  <p class="text-gray-600 text-center text-xs mt-6">Proxy Tester v2.0 — enowX AI</p>
</div>

<script>
let currentSessionId = null;

function getFields() {
  return {
    host: document.getElementById('host').value.trim(),
    port: document.getElementById('port').value.trim(),
    username: document.getElementById('username').value.trim(),
    password: document.getElementById('password').value.trim(),
    engine: document.getElementById('engine').value,
  };
}

function addLog(level, msg) {
  const panel = document.getElementById('log-panel');
  const colors = { info: 'text-blue-400', warn: 'text-yellow-400', error: 'text-red-400', debug: 'text-gray-500' };
  const color = colors[level] || 'text-gray-400';
  const time = new Date().toLocaleTimeString();
  const el = document.createElement('div');
  el.className = 'log-entry';
  el.innerHTML = '<span class="text-gray-600">' + time + '</span> <span class="' + color + ' font-semibold">[' + level.toUpperCase() + ']</span> ' + escapeHtml(msg);
  panel.appendChild(el);
  panel.scrollTop = panel.scrollHeight;
}

// Quick Test (SSE)
function runTest() {
  const btn = document.getElementById('test-btn');
  const banner = document.getElementById('result-banner');
  const fields = getFields();

  if (!fields.host || !fields.port) { alert('Host and Port are required'); return; }

  btn.disabled = true;
  btn.textContent = '⏳ Testing...';
  banner.className = 'hidden';
  document.getElementById('log-panel').innerHTML = '';

  fetch('/api/test', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(fields) })
    .then(response => {
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';
      function read() {
        reader.read().then(({ done, value }) => {
          if (done) { btn.disabled = false; btn.textContent = '🧪 Quick Test'; return; }
          buffer += decoder.decode(value, { stream: true });
          const lines = buffer.split('\n');
          buffer = lines.pop();
          let eventType = '';
          for (const line of lines) {
            if (line.startsWith('event: ')) eventType = line.slice(7).trim();
            else if (line.startsWith('data: ')) {
              const data = JSON.parse(line.slice(6));
              if (eventType === 'log') addLog(data.level, data.msg);
              else if (eventType === 'result') showTestResult(data);
              else if (eventType === 'error') showError(data.error);
            }
          }
          read();
        });
      }
      read();
    })
    .catch(err => { showError(err.message); btn.disabled = false; btn.textContent = '🧪 Quick Test'; });
}

function showTestResult(data) {
  const banner = document.getElementById('result-banner');
  if (data.success) {
    banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-green-900/50 border border-green-700 text-green-300';
    banner.innerHTML = '✅ Proxy Working! IP: <span class="font-mono">' + escapeHtml(data.proxy_ip) + '</span> — Latency: ' + data.latency_ms + 'ms';
  } else {
    banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-red-900/50 border border-red-700 text-red-300';
    banner.innerHTML = '❌ Proxy Failed: ' + escapeHtml(data.error || 'Unknown error');
  }
}

function showError(msg) {
  const banner = document.getElementById('result-banner');
  banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-red-900/50 border border-red-700 text-red-300';
  banner.innerHTML = '❌ Error: ' + escapeHtml(msg);
}

// Launch Browser Session
function launchBrowser() {
  const btn = document.getElementById('launch-btn');
  const fields = getFields();

  if (!fields.host || !fields.port) { alert('Host and Port are required'); return; }

  btn.disabled = true;
  btn.textContent = '⏳ Launching...';
  addLog('info', 'Launching proxied browser session...');

  fetch('/api/launch', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(fields) })
    .then(r => r.json())
    .then(data => {
      if (data.error) {
        addLog('error', data.error);
        showError(data.error);
        btn.disabled = false;
        btn.textContent = '🌐 Open Browser';
        return;
      }

      currentSessionId = data.session_id;
      addLog('info', '✅ Browser session started: ' + data.session_id);
      addLog('info', '🔗 noVNC URL: ' + data.novnc_url);

      // Show session banner
      const sessionBanner = document.getElementById('session-banner');
      sessionBanner.classList.remove('hidden');
      document.getElementById('session-proxy').textContent = fields.host + ':' + fields.port;
      document.getElementById('session-link').href = data.novnc_url;

      // Open in new window
      window.open(data.novnc_url, '_blank', 'width=1300,height=850,menubar=no,toolbar=no');

      btn.disabled = false;
      btn.textContent = '🌐 Open Browser';
    })
    .catch(err => {
      addLog('error', 'Launch failed: ' + err.message);
      showError(err.message);
      btn.disabled = false;
      btn.textContent = '🌐 Open Browser';
    });
}

// Stop Session
function stopSession() {
  if (!currentSessionId) return;

  addLog('info', 'Stopping session ' + currentSessionId + '...');

  fetch('/api/stop', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ session_id: currentSessionId }) })
    .then(r => r.json())
    .then(data => {
      addLog('info', '🛑 Session stopped');
      document.getElementById('session-banner').classList.add('hidden');
      currentSessionId = null;
    })
    .catch(err => addLog('error', 'Stop failed: ' + err.message));
}

function clearLogs() {
  document.getElementById('log-panel').innerHTML = '<div class="text-gray-600">Waiting for action...</div>';
  document.getElementById('result-banner').className = 'hidden';
}

function escapeHtml(s) {
  const d = document.createElement('div');
  d.textContent = s;
  return d.innerHTML;
}
</script>
</body>
</html>`
