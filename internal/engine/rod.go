package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
)

// RodEngine implements Engine using rod (Chromium).
type RodEngine struct{}

func NewRod() *RodEngine { return &RodEngine{} }

func (r *RodEngine) Name() string { return "rod" }

func (r *RodEngine) Test(ctx context.Context, proxyInfo ProxyInfo, logFn LogFunc) (*Result, error) {
	result := &Result{Engine: "rod"}

	logFn("info", "Initializing Chromium via rod...")

	// Find Chromium binary
	path, found := launcher.LookPath()
	if !found {
		path = "/usr/bin/chromium-browser"
	}
	logFn("info", fmt.Sprintf("Using browser: %s", path))

	// Launch with proxy — only pass host:port, NOT credentials in cmdline
	u, err := launcher.New().
		Bin(path).
		Set("proxy-server", fmt.Sprintf("http://%s", proxyInfo.HostPort)).
		Set("no-sandbox", "").
		Set("disable-gpu", "").
		Set("disable-dev-shm-usage", "").
		Headless(true).
		Launch()
	if err != nil {
		result.Error = fmt.Sprintf("failed to launch browser: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	logFn("info", fmt.Sprintf("Browser launched, proxy: %s", proxyInfo.HostPort))

	browser := rod.New().ControlURL(u)
	if err := browser.Connect(); err != nil {
		result.Error = fmt.Sprintf("failed to connect to browser: %v", err)
		logFn("error", result.Error)
		return result, nil
	}
	defer func() {
		logFn("info", "Closing browser...")
		_ = browser.Close()
	}()

	// Handle proxy authentication via CDP if credentials are provided
	if proxyInfo.HasAuth {
		logFn("info", fmt.Sprintf("Setting up proxy auth for user %q", proxyInfo.Username))
		go browser.MustHandleAuth(proxyInfo.Username, proxyInfo.Password)()
	}

	// Navigate to IP check service
	ipCheckURL := "https://httpbin.org/ip"
	logFn("info", fmt.Sprintf("Navigating to %s ...", ipCheckURL))

	start := time.Now()

	page, err := browser.Page(proto.TargetCreateTarget{})
	if err != nil {
		result.Error = fmt.Sprintf("failed to create page: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	// Set timeout from context or default 30s
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(30 * time.Second)
	}
	page = page.Timeout(time.Until(deadline))

	err = page.Navigate(ipCheckURL)
	if err != nil {
		result.Error = fmt.Sprintf("navigation failed: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	err = page.WaitLoad()
	if err != nil {
		result.Error = fmt.Sprintf("page load failed: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	latency := time.Since(start)
	logFn("info", fmt.Sprintf("Page loaded in %dms", latency.Milliseconds()))

	// Extract body text
	body, err := page.Element("body")
	if err != nil {
		result.Error = fmt.Sprintf("failed to get body: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	text, err := body.Text()
	if err != nil {
		result.Error = fmt.Sprintf("failed to read body text: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	logFn("debug", fmt.Sprintf("Response body: %s", strings.TrimSpace(text)))

	// Parse IP from httpbin response {"origin": "1.2.3.4"}
	var resp struct {
		Origin string `json:"origin"`
	}
	if err := json.Unmarshal([]byte(text), &resp); err != nil {
		// Try alternative: ipinfo.io
		logFn("warn", "httpbin parse failed, trying ipinfo.io fallback...")
		result.Error = fmt.Sprintf("failed to parse IP response: %v", err)
		logFn("error", result.Error)
		return result, nil
	}

	result.Success = true
	result.ProxyIP = resp.Origin
	result.LatencyMs = latency.Milliseconds()

	logFn("info", fmt.Sprintf("✅ Proxy working! Detected IP: %s (latency: %dms)", resp.Origin, latency.Milliseconds()))

	return result, nil
}

// maskProxyURL masks credentials in proxy URL for logging.
func maskProxyURL(u string) string {
	// http://user:pass@host:port -> http://***:***@host:port
	if idx := strings.Index(u, "://"); idx >= 0 {
		rest := u[idx+3:]
		if atIdx := strings.LastIndex(rest, "@"); atIdx >= 0 {
			return u[:idx+3] + "***:***@" + rest[atIdx+1:]
		}
	}
	return u
}
