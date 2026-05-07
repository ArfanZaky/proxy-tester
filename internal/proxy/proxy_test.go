package proxy

import (
	"testing"
)

func TestParse_Valid(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		port     string
		user     string
		pass     string
		wantHost string
		wantPort int
		wantAuth bool
	}{
		{"ip-no-auth", "1.2.3.4", "8080", "", "", "1.2.3.4", 8080, false},
		{"hostname-no-auth", "proxy.example.com", "3128", "", "", "proxy.example.com", 3128, false},
		{"ip-with-auth", "10.0.0.1", "1080", "user", "pass", "10.0.0.1", 1080, true},
		{"port-1", "1.2.3.4", "1", "", "", "1.2.3.4", 1, false},
		{"port-65535", "1.2.3.4", "65535", "", "", "1.2.3.4", 65535, false},
		{"whitespace", "  1.2.3.4  ", "  8080  ", "  user  ", "  pass  ", "1.2.3.4", 8080, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Parse(tt.host, tt.port, tt.user, tt.pass)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.Host != tt.wantHost {
				t.Errorf("host = %q, want %q", cfg.Host, tt.wantHost)
			}
			if cfg.Port != tt.wantPort {
				t.Errorf("port = %d, want %d", cfg.Port, tt.wantPort)
			}
			if cfg.HasAuth() != tt.wantAuth {
				t.Errorf("hasAuth = %v, want %v", cfg.HasAuth(), tt.wantAuth)
			}
		})
	}
}

func TestParse_Invalid(t *testing.T) {
	tests := []struct {
		name string
		host string
		port string
		user string
		pass string
	}{
		{"empty-host", "", "8080", "", ""},
		{"invalid-host", "not valid!", "8080", "", ""},
		{"empty-port", "1.2.3.4", "", "", ""},
		{"non-numeric-port", "1.2.3.4", "abc", "", ""},
		{"port-zero", "1.2.3.4", "0", "", ""},
		{"port-too-high", "1.2.3.4", "70000", "", ""},
		{"user-no-pass", "1.2.3.4", "8080", "user", ""},
		{"pass-no-user", "1.2.3.4", "8080", "", "pass"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.host, tt.port, tt.user, tt.pass)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestParseString_Valid(t *testing.T) {
	tests := []struct {
		input    string
		wantHost string
		wantPort int
		wantAuth bool
	}{
		{"1.2.3.4:8080", "1.2.3.4", 8080, false},
		{"proxy.example.com:3128", "proxy.example.com", 3128, false},
		{"1.2.3.4:8080:user:pass", "1.2.3.4", 8080, true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			cfg, err := ParseString(tt.input)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.Host != tt.wantHost {
				t.Errorf("host = %q, want %q", cfg.Host, tt.wantHost)
			}
			if cfg.Port != tt.wantPort {
				t.Errorf("port = %d, want %d", cfg.Port, tt.wantPort)
			}
			if cfg.HasAuth() != tt.wantAuth {
				t.Errorf("hasAuth = %v, want %v", cfg.HasAuth(), tt.wantAuth)
			}
		})
	}
}

func TestParseString_Invalid(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"single-part", "1.2.3.4"},
		{"three-parts", "1.2.3.4:8080:user"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseString(tt.input)
			if err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}

func TestConfig_URL(t *testing.T) {
	cfg := &Config{Host: "1.2.3.4", Port: 8080}
	if got := cfg.URL(); got != "http://1.2.3.4:8080" {
		t.Errorf("URL() = %q, want %q", got, "http://1.2.3.4:8080")
	}

	cfgAuth := &Config{Host: "1.2.3.4", Port: 8080, Username: "u", Password: "p"}
	if got := cfgAuth.URL(); got != "http://u:p@1.2.3.4:8080" {
		t.Errorf("URL() = %q, want %q", got, "http://u:p@1.2.3.4:8080")
	}
}

func TestConfig_Address(t *testing.T) {
	cfg := &Config{Host: "1.2.3.4", Port: 8080}
	if got := cfg.Address(); got != "1.2.3.4:8080" {
		t.Errorf("Address() = %q, want %q", got, "1.2.3.4:8080")
	}
}
