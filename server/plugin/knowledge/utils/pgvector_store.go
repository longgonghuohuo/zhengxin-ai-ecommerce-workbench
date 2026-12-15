package utils

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/cloudwego/eino/components/embedding"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/pgvector/pgvector-go"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// VectorStore pgvector向量存储管理器
type VectorStore struct {
	DB       *gorm.DB
	Embedder embedding.Embedder
}

var newVectorStore = NewVectorStore

// GetVectorStore resolves a fresh embedder-backed store so a corrected or
// changed model configuration takes effect without restarting the process.
func GetVectorStore(ctx context.Context) (*VectorStore, error) {
	return newVectorStore(ctx)
}

// NewVectorStore 创建VectorStore实例
func NewVectorStore(ctx context.Context) (*VectorStore, error) {
	embedder, err := GetEmbedder(ctx)
	if err != nil {
		return nil, fmt.Errorf("获取Embedder失败: %v", err)
	}

	return &VectorStore{
		DB:       global.GVA_DB,
		Embedder: embedder,
	}, nil
}

// EmbedText 将单个文本转换为pgvector.Vector
func (v *VectorStore) EmbedText(ctx context.Context, text string) (pgvector.Vector, error) {
	if text == "" {
		return pgvector.Vector{}, fmt.Errorf("文本不能为空")
	}

	embeddings, err := v.Embedder.EmbedStrings(ctx, []string{text})
	if err != nil {
		return pgvector.Vector{}, fmt.Errorf("向量化失败: %v", err)
	}

	if len(embeddings) == 0 {
		return pgvector.Vector{}, fmt.Errorf("未返回向量数据")
	}

	// 将float64转换为float32
	float32Vec := make([]float32, len(embeddings[0]))
	for i, v := range embeddings[0] {
		float32Vec[i] = float32(v)
	}

	return pgvector.NewVector(float32Vec), nil
}

// EmbedTexts 批量将文本转换为pgvector.Vector
func (v *VectorStore) EmbedTexts(ctx context.Context, texts []string) ([]pgvector.Vector, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("文本列表不能为空")
	}

	// 与可靠向量客户端使用同一批量上限，避免大请求在上游长时间超时。
	const batchSize = embeddingBatchSize
	totalTexts := len(texts)
	allVectors := make([]pgvector.Vector, totalTexts)

	// 分批处理向量化
	for i := 0; i < totalTexts; i += batchSize {
		end := i + batchSize
		if end > totalTexts {
			end = totalTexts
		}

		batchTexts := texts[i:end]
		batchEmbeddings, err := v.Embedder.EmbedStrings(ctx, batchTexts)
		if err != nil {
			return nil, fmt.Errorf("批量向量化失败: %v", err)
		}

		// 转换并存储结果
		for j, emb := range batchEmbeddings {
			float32Vec := make([]float32, len(emb))
			for k, val := range emb {
				float32Vec[k] = float32(val)
			}
			allVectors[i+j] = pgvector.NewVector(float32Vec)
		}
	}

	return allVectors, nil
}

// ChunkSearchResult Chunk搜索结果
type ChunkSearchResult struct {
	ID              uint    `json:"id"`
	DocumentID      uint    `json:"documentID"`
	Content         string  `json:"content"`
	KnowledgeBaseID uint    `json:"knowledgeBaseID"`
	Score           float64 `json:"score"`
	VectorScore     float64 `json:"vectorScore"`
	TextScore       float64 `json:"textScore"`
}

type QaQuestionSearchResult struct {
	ID              uint    `json:"id"`
	QaItemID        uint    `json:"qaItemID"`
	Question        string  `json:"question"`
	KnowledgeBaseID uint    `json:"knowledgeBaseID"`
	Score           float64 `json:"score"`
	VectorScore     float64 `json:"vectorScore"`
	TextScore       float64 `json:"textScore"`
}

func getHybridSearchWeights(query string) (vectorWeight float64, textWeight float64) {
	vectorWeight = 0.35
	textWeight = 0.65
	if len([]rune(query)) < 4 {
		vectorWeight = 0.15
		textWeight = 0.85
	}
	return vectorWeight, textWeight
}

// SearchChunks 在Chunk表中执行混合检索
func (v *VectorStore) SearchChunks(ctx context.Context, query string, kbIDs []uint, topK int, threshold float64) ([]ChunkSearchResult, error) {
	if query == "" {
		return nil, fmt.Errorf("查询内容不能为空")
	}
	if len(kbIDs) == 0 {
		return nil, fmt.Errorf("知识库ID列表不能为空")
	}

	queryVec, err := v.EmbedText(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询向量化失败: %v", err)
	}

	vectorWeight, textWeight := getHybridSearchWeights(query)
	candidateTopK := rerankCandidateLimit(topK)

	var results []ChunkSearchResult
	searchSQL := `
		WITH candidates AS (
			SELECT
				id,
				document_id,
				content,
				knowledge_base_id,
				(1.0 - (embedding <=> @query_vec)) AS vector_score,
				(
					CASE WHEN content ILIKE @query_like THEN 1.2 ELSE 0 END +
					COALESCE(similarity(content, @query_text), 0) * 0.6 +
					COALESCE(ts_rank_cd(content_tsvector, websearch_to_tsquery('simple', @query_text)), 0) * 0.4
				) AS text_score
			FROM kb_chunks
			WHERE knowledge_base_id IN @kb_ids
				AND deleted_at IS NULL
		)
		SELECT
			id,
			document_id,
			content,
			knowledge_base_id,
			vector_score,
			text_score,
			(vector_score * @vector_weight + text_score * @text_weight) AS score
		FROM candidates
		WHERE vector_score >= @threshold OR text_score > 0
		ORDER BY score DESC, text_score DESC, vector_score DESC, id DESC
		LIMIT @top_k
	`

	err = v.DB.WithContext(ctx).Raw(searchSQL,
		sql.Named("query_vec", queryVec),
		sql.Named("query_text", query),
		sql.Named("query_like", "%"+query+"%"),
		sql.Named("kb_ids", kbIDs),
		sql.Named("threshold", threshold),
		sql.Named("vector_weight", vectorWeight),
		sql.Named("text_weight", textWeight),
		sql.Named("top_k", candidateTopK),
	).Scan(&results).Error
	if err != nil {
		global.GVA_LOG.Error("混合检索Chunk失败", zap.Error(err))
		return nil, fmt.Errorf("搜索失败: %v", err)
	}
	reranked, err := rerankChunkSearchResults(ctx, query, results, topK)
	if err != nil {
		global.GVA_LOG.Error(
			"重排Chunk检索结果失败",
			zap.Error(err),
			zap.Uints("knowledgeBaseIDs", kbIDs),
			zap.Int("candidateCount", len(results)),
		)
		return nil, fmt.Errorf("重排搜索结果失败: %w", err)
	}
	return reranked, nil
}

func (v *VectorStore) SearchQaQuestions(ctx context.Context, query string, kbIDs []uint, topK int, threshold float64) ([]QaQuestionSearchResult, error) {
	if query == "" {
		return nil, fmt.Errorf("查询内容不能为空")
	}
	if len(kbIDs) == 0 {
		return nil, fmt.Errorf("知识库ID列表不能为空")
	}

	queryVec, err := v.EmbedText(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询向量化失败: %v", err)
	}

	vectorWeight, textWeight := getHybridSearchWeights(query)
	candidateTopK := rerankCandidateLimit(topK)

	var results []QaQuestionSearchResult
	searchSQL := `
		WITH candidates AS (
			SELECT
				id,
				qa_item_id,
				question,
				knowledge_base_id,
				(1.0 - (embedding <=> @query_vec)) AS vector_score,
				(
					CASE WHEN question ILIKE @query_like THEN 1.2 ELSE 0 END +
					COALESCE(similarity(question, @query_text), 0) * 0.6 +
					COALESCE(ts_rank_cd(question_tsvector, websearch_to_tsquery('simple', @query_text)), 0) * 0.4
				) AS text_score
			FROM kb_qa_questions
			WHERE knowledge_base_id IN @kb_ids
				AND deleted_at IS NULL
		)
		SELECT
			id,
			qa_item_id,
			question,
			knowledge_base_id,
			vector_score,
			text_score,
			(vector_score * @vector_weight + text_score * @text_weight) AS score
		FROM candidates
		WHERE vector_score >= @threshold OR text_score > 0
		ORDER BY score DESC, text_score DESC, vector_score DESC, id DESC
		LIMIT @top_k
	`

	err = v.DB.WithContext(ctx).Raw(searchSQL,
		sql.Named("query_vec", queryVec),
		sql.Named("query_text", query),
		sql.Named("query_like", "%"+query+"%"),
		sql.Named("kb_ids", kbIDs),
		sql.Named("threshold", threshold),
		sql.Named("vector_weight", vectorWeight),
		sql.Named("text_weight", textWeight),
		sql.Named("top_k", candidateTopK),
	).Scan(&results).Error
	if err != nil {
		global.GVA_LOG.Error("混合检索QA问题失败", zap.Error(err))
		return nil, fmt.Errorf("搜索失败: %v", err)
	}
	reranked, err := rerankQaQuestionSearchResults(ctx, query, results, topK)
	if err != nil {
		global.GVA_LOG.Error(
			"重排QA检索结果失败",
			zap.Error(err),
			zap.Uints("knowledgeBaseIDs", kbIDs),
			zap.Int("candidateCount", len(results)),
		)
		return nil, fmt.Errorf("重排搜索结果失败: %w", err)
	}
	return reranked, nil
}
