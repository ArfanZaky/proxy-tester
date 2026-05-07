package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"proxy-tester/internal/handler"
)

func main() {
	// Config
	port := os.Getenv("PORT")
	if port == "" {
		port = "8899"
	}

	// Logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	// Routes
	mux := http.NewServeMux()

	// API handler
	h := handler.New(logger)
	h.RegisterRoutes(mux)

	// Static UI
	mux.HandleFunc("GET /", serveUI)

	// Start
	addr := fmt.Sprintf(":%s", port)
	logger.Info("Proxy Tester starting", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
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
</style>
</head>
<body class="bg-gray-950 text-gray-100 min-h-screen">
<div class="max-w-2xl mx-auto py-10 px-4">
  <h1 class="text-3xl font-bold text-center mb-2">🔍 Proxy Tester</h1>
  <p class="text-gray-400 text-center mb-8">Test your proxy with a real browser engine</p>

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
    <div class="grid grid-cols-2 gap-4 mb-6">
      <div>
        <label class="block text-sm font-medium text-gray-400 mb-1">Engine</label>
        <select id="engine" class="w-full bg-gray-800 border border-gray-700 rounded-lg px-3 py-2 text-white focus:ring-2 focus:ring-blue-500 focus:border-transparent outline-none">
          <option value="rod">Rod (Chromium)</option>
          <option value="camoufox">Camoufox (coming soon)</option>
        </select>
      </div>
      <div class="flex items-end">
        <button id="test-btn" onclick="runTest()" class="w-full bg-blue-600 hover:bg-blue-700 text-white font-semibold py-2 px-4 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed">
          🚀 Test Proxy
        </button>
      </div>
    </div>

    <!-- Result Banner -->
    <div id="result-banner" class="hidden mb-4 p-4 rounded-lg text-center font-semibold"></div>

    <!-- Log Panel -->
    <div>
      <div class="flex justify-between items-center mb-2">
        <label class="text-sm font-medium text-gray-400">Live Logs</label>
        <button onclick="clearLogs()" class="text-xs text-gray-500 hover:text-gray-300 transition-colors">Clear</button>
      </div>
      <div id="log-panel" class="bg-gray-950 border border-gray-800 rounded-lg p-3 h-64 overflow-y-auto font-mono text-xs space-y-1">
        <div class="text-gray-600">Waiting for test...</div>
      </div>
    </div>
  </div>

  <p class="text-gray-600 text-center text-xs mt-6">Proxy Tester v1.0 — enowX AI</p>
</div>

<script>
function runTest() {
  const btn = document.getElementById('test-btn');
  const logPanel = document.getElementById('log-panel');
  const banner = document.getElementById('result-banner');

  const host = document.getElementById('host').value.trim();
  const port = document.getElementById('port').value.trim();
  const username = document.getElementById('username').value.trim();
  const password = document.getElementById('password').value.trim();
  const engine = document.getElementById('engine').value;

  if (!host || !port) {
    alert('Host and Port are required');
    return;
  }

  // Reset UI
  btn.disabled = true;
  btn.textContent = '⏳ Testing...';
  banner.className = 'hidden mb-4 p-4 rounded-lg text-center font-semibold';
  logPanel.innerHTML = '';

  const body = JSON.stringify({ host, port, username, password, engine });

  fetch('/api/test', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body })
    .then(response => {
      const reader = response.body.getReader();
      const decoder = new TextDecoder();
      let buffer = '';

      function read() {
        reader.read().then(({ done, value }) => {
          if (done) {
            btn.disabled = false;
            btn.textContent = '🚀 Test Proxy';
            return;
          }
          buffer += decoder.decode(value, { stream: true });
          const lines = buffer.split('\n');
          buffer = lines.pop();

          let eventType = '';
          for (const line of lines) {
            if (line.startsWith('event: ')) {
              eventType = line.slice(7).trim();
            } else if (line.startsWith('data: ')) {
              const data = JSON.parse(line.slice(6));
              if (eventType === 'log') {
                addLog(data.level, data.msg);
              } else if (eventType === 'result') {
                showResult(data);
              } else if (eventType === 'error') {
                showError(data.error);
              }
            }
          }
          read();
        });
      }
      read();
    })
    .catch(err => {
      showError(err.message);
      btn.disabled = false;
      btn.textContent = '🚀 Test Proxy';
    });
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

function showResult(data) {
  const banner = document.getElementById('result-banner');
  const btn = document.getElementById('test-btn');
  if (data.success) {
    banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-green-900/50 border border-green-700 text-green-300';
    banner.innerHTML = '✅ Proxy Working! IP: <span class="font-mono">' + escapeHtml(data.proxy_ip) + '</span> — Latency: ' + data.latency_ms + 'ms';
  } else {
    banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-red-900/50 border border-red-700 text-red-300';
    banner.innerHTML = '❌ Proxy Failed: ' + escapeHtml(data.error || 'Unknown error');
  }
  btn.disabled = false;
  btn.textContent = '🚀 Test Proxy';
}

function showError(msg) {
  const banner = document.getElementById('result-banner');
  banner.className = 'mb-4 p-4 rounded-lg text-center font-semibold bg-red-900/50 border border-red-700 text-red-300';
  banner.innerHTML = '❌ Error: ' + escapeHtml(msg);
}

function clearLogs() {
  document.getElementById('log-panel').innerHTML = '<div class="text-gray-600">Waiting for test...</div>';
  document.getElementById('result-banner').className = 'hidden mb-4 p-4 rounded-lg text-center font-semibold';
}

function escapeHtml(s) {
  const d = document.createElement('div');
  d.textContent = s;
  return d.innerHTML;
}
</script>
</body>
</html>`
