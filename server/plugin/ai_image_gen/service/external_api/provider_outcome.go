package external_api

import (
	"errors"
	"net"
	"net/http"
	"net/url"
)

// ProviderOutcomeUnknownError marks the point where a paid image request may
// already have been accepted by the provider, but its final result or local
// delivery could not be confirmed. Callers must treat it as terminal, charge
// at most once, and never retry or fail over automatically.
type ProviderOutcomeUnknownError struct {
	cause error
}

func (e *ProviderOutcomeUnknownError) Error() string {
	if e == nil || e.cause == nil {
		return "图片供应商可能已受理请求，但结果无法确认"
	}
	return e.cause.Error()
}

func (e *ProviderOutcomeUnknownError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func ProviderOutcomeUnknown(err error) error {
	if err == nil {
		err = errors.New("图片供应商可能已受理请求，但结果无法确认")
	}
	if IsProviderOutcomeUnknown(err) {
		return err
	}
	return &ProviderOutcomeUnknownError{cause: err}
}

func IsProviderOutcomeUnknown(err error) bool {
	var target *ProviderOutcomeUnknownError
	return errors.As(err, &target)
}

// IsDefinitePreSendNetworkError is deliberately narrow. Only a failure in the
// dial phase proves that the HTTP request was not sent. Timeouts, connection
// resets and response read failures are outcome-unknown after a paid POST.
func IsDefinitePreSendNetworkError(err error) bool {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return false
	}
	var opErr *net.OpError
	if !errors.As(urlErr.Err, &opErr) {
		return false
	}
	return opErr.Op == "dial"
}

// OutcomeUnknownUnlessPreSend converts an HTTP transport failure into a
// chargeable unknown outcome unless it is provably a dial-time failure.
func OutcomeUnknownUnlessPreSend(err error) error {
	if err == nil || IsDefinitePreSendNetworkError(err) {
		return err
	}
	return ProviderOutcomeUnknown(err)
}

// IsAmbiguousProviderHTTPStatus covers gateway/server outcomes that may be
// emitted after an upstream generation was already accepted. Explicit client
// rejections (4xx other than timeout) remain definite failures.
func IsAmbiguousProviderHTTPStatus(statusCode int) bool {
	return statusCode == http.StatusRequestTimeout || statusCode >= http.StatusInternalServerError
}
