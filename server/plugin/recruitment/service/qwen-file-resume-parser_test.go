package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDashscopeFileResumeParserExtractsAndDeletesTemporaryFile(t *testing.T) {
	var mu sync.Mutex
	requests := make([]string, 0, 4)
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		mu.Lock()
		requests = append(requests, request.Method+" "+request.URL.Path)
		mu.Unlock()
		if request.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("missing authorization header")
		}
		switch request.Method + " " + request.URL.Path {
		case "POST /files":
			if err := request.ParseMultipartForm(1 << 20); err != nil {
				t.Fatalf("ParseMultipartForm() error = %v", err)
			}
			if request.FormValue("purpose") != "file-extract" {
				t.Fatalf("purpose = %q", request.FormValue("purpose"))
			}
			file, _, err := request.FormFile("file")
			if err != nil {
				t.Fatalf("FormFile() error = %v", err)
			}
			_ = file.Close()
			_ = json.NewEncoder(response).Encode(map[string]any{"id": "file-fe-test", "status": "processing"})
		case "GET /files/file-fe-test":
			_ = json.NewEncoder(response).Encode(map[string]any{"id": "file-fe-test", "status": "processed"})
		case "POST /chat/completions":
			var body struct {
				Model    string `json:"model"`
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
			}
			if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
				t.Fatalf("decode chat request: %v", err)
			}
			if body.Model != "qwen-doc-turbo" || len(body.Messages) != 3 || body.Messages[1].Content != "fileid://file-fe-test" {
				t.Fatalf("unexpected chat request: %#v", body)
			}
			_ = json.NewEncoder(response).Encode(map[string]any{
				"model":   "qwen-doc-turbo",
				"choices": []any{map[string]any{"message": map[string]any{"content": "# 测试候选人\n有三年项目交付经验"}}},
			})
		case "DELETE /files/file-fe-test":
			_ = json.NewEncoder(response).Encode(map[string]any{"id": "file-fe-test", "deleted": true})
		default:
			http.Error(response, "unexpected route", http.StatusNotFound)
		}
	}))
	defer server.Close()

	parser := dashscopeFileResumeParser{
		baseURL: server.URL,
		apiKey:  "test-key",
		client:  server.Client(),
	}
	result, err := parser.parseBytes(context.Background(), []byte("synthetic-pdf"), "resume.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("parseBytes() error = %v", err)
	}
	if !strings.Contains(result.Markdown, "测试候选人") || result.ProviderType != "dashscope_qwen" || result.ModelName != "qwen-doc-turbo" {
		t.Fatalf("unexpected parse result: %#v", result)
	}
	wantRequests := []string{"POST /files", "GET /files/file-fe-test", "POST /chat/completions", "DELETE /files/file-fe-test"}
	mu.Lock()
	defer mu.Unlock()
	if fmt.Sprint(requests) != fmt.Sprint(wantRequests) {
		t.Fatalf("requests = %v, want %v", requests, wantRequests)
	}
}

func TestRecommendedRecruitmentModelUsesFasterQwenByDefault(t *testing.T) {
	if !recommendedRecruitmentModel("llm", "qwen3.7-plus") {
		t.Fatal("qwen3.7-plus should be the recommended recruitment model")
	}
	if recommendedRecruitmentModel("llm", "qwen3.8-max") {
		t.Fatal("qwen3.8-max should remain selectable but not be the default")
	}
	if !recommendedRecruitmentModel("asr", "qwen-audio-3.0-asr-flash-filetrans") {
		t.Fatal("the configured ASR recommendation should remain unchanged")
	}
}

func TestDashscopeFileResumeParserLive(t *testing.T) {
	if os.Getenv("NUWA_DASHSCOPE_E2E") != "1" {
		t.Skip("set NUWA_DASHSCOPE_E2E=1 to run the paid DashScope document test")
	}
	apiKey := strings.TrimSpace(os.Getenv("NUWA_DASHSCOPE_API_KEY"))
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("NUWA_DASHSCOPE_LLM_BASE_URL")), "/")
	filePath := strings.TrimSpace(os.Getenv("NUWA_DASHSCOPE_E2E_FILE"))
	if apiKey == "" || baseURL == "" || filePath == "" {
		t.Fatal("live DashScope test requires the API key, base URL, and synthetic file path")
	}
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}
	parser := dashscopeFileResumeParser{baseURL: baseURL, apiKey: apiKey, client: &http.Client{Timeout: 2 * time.Minute}}
	result, err := parser.parseBytes(context.Background(), data, "synthetic-resume.pdf", "application/pdf")
	if err != nil {
		t.Fatalf("live parseBytes() error = %v", err)
	}
	if !strings.Contains(result.Markdown, "测试候选人") || !strings.Contains(result.Markdown, "20%") {
		t.Fatalf("live extraction missed synthetic markers (length=%d)", len(result.Markdown))
	}
}
