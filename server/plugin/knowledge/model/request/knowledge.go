package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateKnowledgeBase创建知识库请求
type CreateKnowledgeBase struct {
	Name            string `json:"name" binding:"required"` // 知识库名称
	Description     string `json:"description"`             // 知识库描述
	Tags            string `json:"tags"`
	Status          *int   `json:"status"`
	ContentType     string `json:"contentType"`
	VisibilityScope string `json:"visibilityScope"`
}

// UpdateKnowledgeBase 更新知识库请求
type UpdateKnowledgeBase struct {
	ID              uint    `json:"id" binding:"required"` // 知识库ID
	Name            string  `json:"name"`                  // 知识库名称
	Description     string  `json:"description"`           // 知识库描述
	Tags            string  `json:"tags"`
	Status          *int    `json:"status"`
	ContentType     *string `json:"contentType"`
	VisibilityScope *string `json:"visibilityScope"`
}

type KnowledgeBaseSearch struct {
	request.PageInfo
	Name        string `json:"name" form:"name"`               // 知识库名称
	Tags        string `json:"tags" form:"tags"`               // 标签
	ContentType string `json:"contentType" form:"contentType"` // 内容类型
}

// CreateDocumentRequest 创建文档请求
type CreateDocumentRequest struct {
	KnowledgeBaseID uint                   `json:"knowledge_base_id" binding:"required"` // 所属知识库ID
	Title           string                 `json:"title" binding:"required"`             // 文档标题
	Content         string                 `json:"content"`                              // 文档内容
	FileType        string                 `json:"file_type"`
	FilePath        string                 `json:"file_path"`
	ChunkSize       int                    `json:"chunk_size"`    // 分块大小
	ChunkOverlap    int                    `json:"chunk_overlap"` // 分块重叠
	Metadata        map[string]interface{} `json:"metadata"`      // 元数据
}

// IdsReq 批量ID请求
type IdsReq struct {
	Ids []uint `json:"ids" binding:"required"` // ID列表
}
type RetrieveRequest struct {
	Query            string  `json:"query" form:"query"`                       // 搜索内容
	TopK             int     `json:"topK" form:"topK"`                         // 返回结果数量
	ScoreThreshold   float64 `json:"scoreThreshold"`                           // 相似度阈值
	KnowledgeBaseIDs []uint  `json:"knowledgeBaseIDs" form:"knowledgeBaseIDs"` // 知识库ID
}
