package external_api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestXaiVideoCreateTaskPayload 锁死 xAI 官方视频格式的请求体：
// aspect_ratio / resolution / duration 缺一不可，参考图必须是 {"url": ...} 对象（平铺字符串会 400）。
func TestXaiVideoCreateTaskPayload(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/videos/generations" {
			t.Errorf("创建任务路径错误: %s", r.URL.Path)
		}
		if auth := r.Header.Get("Authorization"); auth != "Bearer test-key" {
			t.Errorf("鉴权头错误: %s", auth)
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("请求体不是合法 JSON: %v", err)
		}
		w.Write([]byte(`{"request_id":"req-1"}`))
	}))
	defer srv.Close()

	g := NewXaiVideoGenerator(XaiVideoConfig{Host: srv.URL + "/v1", Key: "test-key"}, "grok-imagine-video", "", nil)
	requestID, err := g.createTask(&VideoGenerateRequest{
		Prompt:      " 一只猫在跳舞 ",
		AspectRatio: "21:9", // xAI 不认 21:9，应回落 16:9
		DurationSec: 99,     // 越界，应裁到 15
		ImageUrls:   []string{"https://example.com/a.png"},
	})
	if err != nil {
		t.Fatalf("createTask 失败: %v", err)
	}
	if requestID != "req-1" {
		t.Fatalf("request_id 解析错误: %s", requestID)
	}
	if got["model"] != "grok-imagine-video" || got["prompt"] != "一只猫在跳舞" {
		t.Errorf("model/prompt 错误: %v", got)
	}
	if got["aspect_ratio"] != "16:9" || got["resolution"] != xaiVideoResolution || got["duration"] != float64(15) {
		t.Errorf("aspect_ratio/resolution/duration 错误: %v", got)
	}
	img, ok := got["image"].(map[string]any)
	if !ok || img["url"] != "https://example.com/a.png" {
		t.Errorf("image 应为 {\"url\":...} 对象: %v", got["image"])
	}
}

// TestXaiVideoWaitPrefersMirror 三段式：未完成只回 {request_id}(无 status) →
// 出片瞬间只有 x.ai 原始地址(国内 DNS 被污染，不可下) → 网关补上转存镜像。
// 必须等到镜像，不能拿原始地址就走。
func TestXaiVideoWaitPrefersMirror(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/v1/videos/req-1") {
			t.Errorf("轮询路径错误: %s", r.URL.Path)
		}
		calls++
		switch calls {
		case 1:
			w.Write([]byte(`{"request_id":"req-1"}`))
		case 2:
			w.Write([]byte(`{"status":"done","progress":100,"video":{"url":"https://vidgen.x.ai/a.mp4","duration":6}}`))
		default:
			w.Write([]byte(`{"status":"done","url":"https://mirror.example.com/a.mp4","video":{"url":"https://vidgen.x.ai/a.mp4","duration":6}}`))
		}
	}))
	defer srv.Close()

	g := NewXaiVideoGenerator(XaiVideoConfig{Host: srv.URL, Key: "k"}, "grok-imagine-video", "", nil)
	url, duration, err := g.waitUntilCompleted("req-1")
	if err != nil {
		t.Fatalf("waitUntilCompleted 失败: %v", err)
	}
	if url != "https://mirror.example.com/a.mp4" || duration != 6 {
		t.Fatalf("应优先取网关转存镜像: %s %d", url, duration)
	}
}

// TestXaiVideoWaitFallsBackToOrigin 网关始终不给镜像时，宽限期一到退回原始地址，
// 而不是一直空转到轮询超时。
func TestXaiVideoWaitFallsBackToOrigin(t *testing.T) {
	orig := xaiVideoMirrorGrace
	xaiVideoMirrorGrace = time.Millisecond
	defer func() { xaiVideoMirrorGrace = orig }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"done","video":{"url":"https://vidgen.x.ai/a.mp4","duration":6}}`))
	}))
	defer srv.Close()

	g := NewXaiVideoGenerator(XaiVideoConfig{Host: srv.URL, Key: "k"}, "grok-imagine-video", "", nil)
	url, _, err := g.waitUntilCompleted("req-1")
	if err != nil || url != "https://vidgen.x.ai/a.mp4" {
		t.Fatalf("宽限期后应回退原始地址: %s %v", url, err)
	}
}

// TestXaiVideoWaitFailed 失败必须把网关的原因带出来，不能只报「生成失败」。
func TestXaiVideoWaitFailed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"failed","error":{"code":"invalid_argument","message":"Failed to download the provided image"}}`))
	}))
	defer srv.Close()

	g := NewXaiVideoGenerator(XaiVideoConfig{Host: srv.URL, Key: "k"}, "grok-imagine-video", "", nil)
	_, _, err := g.waitUntilCompleted("req-1")
	if err == nil || !strings.Contains(err.Error(), "Failed to download the provided image") {
		t.Fatalf("失败原因未带出: %v", err)
	}
}
