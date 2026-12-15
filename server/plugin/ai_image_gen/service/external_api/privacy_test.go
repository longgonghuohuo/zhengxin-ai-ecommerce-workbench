package external_api

import (
	"errors"
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestPrivateProviderLogMetadataIsRedacted(t *testing.T) {
	secret := "customer prompt or signed asset URL"
	if got := providerLogValue(true, secret); got == secret || got == "" {
		t.Fatalf("private log value=%q, want stable non-secret placeholder", got)
	}
	if got := providerLogValue(false, secret); got != secret {
		t.Fatalf("regular log value=%q want %q", got, secret)
	}

	field := providerErrorField(true, errors.New(secret))
	if field.Type != zapcore.StringType || field.String == secret {
		t.Fatalf("private error field leaked detail: type=%v string=%q", field.Type, field.String)
	}
}
