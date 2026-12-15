package utils

import (
	"net/http"
	"strings"
	"testing"
)

func TestParsePublicHTTPURLRejectsRestrictedTargets(t *testing.T) {
	tests := []string{
		"http://127.0.0.1:8080/mcp",
		"http://169.254.169.254/latest/meta-data",
		"http://10.0.0.2/internal",
		"http://user:password@example.com/api",
		"file:///etc/passwd",
	}

	for _, rawURL := range tests {
		t.Run(rawURL, func(t *testing.T) {
			if _, err := ParsePublicHTTPURL(rawURL); err == nil {
				t.Fatalf("expected %q to be rejected", rawURL)
			}
		})
	}
}

func TestParsePublicHTTPURLAcceptsPublicHTTPS(t *testing.T) {
	parsed, err := ParsePublicHTTPURL("https://api.example.com/v1")
	if err != nil {
		t.Fatalf("expected public HTTPS URL to pass: %v", err)
	}
	if got := parsed.String(); got != "https://api.example.com/v1" {
		t.Fatalf("unexpected normalized URL: %s", got)
	}
}

func TestSafePublicHTTPClientRejectsPrivateRedirects(t *testing.T) {
	client := NewSafePublicHTTPClient(0)
	err := client.CheckRedirect(mustRequest(t, "http://127.0.0.1/admin"), nil)
	if err == nil || !strings.Contains(err.Error(), "重定向") {
		t.Fatalf("expected private redirect rejection, got %v", err)
	}
}

func mustRequest(t *testing.T, rawURL string) *http.Request {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatalf("create request failed: %v", err)
	}
	return request
}
