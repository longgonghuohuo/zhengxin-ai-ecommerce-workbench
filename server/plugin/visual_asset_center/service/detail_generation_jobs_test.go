package service

import (
	"errors"
	"strings"
	"testing"
)

func TestDetailGenerationSafeErrorRedactsProviderSecrets(t *testing.T) {
	message := detailGenerationSafeError(errors.New("provider failed authorization: Bearer sk-live-secret123456789"))
	if strings.Contains(message, "secret123456789") || !strings.Contains(message, "[REDACTED]") {
		t.Fatalf("provider secret was not redacted: %q", message)
	}
}
