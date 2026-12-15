package external_api

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

func TestSeedreamDisconnectAfterPostIsOutcomeUnknown(t *testing.T) {
	var calls atomic.Int32
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("hijack provider connection: %v", err)
			return
		}
		_ = conn.Close()
	}))
	defer provider.Close()

	generator := NewSeedream4Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, "seedream-test", zap.NewNop())
	_, err := generator.Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
	if !IsProviderOutcomeUnknown(err) {
		t.Fatalf("disconnect after accepted POST must be unknown, got %T: %v", err, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("provider POST was replayed: calls=%d", calls.Load())
	}
}

func TestSeedreamRejectedRequestIsNotChargeableUnknown(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"rejected"}`, http.StatusBadRequest)
	}))
	defer provider.Close()

	generator := NewSeedream4Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, "seedream-test", zap.NewNop())
	_, err := generator.Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
	if err == nil || IsProviderOutcomeUnknown(err) {
		t.Fatalf("explicit HTTP rejection must remain a definite failure, got %T: %v", err, err)
	}
}

func TestSuccessfulProviderResponseDecodeFailuresAreOutcomeUnknown(t *testing.T) {
	tests := []struct {
		name     string
		generate func(baseURL string) error
	}{
		{
			name: "seedream",
			generate: func(baseURL string) error {
				_, err := NewSeedream4Generator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, "seedream-test", zap.NewNop()).
					Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
				return err
			},
		},
		{
			name: "gpt-image",
			generate: func(baseURL string) error {
				_, err := NewGptImage2Generator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).
					Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
				return err
			},
		},
		{
			name: "gemini",
			generate: func(baseURL string) error {
				_, err := NewGeminiGenerator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).
					Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
				return err
			},
		},
		{
			name: "nanobanana",
			generate: func(baseURL string) error {
				_, err := NewNanoBananaProGenerator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).
					Generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"invalid":`))
			}))
			defer provider.Close()
			if err := tt.generate(provider.URL); !IsProviderOutcomeUnknown(err) {
				t.Fatalf("200 response decode failure must be outcome-unknown, got %T: %v", err, err)
			}
		})
	}
}

func TestEveryImageProviderPersistsBoundaryAfterRequestWrite(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"synthetic rejection"}`, http.StatusBadRequest)
	}))
	defer provider.Close()

	tests := []struct {
		name     string
		generate func(*ImageGenerateRequest) error
	}{
		{
			name: "seedream",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewSeedream4Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, "seedream-test", zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "gpt-image",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "gemini",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewGeminiGenerator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "nanobanana",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewNanoBananaProGenerator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			req := &ImageGenerateRequest{
				Prompt: "test", AspectRatio: "1:1",
				MarkProviderAttempt: func() error {
					attempts++
					return nil
				},
			}
			if err := tt.generate(req); err == nil {
				t.Fatal("synthetic provider rejection returned nil")
			}
			if attempts != 1 {
				t.Fatalf("provider boundary calls=%d want 1", attempts)
			}
		})
	}
}

func TestEveryImageProviderTLSHandshakeFailureDoesNotMarkOrCharge(t *testing.T) {
	var handlerCalls atomic.Int32
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		handlerCalls.Add(1)
		http.Error(w, `{"error":"must not reach handler"}`, http.StatusBadRequest)
	}))
	defer provider.Close()

	tests := []struct {
		name     string
		generate func(*ImageGenerateRequest) error
	}{
		{
			name: "seedream",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewSeedream4Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, "seedream-test", zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "gpt-image",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewGptImage2Generator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "gemini",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewGeminiGenerator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
		{
			name: "nanobanana",
			generate: func(req *ImageGenerateRequest) error {
				_, err := NewNanoBananaProGenerator(config.Config{ApiURL: provider.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var boundaryCalls atomic.Int32
			req := &ImageGenerateRequest{
				Prompt: "test", AspectRatio: "1:1", PrivateContent: true,
				MarkProviderAttempt: func() error {
					boundaryCalls.Add(1)
					return nil
				},
			}
			err := tt.generate(req)
			if err == nil {
				t.Fatal("TLS handshake failure returned nil")
			}
			if IsProviderOutcomeUnknown(err) {
				t.Fatalf("request that never reached HTTP handler must be a definite pre-send failure, got %T: %v", err, err)
			}
			if boundaryCalls.Load() != 0 {
				t.Fatalf("provider boundary marked before a successful request write: calls=%d", boundaryCalls.Load())
			}
		})
	}
	if handlerCalls.Load() != 0 {
		t.Fatalf("TLS failure unexpectedly reached provider handler: calls=%d", handlerCalls.Load())
	}
}

func TestEveryImageProviderTreats5xxAsUnknownWithoutReplay(t *testing.T) {
	tests := []struct {
		name     string
		generate func(string, *ImageGenerateRequest) error
	}{
		{"seedream", func(baseURL string, req *ImageGenerateRequest) error {
			_, err := NewSeedream4Generator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, "seedream-test", zap.NewNop()).Generate(req)
			return err
		}},
		{"gpt-image", func(baseURL string, req *ImageGenerateRequest) error {
			_, err := NewGptImage2Generator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
		{"gemini", func(baseURL string, req *ImageGenerateRequest) error {
			_, err := NewGeminiGenerator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
		{"nanobanana", func(baseURL string, req *ImageGenerateRequest) error {
			_, err := NewNanoBananaProGenerator(config.Config{ApiURL: baseURL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var calls atomic.Int32
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":{"message":"synthetic gateway failure"}}`))
			}))
			defer provider.Close()
			req := &ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1", PrivateContent: true, MarkProviderAttempt: func() error { return nil }}
			err := tt.generate(provider.URL, req)
			if !IsProviderOutcomeUnknown(err) {
				t.Fatalf("5xx must be terminal outcome-unknown, got %T: %v", err, err)
			}
			if calls.Load() != 1 {
				t.Fatalf("5xx replayed paid POST: calls=%d", calls.Load())
			}
		})
	}
}

func TestEveryImageProviderDoesNotFollowPaidPostRedirect(t *testing.T) {
	var redirectedCalls atomic.Int32
	redirected := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		redirectedCalls.Add(1)
		http.Error(w, `{"error":"paid POST was replayed"}`, http.StatusBadRequest)
	}))
	defer redirected.Close()

	var originalCalls atomic.Int32
	original := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originalCalls.Add(1)
		http.Redirect(w, r, redirected.URL, http.StatusTemporaryRedirect)
	}))
	defer original.Close()

	tests := []struct {
		name     string
		generate func(*ImageGenerateRequest) error
	}{
		{"seedream", func(req *ImageGenerateRequest) error {
			_, err := NewSeedream4Generator(config.Config{ApiURL: original.URL, ApiKey: "test-key"}, "seedream-test", zap.NewNop()).Generate(req)
			return err
		}},
		{"gpt-image", func(req *ImageGenerateRequest) error {
			_, err := NewGptImage2Generator(config.Config{ApiURL: original.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
		{"gemini", func(req *ImageGenerateRequest) error {
			_, err := NewGeminiGenerator(config.Config{ApiURL: original.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
		{"nanobanana", func(req *ImageGenerateRequest) error {
			_, err := NewNanoBananaProGenerator(config.Config{ApiURL: original.URL, ApiKey: "test-key"}, zap.NewNop()).Generate(req)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			beforeOriginal := originalCalls.Load()
			beforeRedirected := redirectedCalls.Load()
			if err := tt.generate(&ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"}); err == nil {
				t.Fatal("redirect response returned nil error")
			}
			if got := originalCalls.Load() - beforeOriginal; got != 1 {
				t.Fatalf("configured provider calls=%d want 1", got)
			}
			if got := redirectedCalls.Load() - beforeRedirected; got != 0 {
				t.Fatalf("paid POST followed redirect and replayed: calls=%d", got)
			}
		})
	}
}
