package external_api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestDashScopeFileTransClientSubmitsPollsAndDownloadsResult(t *testing.T) {
	var queryCount atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/services/audio/asr/transcription":
			if r.Method != http.MethodPost {
				t.Errorf("submit method = %s", r.Method)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Errorf("Authorization = %q", got)
			}
			if got := r.Header.Get("X-DashScope-Async"); got != "enable" {
				t.Errorf("X-DashScope-Async = %q", got)
			}
			var body struct {
				Model string `json:"model"`
				Input struct {
					FileURLs []string `json:"file_urls"`
				} `json:"input"`
				Parameters struct {
					DiarizationEnabled bool  `json:"diarization_enabled"`
					ChannelID          []int `json:"channel_id"`
				} `json:"parameters"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode submit body: %v", err)
			}
			if body.Model != "qwen-audio-3.0-asr-flash-filetrans" || len(body.Input.FileURLs) != 1 || body.Input.FileURLs[0] != "https://example.com/interview.m4a" {
				t.Errorf("unexpected submit body: %+v", body)
			}
			if !body.Parameters.DiarizationEnabled || len(body.Parameters.ChannelID) != 1 || body.Parameters.ChannelID[0] != 0 {
				t.Errorf("unexpected parameters: %+v", body.Parameters)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"request_id":"request-1","output":{"task_id":"task-1","task_status":"PENDING"}}`))
		case "/api/v1/tasks/task-1":
			if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Errorf("query Authorization = %q", got)
			}
			count := queryCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if count == 1 {
				_, _ = w.Write([]byte(`{"output":{"task_id":"task-1","task_status":"RUNNING"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"output":{"task_id":"task-1","task_status":"SUCCEEDED","results":[{"subtask_status":"SUCCEEDED","transcription_url":"` + server.URL + `/result.json"}]},"usage":{"duration":9}}`))
		case "/result.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"properties":{"original_duration_in_milliseconds":3834},
				"transcripts":[{"text":"面试官你好。候选人你好。","sentences":[
					{"begin_time":0,"end_time":1680,"text":"面试官你好。","speaker_id":0,"words":[{"begin_time":0,"end_time":500,"text":"面试官"}]},
					{"begin_time":1700,"end_time":3834,"text":"候选人你好。","speaker_id":1}
				]}]
			}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewDashScopeFileTransClient(server.URL+"/api/v1", "test-key", "qwen-audio-3.0-asr-flash-filetrans")
	client.PollInterval = time.Millisecond
	client.MaxWait = time.Second
	result, err := client.TranscribeURL(context.Background(), "https://example.com/interview.m4a")
	if err != nil {
		t.Fatalf("TranscribeURL() error = %v", err)
	}
	if result.Text != "面试官你好。候选人你好。" {
		t.Fatalf("Text = %q", result.Text)
	}
	if result.DurationMs != 3834 {
		t.Fatalf("DurationMs = %d", result.DurationMs)
	}
	if len(result.Utterances) != 2 || result.Utterances[1].StartTime != 1700 {
		t.Fatalf("Utterances = %+v", result.Utterances)
	}
	if result.Utterances[0].SpeakerID == nil || *result.Utterances[0].SpeakerID != 0 || result.Utterances[1].SpeakerID == nil || *result.Utterances[1].SpeakerID != 1 {
		t.Fatalf("SpeakerIDs = %+v", result.Utterances)
	}
	if len(result.Utterances[0].Words) != 1 || result.Utterances[0].Words[0].Text != "面试官" {
		t.Fatalf("Words = %+v", result.Utterances[0].Words)
	}
	if queryCount.Load() != 2 {
		t.Fatalf("query count = %d, want 2", queryCount.Load())
	}
}

func TestDashScopeFileTransClientReturnsSubtaskFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/services/audio/asr/transcription":
			_, _ = w.Write([]byte(`{"output":{"task_id":"task-1","task_status":"PENDING"}}`))
		case "/api/v1/tasks/task-1":
			_, _ = w.Write([]byte(`{"output":{"task_id":"task-1","task_status":"SUCCEEDED","results":[{"subtask_status":"FAILED","code":"InvalidFile","message":"unsupported audio"}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewDashScopeFileTransClient(server.URL+"/api/v1", "test-key", "qwen-audio-3.0-asr-flash-filetrans")
	client.PollInterval = time.Millisecond
	client.MaxWait = time.Second
	if _, err := client.TranscribeURL(context.Background(), "https://example.com/bad.m4a"); err == nil {
		t.Fatal("expected subtask failure")
	}
}
