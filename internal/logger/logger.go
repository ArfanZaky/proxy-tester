package logger

import (
	"fmt"
	"sync"
	"time"
)

// Entry represents a single log entry.
type Entry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

// Logger collects log entries for a test run.
type Logger struct {
	mu      sync.Mutex
	entries []Entry
}

// New creates a new Logger.
func New() *Logger {
	return &Logger{}
}

func (l *Logger) add(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, Entry{
		Time:    time.Now().Format("15:04:05.000"),
		Level:   level,
		Message: msg,
	})
}

// Info logs an info message.
func (l *Logger) Info(msg string, args ...interface{}) {
	l.add("INFO", fmt.Sprintf(msg, args...))
}

// Error logs an error message.
func (l *Logger) Error(msg string, args ...interface{}) {
	l.add("ERROR", fmt.Sprintf(msg, args...))
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.add("WARN", fmt.Sprintf(msg, args...))
}

// Entries returns all log entries.
func (l *Logger) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}
