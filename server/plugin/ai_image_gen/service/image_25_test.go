package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// Reject after inspecting the request so this test never uploads or generates images.
func TestGPTImageConfiguredModelReachesGenerationEndpoint(t *testing.T) {
	for _, name := range []string{"gpt-image-2", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst"} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != "/v1/images/generations" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var body struct {
					Model string `json:"model"`
					Size  string `json:"size"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				if body.Model != name {
					t.Errorf("model = %q, want %q", body.Model, name)
				}
				if body.Size != "1024x1024" {
					t.Errorf("size = %q", body.Size)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				if _, err := w.Write([]byte(`{"error":{"message":"test rejection"}}`)); err != nil {
					t.Error(err)
				}
			}))
			defer upstream.Close()
			enabled := true
			generator, err := buildImageGenerator(&mmModel.Model{Name: name, Provider: mmModel.ModelProvider{
				Name: "OpenLux", BaseUrl: upstream.URL + "/v1", ApiKey: "test-key", Status: &enabled,
			}})
			if err != nil {
				t.Fatal(err)
			}
			if generator.GetModelName() != name {
				t.Fatalf("generator = %q", generator.GetModelName())
			}
			req := &external_api.ImageGenerateRequest{Prompt: "test", AspectRatio: "1:1"}
			if _, err := generator.Generate(req); err == nil {
				t.Fatal("expected provider rejection")
			}
			if calls.Load() != 1 {
				t.Fatalf("provider calls = %d, want 1", calls.Load())
			}
		})
	}
}
