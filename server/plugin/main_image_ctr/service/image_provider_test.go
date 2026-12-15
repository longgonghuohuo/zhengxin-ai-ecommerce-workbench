package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

var onePixelPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89,
}

func TestGenerateImageEditSendsMultipartAndDecodesBase64(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/images/edits" {
			t.Fatalf("path = %s, want /images/edits", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatalf("authorization header not set")
		}
		if err := r.ParseMultipartForm(2 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		prompt := r.FormValue("prompt")
		if r.FormValue("model") != "gpt-image-2.5-sunburst" || !strings.Contains(prompt, "放大商品主体") {
			t.Fatalf("unexpected form values: model=%s prompt=%s", r.FormValue("model"), r.FormValue("prompt"))
		}
		if !strings.Contains(prompt, "不得新增") || !strings.Contains(prompt, "AI生成") {
			t.Fatalf("prompt has no visible AI mark guard: %q", prompt)
		}
		if _, exists := r.MultipartForm.Value["response_format"]; exists {
			t.Fatal("GPT Image edit request must not send the legacy response_format field")
		}
		file, _, err := r.FormFile("image")
		if err != nil {
			t.Fatalf("image form file missing: %v", err)
		}
		file.Close()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"data":[{"b64_json":%q}]}`, base64.StdEncoding.EncodeToString(onePixelPNG))
	}))
	defer server.Close()

	imageModel := mmModel.Model{Name: "gpt-image-2.5-sunburst", ModelType: "image", Provider: mmModel.ModelProvider{
		Type: "openai", BaseUrl: server.URL, ApiKey: "test-key",
	}}
	got, mimeType, err := generateImageEdit(context.Background(), imageModel, onePixelPNG, "image/png", "放大商品主体")
	if err != nil {
		t.Fatalf("generateImageEdit returned error: %v", err)
	}
	if mimeType != "image/png" || len(got) != len(onePixelPNG) {
		t.Fatalf("unexpected generated image: mime=%s size=%d", mimeType, len(got))
	}
}

func TestGenerateImageEditRejectsURLOnlyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"url":"https://example.com/generated.png"}]}`)
	}))
	defer server.Close()
	imageModel := mmModel.Model{Name: "gpt-image-2.5-sunburst", ModelType: "image", Provider: mmModel.ModelProvider{
		Type: "openai", BaseUrl: server.URL, ApiKey: "test-key",
	}}
	if _, _, err := generateImageEdit(context.Background(), imageModel, onePixelPNG, "image/png", "test"); err == nil {
		t.Fatal("expected URL-only response to be rejected")
	}
}

func TestValidateImageEditModelRejectsUnsupportedProvider(t *testing.T) {
	imageModel := mmModel.Model{Name: "gemini-image", ModelType: "image", Provider: mmModel.ModelProvider{
		Type: "google", BaseUrl: "https://example.com", ApiKey: "test-key",
	}}
	if err := validateImageEditModel(imageModel); err == nil {
		t.Fatal("expected unsupported provider to be rejected")
	}
}
