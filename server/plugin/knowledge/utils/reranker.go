package utils

import (
	"context"
	"fmt"
	"math"
	"sort"

	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

var rerankDocuments = func(
	ctx context.Context,
	query string,
	documents []external_api.RerankDocument,
) ([]float64, bool, error) {
	return (mmService.RerankService{}).RerankIfConfigured(ctx, query, documents)
}

func rerankCandidateLimit(topK int) int {
	if topK <= 0 {
		return topK
	}
	const (
		candidateMultiplier = 4
		maxCandidates       = 100
	)
	if topK >= maxCandidates {
		return topK
	}
	limit := topK * candidateMultiplier
	if limit > maxCandidates {
		return maxCandidates
	}
	return limit
}

func rerankChunkSearchResults(
	ctx context.Context,
	query string,
	results []ChunkSearchResult,
	topK int,
) ([]ChunkSearchResult, error) {
	if len(results) == 0 {
		return make([]ChunkSearchResult, 0), nil
	}

	documents := make([]external_api.RerankDocument, 0, len(results))
	for _, result := range results {
		documents = append(documents, external_api.RerankDocument{
			Content: result.Content,
		})
	}
	scores, applied, err := rerankDocuments(ctx, query, documents)
	if err != nil {
		return nil, fmt.Errorf("重排文档候选失败: %w", err)
	}
	if !applied {
		return trimChunkResults(results, topK), nil
	}
	if err := validateRerankScores(scores, len(results)); err != nil {
		return nil, err
	}

	type rankedChunk struct {
		result        ChunkSearchResult
		rerankScore   float64
		originalScore float64
	}
	ranked := make([]rankedChunk, 0, len(results))
	for i, result := range results {
		ranked = append(ranked, rankedChunk{
			result:        result,
			rerankScore:   scores[i],
			originalScore: result.Score,
		})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].rerankScore == ranked[j].rerankScore {
			if ranked[i].originalScore == ranked[j].originalScore {
				return ranked[i].result.ID > ranked[j].result.ID
			}
			return ranked[i].originalScore > ranked[j].originalScore
		}
		return ranked[i].rerankScore > ranked[j].rerankScore
	})

	limit := normalizedResultLimit(topK, len(ranked))
	output := make([]ChunkSearchResult, 0, limit)
	for i := 0; i < limit; i++ {
		item := ranked[i].result
		item.Score = ranked[i].rerankScore
		output = append(output, item)
	}
	return output, nil
}

func rerankQaQuestionSearchResults(
	ctx context.Context,
	query string,
	results []QaQuestionSearchResult,
	topK int,
) ([]QaQuestionSearchResult, error) {
	if len(results) == 0 {
		return make([]QaQuestionSearchResult, 0), nil
	}

	documents := make([]external_api.RerankDocument, 0, len(results))
	for _, result := range results {
		documents = append(documents, external_api.RerankDocument{
			Content: result.Question,
		})
	}
	scores, applied, err := rerankDocuments(ctx, query, documents)
	if err != nil {
		return nil, fmt.Errorf("重排 QA 候选失败: %w", err)
	}
	if !applied {
		return trimQaResults(results, topK), nil
	}
	if err := validateRerankScores(scores, len(results)); err != nil {
		return nil, err
	}

	type rankedQuestion struct {
		result        QaQuestionSearchResult
		rerankScore   float64
		originalScore float64
	}
	ranked := make([]rankedQuestion, 0, len(results))
	for i, result := range results {
		ranked = append(ranked, rankedQuestion{
			result:        result,
			rerankScore:   scores[i],
			originalScore: result.Score,
		})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].rerankScore == ranked[j].rerankScore {
			if ranked[i].originalScore == ranked[j].originalScore {
				return ranked[i].result.ID > ranked[j].result.ID
			}
			return ranked[i].originalScore > ranked[j].originalScore
		}
		return ranked[i].rerankScore > ranked[j].rerankScore
	})

	limit := normalizedResultLimit(topK, len(ranked))
	output := make([]QaQuestionSearchResult, 0, limit)
	for i := 0; i < limit; i++ {
		item := ranked[i].result
		item.Score = ranked[i].rerankScore
		output = append(output, item)
	}
	return output, nil
}

func validateRerankScores(scores []float64, expected int) error {
	if len(scores) != expected {
		return fmt.Errorf(
			"重排分数数量不匹配: got=%d want=%d",
			len(scores),
			expected,
		)
	}
	for i, score := range scores {
		if math.IsNaN(score) || math.IsInf(score, 0) {
			return fmt.Errorf("第 %d 个重排分数不是有限数值", i+1)
		}
		if score < 0 || score > 1 {
			return fmt.Errorf("第 %d 个重排分数超出 [0,1] 范围", i+1)
		}
	}
	return nil
}

func normalizedResultLimit(topK, size int) int {
	if topK <= 0 || topK > size {
		return size
	}
	return topK
}

func trimChunkResults(results []ChunkSearchResult, topK int) []ChunkSearchResult {
	limit := normalizedResultLimit(topK, len(results))
	output := make([]ChunkSearchResult, limit)
	copy(output, results[:limit])
	return output
}

func trimQaResults(results []QaQuestionSearchResult, topK int) []QaQuestionSearchResult {
	limit := normalizedResultLimit(topK, len(results))
	output := make([]QaQuestionSearchResult, limit)
	copy(output, results[:limit])
	return output
}
