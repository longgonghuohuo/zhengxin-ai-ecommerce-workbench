package response

import (
	"time"
)

// ChunkResponse represents the response structure for a document chunk
type ChunkResponse struct {
	ID         uint                   // Chunk ID
	CreatedAt  time.Time              // Creation Time
	UpdatedAt  time.Time              // Update Time
	DocumentID uint                   `json:"documentID"` // Document ID
	Content    string                 `json:"content"`    // Chunk content
	VectorID   string                 `json:"vectorID"`   // Vector ID
	StartIdx   int                    `json:"startIDx"`   // Start index in document
	EndIdx     int                    `json:"endIDx"`     // End index in document
	TokenCount int                    `json:"tokenCount"` // Token count
	Metadata   map[string]interface{} `json:"metadata"`   // Metadata
}

// ChunkDocumentResult 文档块结果
type ChunkDocumentResult struct {
	ChunkID    int64   `json:"chunkID"`    // 所属文档块ID
	DocumentID uint    `json:"documentID"` // 所属文档ID
	Content    string  `json:"content"`    // 块内容
	Total      int     `json:"total"`      // 字符数
	Score      float64 `json:"score"`      // 相似度
}
