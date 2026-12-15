package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// GetDocumentListRequest 获取文档列表请求
type GetDocumentListRequest struct {
	request.PageInfo
	KnowledgeBaseID uint   `form:"knowledgeBaseID"` // 知识库ID
	Status          int    `form:"status"`          // 处理状态
	Title           string `form:"title"`           // 文档名称
}

// DeleteDocumentRequest 删除文档请求
type DeleteDocumentRequest struct {
	ID uint `uri:"id" binding:"required"` // 文档ID
}

// GetDocumentDetailRequest 获取文档详情请求
type GetDocumentDetailRequest struct {
	ID uint `uri:"id" binding:"required"` // 文档ID
}

// BatchDeleteDocumentsRequest 批量删除文档请求
type BatchDeleteDocumentsRequest struct {
	DocumentIDs []uint `json:"documentIDs" binding:"required"` // 文档ID列表
}

// GetDocumentChunksListRequest 获取文档分块列表请求
type GetDocumentChunksListRequest struct {
	request.PageInfo
	ID uint `uri:"id" binding:"required"` // 文档ID
}

// DeleteChunkRequest 删除文档分块请求
type DeleteChunkRequest struct {
	ChunkID uint `json:"chunkID" binding:"required"` // 分块ID
}

// SplitterConfig 切割器配置
type SplitterConfig struct {
	Type             string   `json:"type"`             // 切割器类型
	ChunkSize        int      `json:"chunkSize"`        // 块大小
	OverlapSize      int      `json:"overlapSize"`      // 重叠大小
	CustomSeparators []string `json:"customSeparators"` // 自定义分隔符
}

// UploadDocument 上传文档请求
type UploadDocument struct {
	FileUrls        []string       `json:"fileUrls" binding:"required"`
	KnowledgeBaseID uint           `json:"knowledgeBaseID" binding:"required"`
	SplitterConfig  SplitterConfig `json:"splitterConfig"` // 切割配置
}

// SplitterPreset 切割器预设配置
type SplitterPreset struct {
	Type        string   `json:"type"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	ChunkSize   int      `json:"chunkSize"`
	OverlapSize int      `json:"overlapSize"`
	Separators  []string `json:"separators"`
	Recommended []string `json:"recommended"` // 推荐文档类型
}

// ReprocessDocumentRequest 重新处理文档请求
type ReprocessDocumentRequest struct {
	ID uint `uri:"id" binding:"required"` // 文档ID
}
