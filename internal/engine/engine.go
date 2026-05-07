package engine

import "context"

// Result holds the outcome of a proxy test.
type Result struct {
	Success  bool   `json:"success"`
	ProxyIP  string `json:"proxy_ip,omitempty"`
	LatencyMs int64  `json:"latency_ms,omitempty"`
	Engine   string `json:"engine"`
	Error    string `json:"error,omitempty"`
}

// LogFunc is a callback for streaming log messages.
type LogFunc func(level, msg string)

// Engine defines the interface for browser-based proxy testing.
type Engine interface {
	// Name returns the engine identifier.
	Name() string
	// Test runs a proxy connectivity test and streams logs via logFn.
	Test(ctx context.Context, proxyURL string, logFn LogFunc) (*Result, error)
}
