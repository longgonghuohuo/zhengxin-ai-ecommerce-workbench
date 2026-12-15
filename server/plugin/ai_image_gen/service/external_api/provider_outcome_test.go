package external_api

import (
	"errors"
	"net"
	"net/url"
	"testing"
)

func TestOutcomeUnknownUnlessPreSendClassifiesTransportBoundary(t *testing.T) {
	dialErr := &url.Error{Op: "Post", URL: "https://provider.invalid", Err: &net.OpError{Op: "dial", Err: errors.New("refused")}}
	if got := OutcomeUnknownUnlessPreSend(dialErr); IsProviderOutcomeUnknown(got) {
		t.Fatal("dial-time failure was incorrectly marked as provider-accepted")
	}

	resetErr := &url.Error{Op: "Post", URL: "https://provider.invalid", Err: &net.OpError{Op: "read", Err: errors.New("reset")}}
	if got := OutcomeUnknownUnlessPreSend(resetErr); !IsProviderOutcomeUnknown(got) {
		t.Fatal("post-send read/reset failure was not marked outcome-unknown")
	}
}

func TestProviderOutcomeUnknownIsIdempotent(t *testing.T) {
	original := ProviderOutcomeUnknown(errors.New("delivery failed"))
	wrapped := ProviderOutcomeUnknown(original)
	if wrapped != original || !IsProviderOutcomeUnknown(wrapped) {
		t.Fatal("unknown outcome marker was not preserved")
	}
}
