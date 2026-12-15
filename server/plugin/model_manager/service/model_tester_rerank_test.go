package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeVikingDBRerankUsesSignedClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/knowledge/service/rerank" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("missing Authorization header")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{
			"code": 0,
			"message": "success",
			"requestId": "probe-test",
			"data": {"scores": [0.9]}
		}`)
	}))
	defer server.Close()

	result := probeVikingDBRerank(
		context.Background(),
		server.URL,
		"test-ak",
		"test-sk",
		"doubao-seed-rerank",
	)
	if !result.Success || result.Error != "" {
		t.Fatalf("unexpected probe result: %+v", result)
	}
}
