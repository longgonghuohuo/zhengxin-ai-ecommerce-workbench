package utils

import (
	"net/http"
	"net/url"
	"testing"
)

func TestParseRemoteFileURLRejectsUnsafeTargets(t *testing.T) {
	tests := []string{
		"file:///etc/passwd",
		"http://localhost/file.txt",
		"http://127.0.0.1/file.txt",
		"http://10.0.0.1/file.txt",
		"http://169.254.169.254/latest/meta-data",
		"http://100.64.0.1/file.txt",
		"http://[::1]/file.txt",
		"http://user:pass@example.com/file.txt",
	}

	for _, rawURL := range tests {
		t.Run(rawURL, func(t *testing.T) {
			if _, err := ParseRemoteFileURL(rawURL); err == nil {
				t.Fatalf("expected unsafe URL %q to be rejected", rawURL)
			}
		})
	}
}

func TestParseRemoteFileURLAllowsPublicHTTPS(t *testing.T) {
	parsed, err := ParseRemoteFileURL("https://cdn.example.com/files/report.pdf?token=abc")
	if err != nil {
		t.Fatalf("expected public HTTPS URL to pass: %v", err)
	}
	if parsed.Hostname() != "cdn.example.com" {
		t.Fatalf("unexpected hostname %q", parsed.Hostname())
	}
}

func TestRemoteFileExtensionUsesURLPath(t *testing.T) {
	ext, err := RemoteFileExtension("https://cdn.example.com/files/report.PDF?token=abc.txt")
	if err != nil {
		t.Fatalf("extract extension: %v", err)
	}
	if ext != ".pdf" {
		t.Fatalf("expected .pdf, got %q", ext)
	}
}

func TestValidateDialAddressRejectsResolvedPrivateIP(t *testing.T) {
	if err := validateDialAddress("tcp", "192.168.1.10:443"); err == nil {
		t.Fatal("expected private dial address to be rejected")
	}
	if err := validateDialAddress("tcp", "8.8.8.8:443"); err != nil {
		t.Fatalf("expected public dial address to pass: %v", err)
	}
}

func TestSafeRedirectRejectsPrivateTarget(t *testing.T) {
	redirectURL, err := url.Parse("http://127.0.0.1/internal")
	if err != nil {
		t.Fatalf("parse redirect URL: %v", err)
	}
	req := &http.Request{URL: redirectURL}
	if err := checkSafeRedirect(req, nil); err == nil {
		t.Fatal("expected redirect to private target to be rejected")
	}
}
