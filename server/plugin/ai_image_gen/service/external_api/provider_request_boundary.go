package external_api

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptrace"
	"sync"
)

// ProviderPreSendError proves that the HTTP transport failed before a complete
// provider request was written. It is safe to fail the local task without
// charging it; callers must preserve this type when adding context.
type ProviderPreSendError struct {
	cause error
}

func (e *ProviderPreSendError) Error() string {
	if e == nil || e.cause == nil {
		return "图片供应商请求未发出"
	}
	return e.cause.Error()
}

func (e *ProviderPreSendError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func IsProviderPreSendError(err error) bool {
	var target *ProviderPreSendError
	return errors.As(err, &target)
}

// ImageProviderRequestBoundary moves the durable billing boundary to
// httptrace.WroteRequest. In particular, DNS, TCP and TLS failures must not
// mark a task as provider-attempted when zero HTTP requests reached the server.
type ImageProviderRequestBoundary struct {
	mu              sync.Mutex
	request         *ImageGenerateRequest
	fullyWritten    bool
	markerPersisted bool
	markerErr       error
}

func NewImageProviderRequestBoundary(req *ImageGenerateRequest) *ImageProviderRequestBoundary {
	return &ImageProviderRequestBoundary{request: req}
}

// TraceContext attaches the paid-call boundary to an HTTP request context.
// The callback is synchronous with net/http's successful full request write.
func (b *ImageProviderRequestBoundary) TraceContext(ctx context.Context) context.Context {
	if b == nil {
		return ctx
	}
	trace := &httptrace.ClientTrace{
		WroteRequest: func(info httptrace.WroteRequestInfo) {
			if info.Err != nil {
				return
			}
			b.mu.Lock()
			b.fullyWritten = true
			b.persistMarkerLocked()
			b.mu.Unlock()
		},
	}
	return httptrace.WithClientTrace(ctx, trace)
}

// ConfirmResponse is called when an HTTP response exists. A response is also
// conclusive proof that the request crossed the provider boundary, even if a
// custom RoundTripper omitted httptrace callbacks.
func (b *ImageProviderRequestBoundary) ConfirmResponse() error {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.fullyWritten = true
	b.persistMarkerLocked()
	if b.markerErr != nil {
		return ProviderOutcomeUnknown(fmt.Errorf("供应商请求已发出，但调用边界持久化失败: %w", b.markerErr))
	}
	return nil
}

// TransportError classifies a net/http error from observed wire evidence. A
// complete request write is terminal outcome-unknown; no complete write is a
// definite pre-send failure (including TLS handshake/certificate failures).
func (b *ImageProviderRequestBoundary) TransportError(err error) error {
	if err == nil {
		return nil
	}
	if b == nil {
		return &ProviderPreSendError{cause: err}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.fullyWritten {
		return &ProviderPreSendError{cause: err}
	}
	// Retry a failed marker once after Client.Do has unwound. The original
	// callback may have raced a short database outage; never replay the POST.
	if !b.markerPersisted {
		b.persistMarkerLocked()
	}
	if b.markerErr != nil {
		return ProviderOutcomeUnknown(fmt.Errorf("供应商请求已发出，但调用边界持久化失败: %w", b.markerErr))
	}
	return ProviderOutcomeUnknown(err)
}

func (b *ImageProviderRequestBoundary) persistMarkerLocked() {
	if b.markerPersisted {
		return
	}
	b.markerErr = MarkImageProviderAttempt(b.request)
	if b.markerErr == nil {
		b.markerPersisted = true
	}
}
