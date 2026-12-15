package utils

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/embedding"
)

type recordingEmbedder struct {
	mu             sync.Mutex
	calls          int
	failures       int
	err            error
	current        atomic.Int32
	maxConcurrent  atomic.Int32
	requestStarted chan struct{}
	release        <-chan struct{}
}

func (f *recordingEmbedder) EmbedStrings(
	ctx context.Context,
	texts []string,
	_ ...embedding.Option,
) ([][]float64, error) {
	f.mu.Lock()
	f.calls++
	shouldFail := f.failures > 0
	if shouldFail {
		f.failures--
	}
	f.mu.Unlock()

	current := f.current.Add(1)
	defer f.current.Add(-1)
	for {
		maximum := f.maxConcurrent.Load()
		if current <= maximum || f.maxConcurrent.CompareAndSwap(maximum, current) {
			break
		}
	}
	if f.requestStarted != nil {
		f.requestStarted <- struct{}{}
	}
	if f.release != nil {
		select {
		case <-f.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if shouldFail {
		return nil, f.err
	}

	result := make([][]float64, len(texts))
	for i, text := range texts {
		result[i] = []float64{float64(len([]rune(text)))}
	}
	return result, nil
}

func (f *recordingEmbedder) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func testReliableEmbedderConfig() reliableEmbedderConfig {
	return reliableEmbedderConfig{
		BatchSize:     2,
		MaxAttempts:   3,
		MaxInputRunes: 16,
		Semaphore:     make(chan struct{}, 2),
		RetryDelay:    func(error, int) time.Duration { return 0 },
		Sleep:         sleepWithContext,
	}
}

func TestReliableEmbedderBatchesInOrderAndRetriesRateLimits(t *testing.T) {
	client := &recordingEmbedder{failures: 1, err: fmt.Errorf("429 Too Many Requests")}
	embedder := newReliableEmbedder(client, testReliableEmbedderConfig())

	result, err := embedder.EmbedStrings(context.Background(), []string{"a", "bb", "ccc", "dddd", "eeeee"})
	if err != nil {
		t.Fatalf("embed strings: %v", err)
	}
	if client.callCount() != 4 {
		t.Fatalf("calls = %d, want 4 (one retry plus three batches)", client.callCount())
	}
	if len(result) != 5 {
		t.Fatalf("embeddings = %d, want 5", len(result))
	}
	for i, vector := range result {
		if vector[0] != float64(i+1) {
			t.Fatalf("embedding %d = %v, order was not preserved", i, vector)
		}
	}
}

func TestDefaultReliableEmbedderUsesSmallProviderBatches(t *testing.T) {
	client := &recordingEmbedder{}
	embedder := newReliableEmbedder(client, defaultReliableEmbedderConfig())
	texts := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}

	result, err := embedder.EmbedStrings(context.Background(), texts)
	if err != nil {
		t.Fatalf("embed strings: %v", err)
	}
	if client.callCount() != 3 {
		t.Fatalf("provider calls = %d, want 3 batches of at most 4 inputs", client.callCount())
	}
	if len(result) != len(texts) {
		t.Fatalf("embeddings = %d, want %d", len(result), len(texts))
	}
}

func TestReliableEmbedderDoesNotRetryPermanentErrors(t *testing.T) {
	client := &recordingEmbedder{failures: 1, err: fmt.Errorf("maximum context length is 8192 tokens")}
	embedder := newReliableEmbedder(client, testReliableEmbedderConfig())

	_, err := embedder.EmbedStrings(context.Background(), []string{"valid"})
	if err == nil {
		t.Fatal("expected permanent embedding error")
	}
	if client.callCount() != 1 {
		t.Fatalf("calls = %d, permanent errors must not retry", client.callCount())
	}
}

func TestReliableEmbedderRejectsOversizedInputBeforeCallingProvider(t *testing.T) {
	client := &recordingEmbedder{}
	embedder := newReliableEmbedder(client, testReliableEmbedderConfig())

	_, err := embedder.EmbedStrings(context.Background(), []string{"这是一个明显超过本地安全字符预算的输入文本"})
	if err == nil {
		t.Fatal("expected local input budget error")
	}
	if client.callCount() != 0 {
		t.Fatalf("provider calls = %d, oversized input must be rejected locally", client.callCount())
	}
}

func TestReliableEmbedderLimitsSharedConcurrency(t *testing.T) {
	release := make(chan struct{})
	client := &recordingEmbedder{
		requestStarted: make(chan struct{}, 4),
		release:        release,
	}
	config := testReliableEmbedderConfig()
	embedder := newReliableEmbedder(client, config)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = embedder.EmbedStrings(context.Background(), []string{"one"})
		}()
	}

	for i := 0; i < cap(config.Semaphore); i++ {
		select {
		case <-client.requestStarted:
		case <-time.After(time.Second):
			t.Fatal("embedding request did not start")
		}
	}
	select {
	case <-client.requestStarted:
		t.Fatal("more embedding requests started than the semaphore permits")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	wg.Wait()
	if got := client.maxConcurrent.Load(); got > int32(cap(config.Semaphore)) {
		t.Fatalf("maximum concurrent requests = %d, want <= %d", got, cap(config.Semaphore))
	}
}
