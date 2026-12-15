package external_api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
	"go.uber.org/zap"
)

func TestSeedream4GenerateDisablesProviderWatermark(t *testing.T) {
	t.Parallel()

	requestBodies := make(chan map[string]any, 1)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode provider request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requestBodies <- body
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"data":[]}`)); err != nil {
			t.Errorf("write provider response: %v", err)
		}
	}))
	defer provider.Close()

	generator := NewSeedream4Generator(config.Config{
		ApiURL: provider.URL,
		ApiKey: "test-key",
	}, "doubao-seedream-4-0-250828", zap.NewNop())

	_, err := generator.Generate(&ImageGenerateRequest{
		Prompt:      "a product photo",
		AspectRatio: "1:1",
	})
	if err == nil || !strings.Contains(err.Error(), "returned no images") {
		t.Fatalf("Generate() error = %v, want no-images error after provider request", err)
	}

	select {
	case body := <-requestBodies:
		if body["model"] != "doubao-seedream-4-0-250828" {
			t.Fatalf("provider request model = %#v, want configured DB model", body["model"])
		}
		watermark, ok := body["watermark"]
		if !ok {
			t.Fatal("provider request has no watermark field, want watermark=false")
		}
		if watermark != false {
			t.Fatalf("provider request watermark = %#v, want false", watermark)
		}
	case <-time.After(time.Second):
		t.Fatal("provider request was not captured")
	}
}
