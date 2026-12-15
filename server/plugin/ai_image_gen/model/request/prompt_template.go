package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// MaterialSlot 按角色分槽的素材。
// Urls 为直接上传的图；SubjectIDs 从主体库引用（会带出该主体的全部参照图与还原要求）。
// 角色决定最终 imageUrls 的排列顺序，用户上传顺序不再影响提示词里的「图N」指代。
type MaterialSlot struct {
	Role       string   `json:"role" binding:"required,max=64"` // product/reference/base/previous/mood/model/supplement/logo
	Urls       []string `json:"urls" binding:"max=20"`
	SubjectIDs []uint   `json:"subjectIds" binding:"max=20"`
}

// AssemblePromptRequest 提示词装配请求（预览用；生成时同结构内嵌在生成请求里）。
type AssemblePromptRequest struct {
	TemplateID uint              `json:"templateId"`                 // >0 时以该模板内容为正文
	Prompt     string            `json:"prompt" binding:"max=20000"` // 无模板时为正文；有模板时作为补充要求
	Vars       map[string]string `json:"vars"`                       // 模板 {{占位符}} 取值
	Materials  []MaterialSlot    `json:"materials" binding:"max=10"`
}

// CreatePromptTemplateRequest 创建提示词模板请求
type CreatePromptTemplateRequest struct {
	Title       string `json:"title" binding:"required,max=200"`
	Description string `json:"description" binding:"max=2000"`
	Content     string `json:"content" binding:"required,max=20000"`
	Category    string `json:"category" binding:"max=64"`
	Sort        int    `json:"sort"`
}

// UpdatePromptTemplateRequest 更新提示词模板请求
type UpdatePromptTemplateRequest struct {
	ID          uint   `json:"id" binding:"required"`
	Title       string `json:"title" binding:"required,max=200"`
	Description string `json:"description" binding:"max=2000"`
	Content     string `json:"content" binding:"required,max=20000"`
	Category    string `json:"category" binding:"max=64"`
	Sort        int    `json:"sort"`
}

// PromptTemplateSearch 提示词模板搜索
type PromptTemplateSearch struct {
	request.PageInfo
	Keyword  string `json:"keyword" form:"keyword"`
	Category string `json:"category" form:"category"`
}
