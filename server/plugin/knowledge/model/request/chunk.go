package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// UpdateChunkRequest 更新文档块请求
type UpdateChunkRequest struct {
	ID       uint                   `json:"ID" binding:"required"` // 文档块ID
	Content  string                 `json:"content"`               // 文档块内容
	Metadata map[string]interface{} `json:"metadata"`              // 文档块元数据
}

// BatchDeleteChunksRequest 批量删除文档块请求
type BatchDeleteChunksRequest struct {
	ChunkIDs []uint `json:"chunkIDs"` // 文档块ID列表
}

// CreateChunkRequest 创建文档块请求
type CreateChunkRequest struct {
	DocumentID      uint   `json:"documentID" form:"documentID"`                              // 所属文档ID，可选
	KnowledgeBaseID uint   `json:"knowledgeBaseID" form:"knowledgeBaseID" binding:"required"` // 所属知识库ID
	Content         string `json:"content" binding:"required"`                                // 文档块内容
}

// BatchCreateChunkRequest 批量创建文档块请求
type BatchCreateChunkRequest struct {
	Chunks []CreateChunkRequest `json:"chunks" binding:"required"` // 文档块列表
}

// GetChunkListRequest 获取文档块列表请求
type GetChunkListRequest struct {
	Content         string `json:"content" form:"content"`                 // 文档块内容，可选
	DocumentID      uint   `json:"documentID" form:"documentID"`           // 所属文档ID，可选
	KnowledgeBaseID uint   `json:"knowledgeBaseID" form:"knowledgeBaseID"` // 所属知识库ID，可选
	request.PageInfo
}
