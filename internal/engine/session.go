package engine

import (
	"fmt"
	"os/exec"
	"sync"
	"time"
)

// Session represents a running proxied browser session.
type Session struct {
	ID        string    `json:"id"`
	ProxyAddr string    `json:"proxy_addr"`
	VNCPort   int       `json:"vnc_port"`
	WSPort    int       `json:"ws_port"`
	Display   int       `json:"display"`
	CreatedAt time.Time `json:"created_at"`
	Status    string    `json:"status"`

	xvfbCmd       *exec.Cmd
	chromiumCmd    *exec.Cmd
	vncCmd        *exec.Cmd
	websockifyCmd *exec.Cmd
}

// SessionManager manages browser sessions.
type SessionManager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	baseVNC  int // base VNC port
	baseWS   int // base websockify port
	baseDisp int // base display number
	counter  int
}

// NewSessionManager creates a new session manager.
func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
		baseVNC:  5900,
		baseWS:   6080,
		baseDisp: 50,
		counter:  0,
	}
}

// Launch starts a new proxied browser session and returns it.
func (sm *SessionManager) Launch(proxyURL, proxyAddr string) (*Session, error) {
	sm.mu.Lock()
	sm.counter++
	idx := sm.counter
	sm.mu.Unlock()

	id := fmt.Sprintf("session-%d-%d", time.Now().Unix(), idx)
	display := sm.baseDisp + idx
	vncPort := sm.baseVNC + idx
	wsPort := sm.baseWS + idx
	displayStr := fmt.Sprintf(":%d", display)

	sess := &Session{
		ID:        id,
		ProxyAddr: proxyAddr,
		VNCPort:   vncPort,
		WSPort:    wsPort,
		Display:   display,
		CreatedAt: time.Now(),
		Status:    "starting",
	}

	// 1. Start Xvfb
	xvfb := exec.Command("Xvfb", displayStr, "-screen", "0", "1280x800x24", "-ac")
	if err := xvfb.Start(); err != nil {
		return nil, fmt.Errorf("failed to start Xvfb: %w", err)
	}
	sess.xvfbCmd = xvfb

	// Wait for Xvfb to be ready
	time.Sleep(500 * time.Millisecond)

	// 2. Start Chromium with proxy (normal mode with URL bar editable)
	chromium := exec.Command("chromium-browser",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--start-maximized",
		fmt.Sprintf("--proxy-server=%s", proxyAddr),
		"--no-first-run",
		"--disable-default-apps",
		"--disable-sync",
		"--disable-translate",
		"--homepage=https://www.google.com",
		"https://www.google.com",
	)
	chromium.Env = append(chromium.Environ(), fmt.Sprintf("DISPLAY=%s", displayStr))
	if err := chromium.Start(); err != nil {
		_ = xvfb.Process.Kill()
		return nil, fmt.Errorf("failed to start Chromium: %w", err)
	}
	sess.chromiumCmd = chromium

	// Wait for Chromium to render
	time.Sleep(1 * time.Second)

	// 3. Start x11vnc
	vnc := exec.Command("x11vnc",
		"-display", displayStr,
		"-rfbport", fmt.Sprintf("%d", vncPort),
		"-nopw",
		"-forever",
		"-shared",
		"-noxdamage",
		"-cursor", "arrow",
		"-ncache", "10",
	)
	if err := vnc.Start(); err != nil {
		_ = chromium.Process.Kill()
		_ = xvfb.Process.Kill()
		return nil, fmt.Errorf("failed to start x11vnc: %w", err)
	}
	sess.vncCmd = vnc

	time.Sleep(500 * time.Millisecond)

	// 4. Start websockify (bridges WebSocket to VNC)
	websockify := exec.Command("websockify",
		"--web", "/usr/share/novnc",
		fmt.Sprintf("%d", wsPort),
		fmt.Sprintf("localhost:%d", vncPort),
	)
	if err := websockify.Start(); err != nil {
		_ = vnc.Process.Kill()
		_ = chromium.Process.Kill()
		_ = xvfb.Process.Kill()
		return nil, fmt.Errorf("failed to start websockify: %w", err)
	}
	sess.websockifyCmd = websockify

	sess.Status = "running"

	sm.mu.Lock()
	sm.sessions[id] = sess
	sm.mu.Unlock()

	// Auto-cleanup after 30 minutes
	go func() {
		time.Sleep(30 * time.Minute)
		sm.Stop(id)
	}()

	return sess, nil
}

// Stop kills all processes for a session.
func (sm *SessionManager) Stop(id string) error {
	sm.mu.Lock()
	sess, ok := sm.sessions[id]
	if !ok {
		sm.mu.Unlock()
		return fmt.Errorf("session not found: %s", id)
	}
	delete(sm.sessions, id)
	sm.mu.Unlock()

	sess.Status = "stopped"

	// Kill in reverse order and reap zombie processes
	for _, cmd := range []*exec.Cmd{sess.websockifyCmd, sess.vncCmd, sess.chromiumCmd, sess.xvfbCmd} {
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait() // reap zombie
		}
	}

	return nil
}

// Get returns a session by ID.
func (sm *SessionManager) Get(id string) (*Session, bool) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	s, ok := sm.sessions[id]
	return s, ok
}

// List returns all active sessions.
func (sm *SessionManager) List() []*Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	out := make([]*Session, 0, len(sm.sessions))
	for _, s := range sm.sessions {
		out = append(out, s)
	}
	return out
}

// StopAll kills all sessions.
func (sm *SessionManager) StopAll() {
	sm.mu.Lock()
	ids := make([]string, 0, len(sm.sessions))
	for id := range sm.sessions {
		ids = append(ids, id)
	}
	sm.mu.Unlock()

	for _, id := range ids {
		sm.Stop(id)
	}
}
