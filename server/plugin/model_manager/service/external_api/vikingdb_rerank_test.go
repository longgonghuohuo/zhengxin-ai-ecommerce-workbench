package external_api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestVikingDBRerankClientRedactsRejectedResponse(t *testing.T) {
	const sensitiveBody = "private-account-details"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, sensitiveBody)
	}))
	defer server.Close()

	client := NewVikingDBRerankClient(
		server.URL,
		"test-ak",
		"test-sk",
		"doubao-seed-rerank",
	)
	_, err := client.Rerank(
		context.Background(),
		"query",
		[]RerankDocument{{Content: "candidate"}},
	)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "HTTP=403") {
		t.Fatalf("error = %v", err)
	}
	for _, secret := range []string{sensitiveBody, "test-ak", "test-sk"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("error leaked sensitive value %q: %v", secret, err)
		}
	}
}

func TestVikingDBRerankClientDoesNotFollowRedirects(t *testing.T) {
	var redirected bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirected = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"code": 0,
			"message": "success",
			"data": {"scores": [0.9]}
		}`)
	}))
	defer target.Close()

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer source.Close()

	client := NewVikingDBRerankClient(
		source.URL,
		"test-ak",
		"test-sk",
		"doubao-seed-rerank",
	)
	_, err := client.Rerank(
		context.Background(),
		"query",
		[]RerankDocument{{Content: "candidate"}},
	)
	if err == nil {
		t.Fatal("expected redirect response to fail")
	}
	if redirected {
		t.Fatal("signed rerank request followed a redirect")
	}
}

func TestVikingDBRerankClientRejectsMismatchedScoreCount(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"code": 0,
			"message": "success",
			"requestId": "score-count-test",
			"data": {"scores": [0.7]}
		}`)
	}))
	defer server.Close()

	client := NewVikingDBRerankClient(
		server.URL,
		"test-ak",
		"test-sk",
		"doubao-seed-rerank",
	)
	_, err := client.Rerank(
		context.Background(),
		"query",
		[]RerankDocument{
			{Content: "first"},
			{Content: "second"},
		},
	)
	if err == nil || !strings.Contains(err.Error(), "got=1 want=2") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestVikingDBRerankClientUsesSignedKnowledgeAPI(t *testing.T) {
	const (
		wantContentHash = "4c6237a0b37c2f716d9f325cf9f63386060a843bb9b98edd0510ce6bc2f06703"
		wantAuth        = "HMAC-SHA256 Credential=test-ak/20260730/cn-beijing/air/request, SignedHeaders=content-type;host;x-content-sha256;x-date, Signature=fc933a533e9993d3cd1a5887dfdb35d16e016925e0b36ceb60ecb9424a65e7f7"
	)

	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path != "/api/knowledge/service/rerank" {
			t.Errorf("path = %q, want /api/knowledge/service/rerank", r.URL.Path)
		}
		if got := r.Header.Get("X-Date"); got != "20260730T010203Z" {
			t.Errorf("X-Date = %q", got)
		}
		if got := r.Header.Get("X-Content-Sha256"); got != wantContentHash {
			t.Errorf("X-Content-Sha256 = %q, want %q", got, wantContentHash)
		}
		if got := r.Header.Get("Authorization"); got != wantAuth {
			t.Errorf("Authorization = %q, want %q", got, wantAuth)
		}

		var body struct {
			Datas []struct {
				Query   string `json:"query"`
				Content string `json:"content"`
				Title   string `json:"title"`
			} `json:"datas"`
			RerankModel string `json:"rerank_model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body.RerankModel != "doubao-seed-rerank" {
			t.Errorf("rerank_model = %q", body.RerankModel)
		}
		if len(body.Datas) != 2 ||
			body.Datas[0].Query != "test query" ||
			body.Datas[0].Content != "alpha" ||
			body.Datas[0].Title != "A" ||
			body.Datas[1].Query != "test query" ||
			body.Datas[1].Content != "beta" ||
			body.Datas[1].Title != "B" {
			t.Errorf("unexpected datas: %+v", body.Datas)
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body: io.NopCloser(bytes.NewBufferString(`{
			"code": 0,
			"message": "success",
			"request_id": "test-request-id",
			"data": {"scores": [0.25, 0.91], "token_usage": 12}
		}`)),
			Request: r,
		}, nil
	})

	client := NewVikingDBRerankClient(
		"https://api-knowledgebase.mlp.cn-beijing.volces.com",
		"test-ak",
		"test-sk",
		"doubao-seed-rerank",
	)
	client.Client = &http.Client{Transport: transport}
	client.Now = func() time.Time {
		return time.Date(2026, 7, 30, 1, 2, 3, 0, time.UTC)
	}

	scores, err := client.Rerank(
		context.Background(),
		"test query",
		[]RerankDocument{
			{Title: "A", Content: "alpha"},
			{Title: "B", Content: "beta"},
		},
	)
	if err != nil {
		t.Fatalf("Rerank() error = %v", err)
	}
	if len(scores) != 2 || scores[0] != 0.25 || scores[1] != 0.91 {
		t.Fatalf("scores = %v, want [0.25 0.91]", scores)
	}
}
