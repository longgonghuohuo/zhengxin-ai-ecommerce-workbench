package external_api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestVolcengineAUCClientUsesBigModelV3Protocol(t *testing.T) {
	const (
		appID = "test-app-id"
		token = "cred"
	)

	var queryCount atomic.Int32
	var requestID atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/auc/bigmodel/submit":
			if got := r.Header.Get("X-Api-App-Key"); got != appID {
				t.Errorf("X-Api-App-Key = %q, want %q", got, appID)
			}
			if got := r.Header.Get("X-Api-Access-Key"); got != token {
				t.Errorf("X-Api-Access-Key = %q, want %q", got, token)
			}
			if got := r.Header.Get("X-Api-Resource-Id"); got != "volc.seedasr.auc" {
				t.Errorf("X-Api-Resource-Id = %q, want volc.seedasr.auc", got)
			}
			if got := r.Header.Get("X-Api-Sequence"); got != "-1" {
				t.Errorf("X-Api-Sequence = %q, want -1", got)
			}

			var body struct {
				Audio struct {
					URL    string `json:"url"`
					Format string `json:"format"`
				} `json:"audio"`
				Request struct {
					ModelName string `json:"model_name"`
				} `json:"request"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode submit body: %v", err)
			}
			if body.Audio.URL != "https://example.com/test.wav" {
				t.Errorf("audio URL = %q", body.Audio.URL)
			}
			if body.Audio.Format != "wav" {
				t.Errorf("audio format = %q, want wav", body.Audio.Format)
			}
			if body.Request.ModelName != "bigmodel" {
				t.Errorf("model_name = %q, want bigmodel", body.Request.ModelName)
			}

			id := r.Header.Get("X-Api-Request-Id")
			if id == "" {
				t.Error("X-Api-Request-Id is empty")
			}
			requestID.Store(id)
			w.Header().Set("X-Api-Status-Code", "20000000")
			w.Header().Set("X-Api-Message", "OK")
			w.Header().Set("X-Tt-Logid", "test-log-id")
			w.WriteHeader(http.StatusOK)

		case "/api/v3/auc/bigmodel/query":
			queryCount.Add(1)
			storedRequestID := requestID.Load()
			got, ok := storedRequestID.(string)
			if !ok || got == "" || r.Header.Get("X-Api-Request-Id") != got {
				t.Errorf("query request ID did not match submit request")
			}
			if got := r.Header.Get("X-Tt-Logid"); got != "test-log-id" {
				t.Errorf("X-Tt-Logid = %q, want test-log-id", got)
			}
			w.Header().Set("X-Api-Status-Code", "20000000")
			w.Header().Set("X-Api-Message", "OK")
			w.Header().Set("Content-Type", "application/json")
			if _, err := w.Write([]byte(`{
				"audio_info":{"duration":1234},
				"result":{
					"text":"hello from volcengine",
					"utterances":[{"text":"hello from volcengine","start_time":0,"end_time":1234}]
				}
			}`)); err != nil {
				t.Errorf("write query response: %v", err)
			}

		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewVolcengineAUCClient(server.URL, appID, token, "")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := client.TranscribeURL(ctx, "https://example.com/test.wav", "wav")
	if err != nil {
		t.Fatalf("TranscribeURL() error = %v", err)
	}
	if result.Text != "hello from volcengine" {
		t.Fatalf("result.Text = %q", result.Text)
	}
	if len(result.Utterances) != 1 {
		t.Fatalf("utterances = %d, want 1", len(result.Utterances))
	}
	if queryCount.Load() != 1 {
		t.Fatalf("query count = %d, want 1", queryCount.Load())
	}
}

func TestNewVolcengineAUCClientSelectsProtocol(t *testing.T) {
	tests := []struct {
		name           string
		target         string
		wantLegacy     bool
		wantResourceID string
		wantCluster    string
	}{
		{
			name:           "default current protocol",
			wantResourceID: "volc.seedasr.auc",
		},
		{
			name:           "explicit current resource",
			target:         "volc.bigasr.auc_turbo",
			wantResourceID: "volc.bigasr.auc_turbo",
		},
		{
			name:           "explicit legacy cluster",
			target:         "volc_auc_common",
			wantLegacy:     true,
			wantResourceID: "volc.seedasr.auc",
			wantCluster:    "volc_auc_common",
		},
		{
			name:           "unknown target stays on current protocol",
			target:         "auc_turbo",
			wantResourceID: "auc_turbo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := NewVolcengineAUCClient("https://example.com", "app", "token", tt.target)
			if client.UseLegacyV1 != tt.wantLegacy {
				t.Fatalf("UseLegacyV1 = %v, want %v", client.UseLegacyV1, tt.wantLegacy)
			}
			if client.ResourceID != tt.wantResourceID {
				t.Fatalf("ResourceID = %q, want %q", client.ResourceID, tt.wantResourceID)
			}
			if client.Cluster != tt.wantCluster {
				t.Fatalf("Cluster = %q, want %q", client.Cluster, tt.wantCluster)
			}
		})
	}
}

func TestVolcengineAUCClientUsesLegacyProtocolOnlyForLegacyCluster(t *testing.T) {
	const (
		appID   = "legacy-app-id"
		token   = "cred"
		cluster = "volc_auc_common"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer; "+token {
			t.Errorf("Authorization = %q", got)
		}

		switch r.URL.Path {
		case "/api/v1/auc/submit":
			var body struct {
				App struct {
					AppID   string `json:"appid"`
					Token   string `json:"token"`
					Cluster string `json:"cluster"`
				} `json:"app"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode legacy submit body: %v", err)
			}
			if body.App.AppID != appID || body.App.Token != token || body.App.Cluster != cluster {
				t.Errorf("unexpected legacy app payload: %+v", body.App)
			}
			_, _ = w.Write([]byte(`{"resp":{"code":1000,"id":"legacy-task"}}`))
		case "/api/v1/auc/query":
			var body struct {
				AppID   string `json:"appid"`
				Token   string `json:"token"`
				Cluster string `json:"cluster"`
				ID      string `json:"id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode legacy query body: %v", err)
			}
			if body.AppID != appID || body.Token != token ||
				body.Cluster != cluster || body.ID != "legacy-task" {
				t.Errorf("unexpected legacy query payload: %+v", body)
			}
			_, _ = w.Write([]byte(`{"resp":{"code":1000,"text":"legacy result"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewVolcengineAUCClient(server.URL, appID, token, cluster)
	if !client.UseLegacyV1 {
		t.Fatal("expected legacy protocol")
	}
	taskID, err := client.submitLegacy(context.Background(), "https://example.com/test.wav", "wav")
	if err != nil {
		t.Fatalf("submitLegacy() error = %v", err)
	}
	result, done, err := client.queryLegacy(context.Background(), taskID)
	if err != nil {
		t.Fatalf("queryLegacy() error = %v", err)
	}
	if !done || result.Resp.Text != "legacy result" {
		t.Fatalf("unexpected legacy result: done=%v result=%+v", done, result)
	}
}

func TestVolcengineAUCClientBigModelQueryStates(t *testing.T) {
	for _, code := range []string{bigModelCodeProcessing, bigModelCodeQueued} {
		t.Run(code, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Api-Status-Code", code)
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			client := NewVolcengineAUCClient(server.URL, "app-id", "access-token", "")
			result, done, err := client.queryBigModel(context.Background(), "request-id", "")
			if err != nil {
				t.Fatalf("queryBigModel() error = %v", err)
			}
			if done || result != nil {
				t.Fatalf("processing result = %+v, done = %v", result, done)
			}
		})
	}
}

func TestVolcengineAUCClientRejectsNon2xxProcessingResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Api-Status-Code", bigModelCodeProcessing)
		w.Header().Set("X-Api-Message", "upstream unavailable")
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewVolcengineAUCClient(server.URL, "app-id", "access-token", "")
	_, _, err := client.queryBigModel(context.Background(), "request-id", "")
	if err == nil {
		t.Fatal("expected non-2xx response to fail")
	}
	if !strings.Contains(err.Error(), "HTTP=503") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVolcengineAUCClientDoesNotFollowRedirects(t *testing.T) {
	var redirected bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirected = true
		w.Header().Set("X-Api-Status-Code", bigModelCodeSuccess)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer source.Close()

	client := NewVolcengineAUCClient(source.URL, "app-id", "access-token", "")
	_, _, err := client.submitBigModel(
		context.Background(),
		"https://example.com/test.wav",
		"wav",
	)
	if err == nil {
		t.Fatal("expected redirect response to fail")
	}
	if redirected {
		t.Fatal("ASR request followed a redirect")
	}
}

func TestReadLimitedAUCBodyRejectsOversizedResponse(t *testing.T) {
	_, err := readLimitedAUCBody(strings.NewReader("12345"), 4, "测试响应")
	if err == nil {
		t.Fatal("expected oversized response to fail")
	}
}

func TestVolcengineAUCClientRedactsBigModelErrorBody(t *testing.T) {
	const sensitiveBody = "signed-media-url-and-account-details"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Api-Status-Code", "45000010")
		w.Header().Set("X-Api-Message", "requested grant not found")
		w.Header().Set("X-Tt-Logid", "test-error-log-id")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(sensitiveBody))
	}))
	defer server.Close()

	client := NewVolcengineAUCClient(server.URL, "app-id", "access-token", "")
	_, err := client.TranscribeURL(
		context.Background(),
		"https://example.com/test.wav",
		"wav",
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	got := err.Error()
	for _, want := range []string{
		"HTTP=401",
		"code=45000010",
		"request_id=",
		"logid=test-error-log-id",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("error %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, sensitiveBody) {
		t.Fatalf("error leaked upstream response body: %q", got)
	}
}

func TestVolcengineAUCClientRedactsMalformedSuccessBody(t *testing.T) {
	const sensitiveBody = "malformed-sensitive-transcript"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Api-Status-Code", bigModelCodeSuccess)
		w.Header().Set("X-Api-Message", "OK")
		w.Header().Set("X-Tt-Logid", "test-parse-log-id")
		if strings.HasSuffix(r.URL.Path, "/query") {
			_, _ = w.Write([]byte(sensitiveBody))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewVolcengineAUCClient(server.URL, "app-id", "access-token", "")
	_, err := client.TranscribeURL(
		context.Background(),
		"https://example.com/test.wav",
		"wav",
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if strings.Contains(err.Error(), sensitiveBody) {
		t.Fatalf("error leaked malformed success body: %q", err)
	}
}
