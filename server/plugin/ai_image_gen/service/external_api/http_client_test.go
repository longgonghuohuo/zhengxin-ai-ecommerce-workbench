package external_api

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestValidateRemoteAssetURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{name: "public IPv4", rawURL: "https://8.8.8.8/image.png"},
		{name: "loopback IPv4", rawURL: "http://127.0.0.1/private", wantErr: true},
		{name: "private IPv4", rawURL: "http://10.0.0.1/private", wantErr: true},
		{name: "link local metadata", rawURL: "http://169.254.169.254/latest/meta-data", wantErr: true},
		{name: "carrier grade NAT", rawURL: "http://100.64.0.1/private", wantErr: true},
		{name: "loopback IPv6", rawURL: "http://[::1]/private", wantErr: true},
		{name: "file scheme", rawURL: "file:///etc/passwd", wantErr: true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateRemoteAssetURL(tt.rawURL)
			if tt.wantErr && err == nil {
				t.Fatalf("ValidateRemoteAssetURL(%q) error = nil, want error", tt.rawURL)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("ValidateRemoteAssetURL(%q) error = %v, want nil", tt.rawURL, err)
			}
		})
	}
}

func TestSafeRemoteClientRevalidatesRedirectTargets(t *testing.T) {
	t.Parallel()

	client := NewSafeRemoteHTTPClient(time.Second)
	req, err := http.NewRequest(http.MethodGet, "http://127.0.0.1/private", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.CheckRedirect(req, nil); err == nil {
		t.Fatal("CheckRedirect() error = nil, want internal target rejection")
	}
}

func TestReadAllLimited(t *testing.T) {
	t.Parallel()

	got, err := ReadAllLimited(strings.NewReader("12345"), 5)
	if err != nil {
		t.Fatalf("readAllLimited() unexpected error: %v", err)
	}
	if string(got) != "12345" {
		t.Fatalf("readAllLimited() = %q, want %q", got, "12345")
	}

	_, err = ReadAllLimited(bytes.NewReader([]byte("123456")), 5)
	if err == nil {
		t.Fatal("readAllLimited() error = nil for oversized body")
	}
	if err == io.EOF {
		t.Fatalf("readAllLimited() error = io.EOF, want size error")
	}
}

func TestDecodeBase64Limited(t *testing.T) {
	t.Parallel()

	encoded := base64.StdEncoding.EncodeToString([]byte("12345"))
	got, err := DecodeBase64Limited(encoded, 5)
	if err != nil {
		t.Fatalf("DecodeBase64Limited() unexpected error: %v", err)
	}
	if string(got) != "12345" {
		t.Fatalf("DecodeBase64Limited() = %q, want %q", got, "12345")
	}

	if _, err := DecodeBase64Limited(encoded, 4); err == nil {
		t.Fatal("DecodeBase64Limited() error = nil for oversized payload")
	}
}

func TestValidateDecodedDimensions(t *testing.T) {
	t.Parallel()

	if err := validateDecodedDimensions(4096, 4096); err != nil {
		t.Fatalf("validateDecodedDimensions() unexpected error: %v", err)
	}
	for _, dimensions := range [][2]int{{0, 100}, {10001, 10}, {6000, 6000}} {
		if err := validateDecodedDimensions(dimensions[0], dimensions[1]); err == nil {
			t.Fatalf("validateDecodedDimensions(%d, %d) error = nil", dimensions[0], dimensions[1])
		}
	}
}

func TestOpenAICompatV1Base(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "bare host", raw: "https://cn.apiforyou.com", want: "https://cn.apiforyou.com/v1"},
		{name: "bare host trailing slash", raw: "https://cn.apiforyou.com/", want: "https://cn.apiforyou.com/v1"},
		{name: "already v1", raw: "https://api.muskloveai.com/v1", want: "https://api.muskloveai.com/v1"},
		{name: "v1 trailing slash", raw: "https://api.muskloveai.com/v1/", want: "https://api.muskloveai.com/v1"},
		{name: "nested v1 path", raw: "https://api.groq.com/openai/v1", want: "https://api.groq.com/openai/v1"},
		{name: "whitespace", raw: "  https://x.com  ", want: "https://x.com/v1"},
		{name: "empty", raw: "", want: ""},
		{name: "blank", raw: "   ", want: ""},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := OpenAICompatV1Base(tt.raw); got != tt.want {
				t.Fatalf("OpenAICompatV1Base(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

func TestLooksLikeHTMLResponse(t *testing.T) {
	t.Parallel()

	htmlBodies := [][]byte{
		[]byte("<!doctype html>\n<html lang=\"en\"><head></head></html>"),
		[]byte("  \n<HTML><body>New API</body></HTML>"),
	}
	for _, body := range htmlBodies {
		if !LooksLikeHTMLResponse(body) {
			t.Fatalf("LooksLikeHTMLResponse(%q) = false, want true", truncate(string(body), 40))
		}
	}

	jsonBodies := [][]byte{
		[]byte(`{"data":[{"url":"https://x.com/a.png"}]}`),
		[]byte(""),
		[]byte("plain text error"),
	}
	for _, body := range jsonBodies {
		if LooksLikeHTMLResponse(body) {
			t.Fatalf("LooksLikeHTMLResponse(%q) = true, want false", string(body))
		}
	}
}

func TestProviderResponseSnippetRedactsCredentials(t *testing.T) {
	t.Parallel()

	got := ProviderResponseSnippet([]byte(`{"api_key":"top-secret-value","message":"Bearer abc.def.ghi"}`))
	if strings.Contains(got, "top-secret-value") || strings.Contains(got, "abc.def.ghi") {
		t.Fatalf("ProviderResponseSnippet() leaked credential: %q", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("ProviderResponseSnippet() = %q, want redaction marker", got)
	}
}
