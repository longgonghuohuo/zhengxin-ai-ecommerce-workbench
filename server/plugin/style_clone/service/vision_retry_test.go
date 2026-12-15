package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVisionRequestRetriesOnlyExplicitUnavailable(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		first   string
		calls   int
		success bool
	}{
		{"temporary unavailable", 200, `{"choices":[{"message":{"content":"Gemini 3.5 Flash is no longer available"}}]}`, 2, true},
		{"permission outage text", 403, `{"error":{"message":"no longer available"}}`, 1, false},
		{"decorated JSON", 200, `{"choices":[{"message":{"content":"result: {\"text\":\"no longer available\"}"}}]}`, 1, true},
		{"authentication", 401, `{"error":{"message":"invalid key"}}`, 1, false},
		{"valid content quotes outage", 200, `{"choices":[{"message":{"content":"{\"text\":\"no longer available\"}"}}]}`, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 1 {
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.first)
				} else {
					fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"ok\":true}"}}]}`)
				}
			}))
			defer server.Close()
			_, err := requestVisionAnalysis(context.Background(), server.URL, "test-key", []byte(`{}`), "test-model")
			if (err == nil) != tc.success || calls != tc.calls {
				t.Fatalf("calls=%d err=%v", calls, err)
			}
		})
	}
}

func TestVisionRequestPersistentUnavailableIsBounded(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"error":{"message":"model is retired"}}`)
	}))
	defer server.Close()
	_, err := requestVisionAnalysis(context.Background(), server.URL, "test-key", []byte(`{}`), "test-model")
	if err == nil || calls != 2 {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = requestVisionAnalysis(ctx, server.URL, "test-key", []byte(`{}`), "test-model")
	if err == nil || calls != 2 {
		t.Fatalf("cancelled request sent: calls=%d err=%v", calls, err)
	}
}

func TestVisionRequestCancellationDuringRetryWait(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{"error":{"message":"model is retired"}}`)
		cancel()
	}))
	defer server.Close()
	started := time.Now()
	_, err := requestVisionAnalysis(ctx, server.URL, "test-key", []byte(`{}`), "test-model")
	if err == nil || calls != 1 || time.Since(started) > time.Second {
		t.Fatalf("calls=%d err=%v", calls, err)
	}
}
