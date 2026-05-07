package proxy

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Config holds parsed proxy configuration.
type Config struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

// HasAuth returns true if credentials are set.
func (c *Config) HasAuth() bool {
	return c.Username != "" && c.Password != ""
}

// URL returns the proxy URL string with properly encoded credentials.
func (c *Config) URL() string {
	u := &url.URL{
		Scheme: "http",
		Host:   c.Address(),
	}
	if c.HasAuth() {
		u.User = url.UserPassword(c.Username, c.Password)
	}
	return u.String()
}

// String returns a safe representation without exposing the password.
func (c *Config) String() string {
	if c.HasAuth() {
		return fmt.Sprintf("proxy(%s@%s)", c.Username, c.Address())
	}
	return fmt.Sprintf("proxy(%s)", c.Address())
}

// RedactedURL returns the proxy URL with password masked for logging.
func (c *Config) RedactedURL() string {
	if c.HasAuth() {
		return fmt.Sprintf("http://%s:***@%s", url.PathEscape(c.Username), c.Address())
	}
	return fmt.Sprintf("http://%s", c.Address())
}

// Address returns host:port.
func (c *Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// Parse parses proxy input fields and validates them.
func Parse(host string, portStr string, username string, password string) (*Config, error) {
	host = strings.TrimSpace(host)
	portStr = strings.TrimSpace(portStr)
	username = strings.TrimSpace(username)
	// NOTE: password is NOT trimmed — spaces may be intentional in credentials

	if host == "" {
		return nil, fmt.Errorf("host is required")
	}

	// Validate host: IP or hostname
	if net.ParseIP(host) == nil {
		// Not an IP, check if valid hostname
		if !isValidHostname(host) {
			return nil, fmt.Errorf("invalid host: %q", host)
		}
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid port: %q", portStr)
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("port out of range (1-65535): %d", port)
	}

	// If one of username/password is set, both must be set
	if (username != "" && password == "") || (username == "" && password != "") {
		return nil, fmt.Errorf("both username and password are required for auth proxy")
	}

	return &Config{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
	}, nil
}

// ParseString parses a proxy string in format host:port or host:port:user:pass
func ParseString(s string) (*Config, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("empty proxy string")
	}

	parts := strings.SplitN(s, ":", 4)
	switch len(parts) {
	case 2:
		return Parse(parts[0], parts[1], "", "")
	case 4:
		return Parse(parts[0], parts[1], parts[2], parts[3])
	default:
		return nil, fmt.Errorf("invalid proxy format, expected host:port or host:port:user:pass")
	}
}

func isValidHostname(h string) bool {
	if len(h) == 0 || len(h) > 253 {
		return false
	}
	labels := strings.Split(h, ".")
	for _, l := range labels {
		if len(l) == 0 || len(l) > 63 {
			return false
		}
		for i, c := range l {
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') ||
				(c == '-' && i > 0 && i < len(l)-1) ||
				(c == '_')) { // allow underscore for internal hostnames
				return false
			}
		}
	}
	return true
}
