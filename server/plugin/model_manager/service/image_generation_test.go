package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

func imageTestPNG(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestImageGenerationEndpoints(t *testing.T) {
	data := imageTestPNG(t)
	for _, edit := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "reference"}[edit], func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer test-key" {
					t.Error("missing auth")
				}
				if edit {
					if r.URL.Path != "/images/edits" {
						t.Errorf("path %s", r.URL.Path)
					}
					if err := r.ParseMultipartForm(1 << 20); err != nil {
						t.Error(err)
						return
					}
					f, _, err := r.FormFile("image[]")
					if err != nil {
						t.Error(err)
						return
					}
					defer f.Close()
					got, err := io.ReadAll(f)
					if err != nil || !bytes.Equal(got, data) {
						t.Error("reference bytes lost")
					}
					if r.FormValue("prompt") != "keep product" {
						t.Error("prompt lost")
					}
				} else {
					if r.URL.Path != "/images/generations" {
						t.Errorf("path %s", r.URL.Path)
					}
					var body map[string]any
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					if body["model"] != "test-image" || body["prompt"] != "keep product" {
						t.Error("wrong request", body)
					}
				}
				if err := json.NewEncoder(w).Encode(map[string]any{"data": []any{map[string]string{"b64_json": base64.StdEncoding.EncodeToString(data)}}}); err != nil {
					t.Error(err)
				}
			}))
			defer srv.Close()
			m := model.Model{Name: "test-image", Provider: model.ModelProvider{BaseUrl: srv.URL, ApiKey: "test-key"}}
			in := ImageGenerationInput{Prompt: "keep product"}
			if edit {
				in.ReferenceImages = []string{"data:image/png;base64," + base64.StdEncoding.EncodeToString(data)}
			}
			got, err := GenerateChatImage(context.Background(), m, in)
			if err != nil || !bytes.Equal(got.Content, data) {
				t.Fatalf("got %v err %v", got, err)
			}
		})
	}
}
func TestImageGenerationFailure(t *testing.T) {
	for _, body := range []string{`{"data":[]}`, `{"data":[{"b64_json":"broken"}]}`, `{"data":[{"b64_json":"aGVsbG8="}]}`, `not json`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := io.WriteString(w, body); err != nil {
				t.Error(err)
			}
		}))
		_, err := GenerateChatImage(context.Background(), model.Model{Provider: model.ModelProvider{BaseUrl: srv.URL}}, ImageGenerationInput{Prompt: "test"})
		srv.Close()
		if err == nil {
			t.Fatalf("accepted invalid image %s", body)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := GenerateChatImage(ctx, model.Model{Provider: model.ModelProvider{BaseUrl: "http://127.0.0.1:1"}}, ImageGenerationInput{Prompt: "test"}); err == nil {
		t.Fatal("ignored cancellation")
	}
}
func TestImageReferenceSafety(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "10.1.1.1", "192.168.1.1", "169.254.169.254", "100.64.0.1", "::1", "fc00::1", "0.0.0.0"} {
		if publicImageIP(net.ParseIP(s)) {
			t.Errorf("allowed %s", s)
		}
	}
	for _, ref := range []string{"file:///etc/passwd", "http://127.0.0.1/image.png", "data:image/png;base64,aGVsbG8="} {
		if _, err := ReadGenerationImage(context.Background(), ref); err == nil {
			t.Errorf("allowed %s", ref)
		}
	}
	if !publicImageIP(net.ParseIP("8.8.8.8")) {
		t.Error("blocked public IP")
	}
}
func TestImageCostExactModel(t *testing.T) {
	m := model.Model{ImagePrice: 0.2, Provider: model.ModelProvider{BillingMultiplier: 2}}
	if got := ImageCostForModel(m); got != 40 {
		t.Fatalf("cost %d", got)
	}
}

// Opt-in: reads the configured default model and performs one real generation; no DB writes.
func TestImageGenerationLive(t *testing.T) {
	if os.Getenv("RUN_CHAT_IMAGE_IT") != "1" {
		t.Skip("set RUN_CHAT_IMAGE_IT=1 for one live generation")
	}
	setupE2EDB(t)
	mdl, err := ResolveImageModel(context.Background(), nil)
	t.Logf("image config: id=%d type=%s provider=%s credentialLoaded=%t baseURLConfigured=%t", mdl.ID, mdl.ModelType, mdl.Provider.Type, mdl.Provider.ApiKey != "", mdl.Provider.BaseUrl != "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("configured image model id=%d name=%s provider=%s", mdl.ID, mdl.Name, mdl.Provider.Type)
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Minute)
	defer cancel()
	img, err := GenerateChatImage(ctx, mdl, ImageGenerationInput{Prompt: "A simple blue ceramic cup on a plain white background, studio product photograph, no text, no logo", Size: "1024x1024"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("/private/tmp/nuwa-chat-image-smoke"+ImageExtension(img.MIMEType), img.Content, 0600); err != nil {
		t.Fatal(err)
	}
	t.Logf("real image received: mime=%s bytes=%d", img.MIMEType, len(img.Content))
}
