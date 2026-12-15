package service

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSafeErrorRedactsSecrets(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		leaking string
	}{
		{"bearer", "图片模型返回 HTTP 401: Bearer sk-abcdef1234567890 无效", "sk-abcdef1234567890"},
		{"sk-key", "invalid api key sk-proj-ABCdef123456789012345", "sk-proj-ABCdef123456789012345"},
		{"url-userinfo", `请求失败: Post "https://user:supersecretpw@gateway.example.com/v1"`, "supersecretpw"},
		{"header-style", `authorization: Zm9vYmFyLXRva2VuLXZhbHVl123 rejected`, "Zm9vYmFyLXRva2VuLXZhbHVl123"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := safeError(errors.New(tc.input))
			if strings.Contains(got, tc.leaking) {
				t.Fatalf("secret leaked through safeError: %s", got)
			}
			if !strings.Contains(got, "[REDACTED]") {
				t.Fatalf("expected [REDACTED] marker, got: %s", got)
			}
		})
	}
}

func TestSafeErrorTruncatesOnRuneBoundary(t *testing.T) {
	// 1000 个中文字符 = 3000 字节:按字节截断必然切出非法 UTF-8,PG 会拒写 error_message
	long := strings.Repeat("图", 1000)
	got := safeError(errors.New(long))
	if !utf8.ValidString(got) {
		t.Fatalf("safeError produced invalid UTF-8")
	}
	if runeCount := len([]rune(got)); runeCount > 900 {
		t.Fatalf("expected <=900 runes, got %d", runeCount)
	}
}

func TestSafeErrorWashesInvalidUTF8(t *testing.T) {
	got := safeError(errors.New("上游返回: \xff\xfe二进制体"))
	if !utf8.ValidString(got) {
		t.Fatalf("safeError must return valid UTF-8, got %q", got)
	}
}

func TestSafeErrorNil(t *testing.T) {
	if got := safeError(nil); got != "" {
		t.Fatalf("expected empty string for nil error, got %q", got)
	}
}
