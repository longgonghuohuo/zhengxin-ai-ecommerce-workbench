package external_api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/config"
)

func TestNormalizeSeedanceResolution(t *testing.T) {
	tests := []struct {
		name       string
		model      string
		resolution string
		want       string
		wantErr    bool
	}{
		{name: "standard defaults to 720p", model: "doubao-seedance-2-0-260128", want: "720p"},
		{name: "standard normalizes 4k", model: "doubao-seedance-2-0-260128", resolution: "4k", want: "4K"},
		{name: "mini accepts 480p", model: "doubao-seedance-2-0-mini-260615", resolution: "480P", want: "480p"},
		{name: "mini rejects 1080p", model: "doubao-seedance-2-0-mini-260615", resolution: "1080p", wantErr: true},
		{name: "fast rejects 4K", model: "doubao-seedance-2-0-fast-260128", resolution: "4K", wantErr: true},
		{name: "2.5 rejects 1080p", model: "doubao-seedance-2-5-260628", resolution: "1080p", wantErr: true},
		{name: "1.x ignores empty", model: "doubao-seedance-1-0-pro-250528", want: ""},
		{name: "1.x rejects explicit resolution", model: "doubao-seedance-1-0-pro-250528", resolution: "720p", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeSeedanceResolution(tt.model, tt.resolution)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("NormalizeSeedanceResolution(%q, %q) 期望错误，实际 got=%q", tt.model, tt.resolution, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeSeedanceResolution(%q, %q) 返回错误: %v", tt.model, tt.resolution, err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeSeedanceResolution(%q, %q)=%q，期望 %q", tt.model, tt.resolution, got, tt.want)
			}
		})
	}
}

func TestSeedanceCreateTaskDefaultsResolution(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("解析请求体失败: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"task-1"}`))
	}))
	defer srv.Close()

	g := NewSeedanceVideoGenerator(config.Config{
		ApiURL: srv.URL,
		ApiKey: "test-key",
	}, "doubao-seedance-2-0-260128", nil)
	g.client = srv.Client()

	if _, err := g.createTask(&VideoGenerateRequest{Prompt: "测试视频"}); err != nil {
		t.Fatalf("createTask 失败: %v", err)
	}
	if got["resolution"] != "720p" {
		t.Fatalf("Seedance 2.x 空分辨率应显式下发 720p，实际 payload=%v", got)
	}
}

// TestSeedanceCreateTaskOmitsResolutionForV1 1.x 不支持顶层 resolution，payload 必须不含该键（误发会被 ark 400）。
func TestSeedanceCreateTaskOmitsResolutionForV1(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("解析请求体失败: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"task-1"}`))
	}))
	defer srv.Close()

	g := NewSeedanceVideoGenerator(config.Config{ApiURL: srv.URL, ApiKey: "test-key"}, "doubao-seedance-1-0-pro-250528", nil)
	g.client = srv.Client()

	if _, err := g.createTask(&VideoGenerateRequest{Prompt: "测试视频"}); err != nil {
		t.Fatalf("createTask 失败: %v", err)
	}
	if _, exists := got["resolution"]; exists {
		t.Fatalf("Seedance 1.x payload 不应包含 resolution 键，实际 payload=%v", got)
	}
}

// TestSeedanceCreateTaskRejectsInvalidResolutionBeforeHTTP 非法档位必须在发起 HTTP 前报错，不静默降档。
func TestSeedanceCreateTaskRejectsInvalidResolutionBeforeHTTP(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"task-1"}`))
	}))
	defer srv.Close()

	g := NewSeedanceVideoGenerator(config.Config{ApiURL: srv.URL, ApiKey: "test-key"}, "doubao-seedance-2-0-mini-260615", nil)
	g.client = srv.Client()

	if _, err := g.createTask(&VideoGenerateRequest{Prompt: "测试视频", Resolution: "1080p"}); err == nil {
		t.Fatal("mini 传 1080p 应报错，实际成功")
	}
	if hits != 0 {
		t.Fatalf("非法分辨率不应发起 HTTP 请求，实际请求了 %d 次", hits)
	}
}
