package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

type modelTesterRoundTripFunc func(*http.Request) (*http.Response, error)

func (f modelTesterRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestProbeVolcengineEmbeddingUsesMultimodalEndpoint(t *testing.T) {
	httpClient := &http.Client{Transport: modelTesterRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/v3/embeddings/multimodal" {
			t.Errorf("request path = %q, want multimodal embeddings endpoint", r.URL.Path)
			return nil, context.Canceled
		}
		var request struct {
			Dimensions int `json:"dimensions"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return nil, err
		}
		if request.Dimensions != 1024 {
			t.Errorf("dimensions = %d, want 1024", request.Dimensions)
			return nil, context.Canceled
		}
		var body bytes.Buffer
		_ = json.NewEncoder(&body).Encode(map[string]any{
			"data": map[string]any{
				"embedding": [][]float64{make([]float64, 1024)},
			},
		})
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(&body),
		}, nil
	})}
	client := external_api.NewVolcengineEmbeddingClient(
		"https://ark.cn-beijing.volces.com/api/v3",
		"test-key",
		httpClient,
	)

	result := probeVolcengineEmbeddingWithClient(
		context.Background(),
		"doubao-embedding-vision-251215",
		client,
	)
	if !result.Success || result.Error != "" {
		t.Fatalf("probe result = %#v, want success", result)
	}
}
