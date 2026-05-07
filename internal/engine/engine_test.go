package engine

import (
	"testing"
)

func TestMaskProxyURL(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"http://1.2.3.4:8080", "http://1.2.3.4:8080"},
		{"http://user:pass@1.2.3.4:8080", "http://***:***@1.2.3.4:8080"},
		{"http://user:p@ss:w0rd@host.com:3128", "http://***:***@host.com:3128"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := maskProxyURL(tt.input)
			if got != tt.want {
				t.Errorf("maskProxyURL(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
