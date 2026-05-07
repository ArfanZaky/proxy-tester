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
	engines    map[string]engine.Engine
	sessionMgr *engine.SessionManager
	timeout    time.Duration
	logger     *slog.Logger
	publicIP   string
}

// New creates a new Handler.
func New(logger *slog.Logger, publicIP string) *Handler {
	return &Handler{
		engines: map[string]engine.Engine{
			"rod":      engine.NewRod(),
			"camoufox": engine.NewCamoufox(),
		},
		sessionMgr: engine.NewSessionManager(),
		timeout:    30 * time.Second,
		logger:     logger,
		publicIP:   publicIP,
	}
}

// RegisterRoutes sets up HTTP routes.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/test", h.handleTest)
	mux.HandleFunc("POST /api/launch", h.handleLaunch)
	mux.HandleFunc("POST /api/stop", h.handleStop)
	mux.HandleFunc("GET /api/sessions", h.handleSessions)
	mux.HandleFunc("GET /api/health", h.handleHealth)
}

// Shutdown cleans up all sessions.
func (h *Handler) Shutdown() {
	h.sessionMgr.StopAll()
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// handleLaunch starts a proxied browser session and returns noVNC URL.
func (h *Handler) handleLaunch(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
	var req TestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	cfg, err := proxy.Parse(req.Host, req.Port, req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid proxy config: "+err.Error())
		return
	}

	h.logger.Info("Launching browser session",
		"host", cfg.Host,
		"port", cfg.Port,
		"has_auth", cfg.HasAuth(),
	)

	sess, err := h.sessionMgr.Launch(cfg.URL(), cfg.Address())
	if err != nil {
		h.logger.Error("Failed to launch session", "error", err)
		writeError(w, http.StatusInternalServerError, "Failed to launch browser: "+err.Error())
		return
	}

	// Build noVNC URL
	host := h.publicIP
	if host == "" {
		host = "localhost"
	}
	novncURL := fmt.Sprintf("http://%s:%d/vnc.html?autoconnect=true&resize=scale", host, sess.WSPort)

	h.logger.Info("Browser session launched",
		"session_id", sess.ID,
		"novnc_url", novncURL,
		"ws_port", sess.WSPort,
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"session_id": sess.ID,
		"novnc_url":  novncURL,
		"ws_port":    sess.WSPort,
		"status":     sess.Status,
	})
}

// handleStop stops a browser session.
func (h *Handler) handleStop(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
	var req struct {
		SessionID string `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := h.sessionMgr.Stop(req.SessionID); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	h.logger.Info("Session stopped", "session_id", req.SessionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "stopped"})
}

// handleSessions lists active sessions.
func (h *Handler) handleSessions(w http.ResponseWriter, r *http.Request) {
	sessions := h.sessionMgr.List()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

// handleTest runs a quick proxy test (SSE streaming).
func (h *Handler) handleTest(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit
	var req TestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body: "+err.Error())
		return
	}

	cfg, err := proxy.Parse(req.Host, req.Port, req.Username, req.Password)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid proxy config: "+err.Error())
		return
	}

	if req.Engine == "" {
		req.Engine = "rod"
	}
	eng, ok := h.engines[req.Engine]
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Unknown engine: %q", req.Engine))
		return
	}

	h.logger.Info("Starting proxy test",
		"host", cfg.Host,
		"port", cfg.Port,
		"has_auth", cfg.HasAuth(),
		"engine", req.Engine,
	)

	// SSE streaming
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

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

	ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
	defer cancel()

	proxyInfo := engine.ProxyInfo{
		HostPort: cfg.Address(),
		URL:      cfg.URL(),
		Username: cfg.Username,
		Password: cfg.Password,
		HasAuth:  cfg.HasAuth(),
	}
	result, err := eng.Test(ctx, proxyInfo, logFn)
	if err != nil {
		errData, _ := json.Marshal(map[string]string{"error": err.Error()})
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", errData)
		flusher.Flush()
		return
	}

	resultData, _ := json.Marshal(result)
	fmt.Fprintf(w, "event: result\ndata: %s\n\n", resultData)
	flusher.Flush()
}

func writeError(w http.ResponseWriter, code int, msg string) {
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
