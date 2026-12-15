package utils

import (
	"context"
	"errors"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

func TestRerankCandidateLimitExpandsRecallPool(t *testing.T) {
	if got := rerankCandidateLimit(5); got != 20 {
		t.Fatalf("rerankCandidateLimit(5) = %d, want 20", got)
	}
	if got := rerankCandidateLimit(50); got != 100 {
		t.Fatalf("rerankCandidateLimit(50) = %d, want capped 100", got)
	}
	if got := rerankCandidateLimit(150); got != 150 {
		t.Fatalf("rerankCandidateLimit(150) = %d, want 150", got)
	}
}

func TestRerankChunkSearchResultsOrdersByProviderScore(t *testing.T) {
	previous := rerankDocuments
	t.Cleanup(func() {
		rerankDocuments = previous
	})
	rerankDocuments = func(
		_ context.Context,
		query string,
		documents []external_api.RerankDocument,
	) ([]float64, bool, error) {
		if query != "which answer" {
			t.Errorf("query = %q", query)
		}
		if len(documents) != 3 ||
			documents[0].Content != "first" ||
			documents[1].Content != "second" ||
			documents[2].Content != "third" {
			t.Errorf("documents = %+v", documents)
		}
		return []float64{0.2, 0.95, 0.7}, true, nil
	}

	results, err := rerankChunkSearchResults(
		context.Background(),
		"which answer",
		[]ChunkSearchResult{
			{ID: 1, Content: "first", Score: 0.9},
			{ID: 2, Content: "second", Score: 0.8},
			{ID: 3, Content: "third", Score: 0.7},
		},
		2,
	)
	if err != nil {
		t.Fatalf("rerankChunkSearchResults() error = %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].ID != 2 || results[0].Score != 0.95 ||
		results[1].ID != 3 || results[1].Score != 0.7 {
		t.Fatalf("unexpected reranked results: %+v", results)
	}
}

func TestRerankChunkSearchResultsReturnsConfiguredProviderError(t *testing.T) {
	previous := rerankDocuments
	t.Cleanup(func() {
		rerankDocuments = previous
	})
	wantErr := errors.New("upstream unavailable")
	rerankDocuments = func(
		context.Context,
		string,
		[]external_api.RerankDocument,
	) ([]float64, bool, error) {
		return nil, true, wantErr
	}

	_, err := rerankChunkSearchResults(
		context.Background(),
		"query",
		[]ChunkSearchResult{{ID: 1, Content: "candidate"}},
		1,
	)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestRerankChunkSearchResultsRejectsOutOfRangeProviderScores(t *testing.T) {
	previous := rerankDocuments
	t.Cleanup(func() {
		rerankDocuments = previous
	})
	rerankDocuments = func(
		context.Context,
		string,
		[]external_api.RerankDocument,
	) ([]float64, bool, error) {
		return []float64{1.2, 1.1}, true, nil
	}

	_, err := rerankChunkSearchResults(
		context.Background(),
		"query",
		[]ChunkSearchResult{
			{ID: 1, Content: "first"},
			{ID: 2, Content: "second"},
		},
		2,
	)
	if err == nil {
		t.Fatal("expected out-of-range rerank score to fail")
	}
}

func TestRerankChunkSearchResultsPreservesOrderWhenNotConfigured(t *testing.T) {
	previous := rerankDocuments
	t.Cleanup(func() {
		rerankDocuments = previous
	})
	rerankDocuments = func(
		context.Context,
		string,
		[]external_api.RerankDocument,
	) ([]float64, bool, error) {
		return nil, false, nil
	}

	input := []ChunkSearchResult{
		{ID: 1, Content: "first", Score: 0.9},
		{ID: 2, Content: "second", Score: 0.8},
	}
	results, err := rerankChunkSearchResults(
		context.Background(),
		"query",
		input,
		1,
	)
	if err != nil {
		t.Fatalf("rerankChunkSearchResults() error = %v", err)
	}
	if len(results) != 1 || results[0].ID != 1 || results[0].Score != 0.9 {
		t.Fatalf("unexpected results: %+v", results)
	}
	if len(input) != 2 || input[0].Score != 0.9 {
		t.Fatalf("input was mutated: %+v", input)
	}
}

func TestRerankQaQuestionSearchResultsOrdersByProviderScore(t *testing.T) {
	previous := rerankDocuments
	t.Cleanup(func() {
		rerankDocuments = previous
	})
	rerankDocuments = func(
		_ context.Context,
		_ string,
		documents []external_api.RerankDocument,
	) ([]float64, bool, error) {
		if len(documents) != 2 ||
			documents[0].Content != "first question" ||
			documents[1].Content != "second question" {
			t.Errorf("documents = %+v", documents)
		}
		return []float64{0.1, 0.88}, true, nil
	}

	results, err := rerankQaQuestionSearchResults(
		context.Background(),
		"query",
		[]QaQuestionSearchResult{
			{ID: 1, Question: "first question", Score: 0.9},
			{ID: 2, Question: "second question", Score: 0.8},
		},
		2,
	)
	if err != nil {
		t.Fatalf("rerankQaQuestionSearchResults() error = %v", err)
	}
	if len(results) != 2 ||
		results[0].ID != 2 || results[0].Score != 0.88 ||
		results[1].ID != 1 || results[1].Score != 0.1 {
		t.Fatalf("unexpected reranked QA results: %+v", results)
	}
}
