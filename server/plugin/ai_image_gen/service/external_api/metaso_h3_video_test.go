package external_api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMetasoH3GenerateSendsCreateRequest(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotAuth string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		http.Error(w, `{"error":{"message":"quota denied"}}`, http.StatusPaymentRequired)
	}))
	defer server.Close()

	generator := NewMetasoH3VideoGenerator(MetasoH3VideoConfig{
		Host: server.URL + "/v2/",
		Key:  "test-key",
	}, "MiniMax-H3", nil)

	_, err := generator.Generate(&VideoGenerateRequest{
		Prompt:        "镜头缓慢推近",
		AspectRatio:   "16:9",
		DurationSec:   5,
		Resolution:    "2K",
		FirstFrameUrl: "https://assets.example.com/first.png",
		LastFrameUrl:  "https://assets.example.com/last.png",
	})
	if err == nil || !strings.Contains(err.Error(), "quota denied") {
		t.Fatalf("Generate() error = %v, want provider quota error", err)
	}
	if gotPath != "/v2/video_generation" {
		t.Fatalf("request path = %q, want /v2/video_generation", gotPath)
	}
	if gotAuth != "Bearer test-key" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotBody["model"] != "MiniMax-H3" || gotBody["resolution"] != "2K" || gotBody["duration"] != float64(5) {
		t.Fatalf("request body = %#v", gotBody)
	}
	if gotBody["ratio"] != "adaptive" {
		t.Fatalf("ratio = %#v, want adaptive for frame input", gotBody["ratio"])
	}
	if gotBody["context_ir_enabled"] != false {
		t.Fatalf("context_ir_enabled = %#v, want false", gotBody["context_ir_enabled"])
	}
	content, ok := gotBody["content"].([]any)
	if !ok || len(content) != 3 {
		t.Fatalf("content = %#v, want text + first frame + last frame", gotBody["content"])
	}
}

func TestMetasoH3GenerateReportsFailedTask(t *testing.T) {
	t.Parallel()

	var queryPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/video_generation":
			_, _ = w.Write([]byte(`{"task_id":"task-123"}`))
		case r.Method == http.MethodGet:
			queryPath = r.URL.Path
			_, _ = w.Write([]byte(`{"task":{"id":"task-123","status":"failed"},"error":{"message":"prompt rejected"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	generator := NewMetasoH3VideoGenerator(MetasoH3VideoConfig{
		Host: server.URL,
		Key:  "test-key",
	}, "MiniMax-H3", nil)

	_, err := generator.Generate(&VideoGenerateRequest{
		Prompt:      "测试提示词",
		DurationSec: 4,
		Resolution:  "768P",
	})
	if err == nil || !strings.Contains(err.Error(), "prompt rejected") {
		t.Fatalf("Generate() error = %v, want failed task message", err)
	}
	if queryPath != "/v2/query/video_generation/task-123" {
		t.Fatalf("query path = %q", queryPath)
	}
}

func TestMetasoH3GenerateReturnsMirroredVideo(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost:
			_, _ = w.Write([]byte(`{"task_id":"task-ok"}`))
		case r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"task":{"id":"task-ok","status":"succeeded","duration":6,"content":{"url":"https://provider.example.com/output.mp4"}}}`))
		}
	}))
	defer server.Close()

	generator := NewMetasoH3VideoGenerator(MetasoH3VideoConfig{
		Host: server.URL,
		Key:  "test-key",
	}, "MiniMax-H3", nil)
	generator.uploadAsset = func(_ *http.Client, sourceURL, key string) (string, error) {
		if sourceURL != "https://provider.example.com/output.mp4" {
			t.Fatalf("source URL = %q", sourceURL)
		}
		if !strings.HasPrefix(key, "ai-gen/video-") || !strings.HasSuffix(key, ".mp4") {
			t.Fatalf("storage key = %q", key)
		}
		return "https://cdn.example.com/mirrored.mp4", nil
	}

	result, err := generator.Generate(&VideoGenerateRequest{
		Prompt:      "测试提示词",
		DurationSec: 6,
		Resolution:  "768P",
	})
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if result.TaskID != "task-ok" || result.DurationSec != 6 {
		t.Fatalf("Generate() result = %#v", result)
	}
	if len(result.Videos) != 1 || result.Videos[0] != "https://cdn.example.com/mirrored.mp4" {
		t.Fatalf("Generate() videos = %#v", result.Videos)
	}
}

func TestMetasoH3CreateRejectsUnsupportedResolutionBeforeHTTP(t *testing.T) {
	t.Parallel()

	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		http.Error(w, "unexpected", http.StatusInternalServerError)
	}))
	defer server.Close()

	generator := NewMetasoH3VideoGenerator(MetasoH3VideoConfig{
		Host: server.URL,
		Key:  "test-key",
	}, "MiniMax-H3", nil)

	_, err := generator.createTask(&VideoGenerateRequest{
		Prompt:      "测试提示词",
		DurationSec: 4,
		Resolution:  "4K",
	})
	if err == nil || !strings.Contains(err.Error(), "768P/2K") {
		t.Fatalf("createTask() error = %v, want allowed resolution error", err)
	}
	if called {
		t.Fatal("provider was called for invalid resolution")
	}
}

func TestNormalizeMetasoH3Duration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input int
		want  int
	}{
		{input: 0, want: 5},
		{input: 1, want: 4},
		{input: 9, want: 9},
		{input: 20, want: 15},
	}
	for _, test := range tests {
		if got := NormalizeMetasoH3Duration(test.input); got != test.want {
			t.Fatalf("NormalizeMetasoH3Duration(%d)=%d, want %d", test.input, got, test.want)
		}
	}
}

func TestMetasoH3WaitFailsFastOnPermanentHTTPError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":{"message":"invalid key"}}`, http.StatusUnauthorized)
	}))
	defer server.Close()

	generator := NewMetasoH3VideoGenerator(MetasoH3VideoConfig{
		Host: server.URL,
		Key:  "bad-key",
	}, "MiniMax-H3", nil)
	done := make(chan error, 1)
	go func() {
		_, _, err := generator.waitUntilCompleted("task-auth")
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "401") {
			t.Fatalf("waitUntilCompleted() error = %v, want 401", err)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("permanent 401 was retried instead of failing fast")
	}
}
