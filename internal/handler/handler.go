package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"proxy-tester/internal/engine"
	"proxy-tester/internal/proxy"
)

// TestRequest is the JSON body for POST /api/test.
type TestRequest struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Engine   string `json:"engine"`
}

// Handler holds HTTP handlers for the proxy tester.
type Handler struct {
	engines map[string]engine.Engine
	timeout time.Duration
	logger  *slog.Logger
}

// New creates a new Handler.
func New(logger *slog.Logger) *Handler {
	return &Handler{
		engines: map[string]engine.Engine{
			"rod":      engine.NewRod(),
			"camoufox": engine.NewCamoufox(),
		},
		timeout: 30 * time.Second,
		logger:  logger,
	}
}

// RegisterRoutes sets up HTTP routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/test", h.handleTest)
	mux.HandleFunc("GET /api/health", h.handleHealth)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) handleTest(w http.ResponseWriter, r *http.Request) {
	// Parse request
	var req TestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	// Validate proxy config
	cfg, err := proxy.Parse(req.Host, req.Port, req.Username, req.Password)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Invalid proxy config: "+err.Error())
		return
	}

	// Select engine
	if req.Engine == "" {
		req.Engine = "rod"
	}
	eng, ok := h.engines[req.Engine]
	if !ok {
		h.writeError(w, http.StatusBadRequest, fmt.Sprintf("Unknown engine: %q (available: rod, camoufox)", req.Engine))
		return
	}

	h.logger.Info("Starting proxy test",
		"host", cfg.Host,
		"port", cfg.Port,
		"has_auth", cfg.HasAuth(),
		"engine", req.Engine,
	)

	// Set up SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		h.writeError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

	// Log callback streams SSE events
	logFn := func(level, msg string) {
		h.logger.Log(r.Context(), slogLevel(level), msg, "engine", req.Engine)
		data, _ := json.Marshal(map[string]string{
			"time":  time.Now().UTC().Format(time.RFC3339),
			"level": level,
			"msg":   msg,
		})
		fmt.Fprintf(w, "event: log\ndata: %s\n\n", data)
		flusher.Flush()
	}

	// Run test with timeout
	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	result, err := eng.Test(ctx, cfg.URL(), logFn)
	if err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", errData)
		flusher.Flush()
		return
	}

	// Send result
	resultData, _ := json.Marshal(result)
	fmt.Fprintf(w, "event: result\ndata: %s\n\n", resultData)
	flusher.Flush()

	h.logger.Info("Proxy test completed",
		"success", result.Success,
		"proxy_ip", result.ProxyIP,
		"latency_ms", result.LatencyMs,
		"engine", result.Engine,
	)
}

func (h *Handler) writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func slogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
