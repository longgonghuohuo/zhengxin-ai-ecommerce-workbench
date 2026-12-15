package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateSubjectRequest 创建主体请求
type CreateSubjectRequest struct {
	Name      string   `json:"name" binding:"required,max=200"` // 主体名称
	CoverURL  string   `json:"coverUrl" binding:"max=4096"`     // 白底/正面主图URL
	Images    []string `json:"images" binding:"max=20"`         // 多角度参照图URL列表(含主图)
	Notes     string   `json:"notes" binding:"max=10000"`       // 还原要求/规格
	GenPrompt string   `json:"genPrompt" binding:"max=20000"`   // 默认生成提示词
}

// UpdateSubjectRequest 更新主体请求
type UpdateSubjectRequest struct {
	ID        uint     `json:"ID" binding:"required"` // 主体ID
	Name      string   `json:"name" binding:"required,max=200"`
	CoverURL  string   `json:"coverUrl" binding:"max=4096"`
	Images    []string `json:"images" binding:"max=20"`
	Notes     string   `json:"notes" binding:"max=10000"`
	GenPrompt string   `json:"genPrompt" binding:"max=20000"`
	Status    int      `json:"status"` // 1启用 2归档(0=不改)
}

// SubjectSearchRequest 主体列表查询请求
type SubjectSearchRequest struct {
	request.PageInfo
	Keyword string `json:"keyword" form:"keyword"` // 关键词(名称/备注)
	Status  int    `json:"status" form:"status"`   // 状态过滤(0=全部)
}
