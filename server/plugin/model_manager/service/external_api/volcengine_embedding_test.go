package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

type embeddingRoundTripFunc func(*http.Request) (*http.Response, error)

func (f embeddingRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func embeddingJSONResponse(status int, body any) *http.Response {
	var payload bytes.Buffer
	_ = json.NewEncoder(&payload).Encode(body)
	return &http.Response{
		StatusCode: status,
		Header:     make(http.Header),
		Body:       io.NopCloser(&payload),
	}
}

func TestVolcengineEmbeddingClientUsesMultimodalProtocol(t *testing.T) {
	var requestCount atomic.Int32
	httpClient := &http.Client{Transport: embeddingRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		requestCount.Add(1)
		if r.URL.Path != "/api/v3/embeddings/multimodal" {
			t.Errorf("request path = %q, want /api/v3/embeddings/multimodal", r.URL.Path)
			return embeddingJSONResponse(http.StatusBadRequest, map[string]string{"message": "unexpected path"}), nil
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("Authorization = %q, want Bearer test-key", got)
			return embeddingJSONResponse(http.StatusUnauthorized, map[string]string{"message": "unexpected authorization"}), nil
		}

		var request struct {
			Model          string `json:"model"`
			Dimensions     int    `json:"dimensions"`
			EncodingFormat string `json:"encoding_format"`
			Input          []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return embeddingJSONResponse(http.StatusBadRequest, map[string]string{"message": "invalid request"}), nil
		}
		if request.Model != "doubao-embedding-vision-251215" {
			t.Errorf("model = %q", request.Model)
		}
		if request.Dimensions != 1024 {
			t.Errorf("dimensions = %d, want 1024", request.Dimensions)
		}
		if request.EncodingFormat != "float" {
			t.Errorf("encoding_format = %q, want float", request.EncodingFormat)
		}
		if len(request.Input) != 1 || request.Input[0].Type != "text" {
			t.Errorf("input = %#v, want one text item", request.Input)
			return embeddingJSONResponse(http.StatusBadRequest, map[string]string{"message": "unexpected input"}), nil
		}

		value := 1.0
		if request.Input[0].Text == "second" {
			value = 2.0
		}
		vector := make([]float64, 1024)
		vector[0] = value
		return embeddingJSONResponse(http.StatusOK, map[string]any{
			"data": map[string]any{
				"embedding": [][]float64{vector},
			},
		}), nil
	})}

	client := NewVolcengineEmbeddingClient(
		"https://ark.cn-beijing.volces.com/api/v3/",
		"test-key",
		httpClient,
	)
	vectors, err := client.Embed(context.Background(), "doubao-embedding-vision-251215", []string{"first", "second"}, 1024)
	if err != nil {
		t.Fatalf("Embed returned error: %v", err)
	}
	if requestCount.Load() != 2 {
		t.Fatalf("request count = %d, want 2", requestCount.Load())
	}
	if len(vectors) != 2 || len(vectors[0]) != 1024 || len(vectors[1]) != 1024 {
		t.Fatalf("unexpected vector dimensions: %d, %d", len(vectors[0]), len(vectors[1]))
	}
	if vectors[0][0] != 1 || vectors[1][0] != 2 {
		t.Fatalf("vectors were not returned in input order: %v, %v", vectors[0][0], vectors[1][0])
	}
}

func TestVolcengineEmbeddingClientReturnsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewVolcengineEmbeddingClient(
		"https://ark.cn-beijing.volces.com/api/v3",
		"test-key",
		&http.Client{Transport: embeddingRoundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("transport should not be called")
		})},
	)
	_, err := client.Embed(ctx, "doubao-embedding-vision-251215", []string{"test"}, 1024)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Embed error = %v, want context.Canceled", err)
	}
}

func TestVolcengineEmbeddingClientRejectsNonOfficialBaseURL(t *testing.T) {
	var requestCount atomic.Int32
	client := NewVolcengineEmbeddingClient(
		"https://attacker.example/api/v3",
		"test-key",
		&http.Client{Transport: embeddingRoundTripFunc(func(*http.Request) (*http.Response, error) {
			requestCount.Add(1)
			return embeddingJSONResponse(http.StatusOK, map[string]any{}), nil
		})},
	)

	_, err := client.Embed(
		context.Background(),
		"doubao-embedding-vision-251215",
		[]string{"test"},
		1024,
	)
	if err == nil || !strings.Contains(err.Error(), "官方") {
		t.Fatalf("Embed error = %v, want official endpoint validation error", err)
	}
	if requestCount.Load() != 0 {
		t.Fatalf("transport called %d times for rejected base URL", requestCount.Load())
	}
}

func TestValidateVolcengineEmbeddingBaseURLAcceptsEquivalentOfficialURLs(t *testing.T) {
	for _, rawURL := range []string{
		"https://ark.cn-beijing.volces.com/api/v3",
		"https://ark.cn-beijing.volces.com/api/v3/",
		"https://ark.cn-beijing.volces.com:443/api/v3",
	} {
		t.Run(rawURL, func(t *testing.T) {
			got, err := validateVolcengineEmbeddingBaseURL(rawURL)
			if err != nil {
				t.Fatalf("validateVolcengineEmbeddingBaseURL(%q) error: %v", rawURL, err)
			}
			if got != volcengineEmbeddingBaseURL {
				t.Fatalf("validated URL = %q, want %q", got, volcengineEmbeddingBaseURL)
			}
		})
	}
}

func TestVolcengineEmbeddingClientDoesNotExposeUpstreamMessage(t *testing.T) {
	client := NewVolcengineEmbeddingClient(
		"https://ark.cn-beijing.volces.com/api/v3",
		"test-key",
		&http.Client{Transport: embeddingRoundTripFunc(func(*http.Request) (*http.Response, error) {
			return embeddingJSONResponse(http.StatusUnauthorized, map[string]any{
				"error": map[string]string{
					"code":    "Unauthorized",
					"message": "credential test-key was rejected",
				},
			}), nil
		})},
	)

	_, err := client.Embed(
		context.Background(),
		"doubao-embedding-vision-251215",
		[]string{"test"},
		1024,
	)
	if err == nil {
		t.Fatal("Embed returned nil error")
	}
	if strings.Contains(err.Error(), "test-key") || strings.Contains(err.Error(), "credential") {
		t.Fatalf("Embed leaked upstream message: %v", err)
	}
	if !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("Embed error = %v, want sanitized upstream code", err)
	}
}

func TestVolcengineEmbeddingClientDisablesRedirects(t *testing.T) {
	client := NewVolcengineEmbeddingClient(
		"https://ark.cn-beijing.volces.com/api/v3",
		"test-key",
		&http.Client{Transport: embeddingRoundTripFunc(func(*http.Request) (*http.Response, error) {
			return embeddingJSONResponse(http.StatusOK, map[string]any{}), nil
		})},
	)
	if err := client.httpClient.CheckRedirect(
		&http.Request{},
		[]*http.Request{{}},
	); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("CheckRedirect error = %v, want http.ErrUseLastResponse", err)
	}
}

func TestVolcengineEmbeddingClientLimitsConcurrencyAcrossCalls(t *testing.T) {
	var active atomic.Int32
	var maximum atomic.Int32
	started := make(chan struct{}, 16)
	release := make(chan struct{})
	httpClient := &http.Client{Transport: embeddingRoundTripFunc(func(*http.Request) (*http.Response, error) {
		current := active.Add(1)
		defer active.Add(-1)
		for {
			observed := maximum.Load()
			if current <= observed || maximum.CompareAndSwap(observed, current) {
				break
			}
		}
		started <- struct{}{}
		<-release
		return embeddingJSONResponse(http.StatusOK, map[string]any{
			"data": map[string]any{
				"embedding": [][]float64{make([]float64, 1024)},
			},
		}), nil
	})}
	client := NewVolcengineEmbeddingClient(
		volcengineEmbeddingBaseURL,
		"test-key",
		httpClient,
	)

	results := make(chan error, 2)
	texts := []string{"1", "2", "3", "4", "5", "6", "7", "8"}
	for range 2 {
		go func() {
			_, err := client.Embed(
				context.Background(),
				"doubao-embedding-vision-251215",
				texts,
				1024,
			)
			results <- err
		}()
	}

	for range volcengineEmbeddingMaxConcurrency {
		<-started
	}
	if got := maximum.Load(); got != volcengineEmbeddingMaxConcurrency {
		t.Fatalf("maximum concurrency = %d, want %d", got, volcengineEmbeddingMaxConcurrency)
	}
	close(release)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatalf("Embed returned error: %v", err)
		}
	}
	if got := maximum.Load(); got > volcengineEmbeddingMaxConcurrency {
		t.Fatalf("maximum concurrency = %d, exceeds %d", got, volcengineEmbeddingMaxConcurrency)
	}
}
