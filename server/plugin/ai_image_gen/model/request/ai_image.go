package request

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

// CreateAiImageRequest 创建AI图片生成任务请求
type CreateAiImageRequest struct {
	ModelID     uint     `json:"modelId"`                                       // model_manager 模型ID(新客户端必传；0兼容旧客户端)
	Model       string   `json:"model" binding:"required,max=128"`              // 模型名称
	Action      string   `json:"action" binding:"required,oneof=generate edit"` // 操作类型(generate/edit)
	Prompt      string   `json:"prompt" binding:"required,max=20000"`           // 提示词
	ImageUrls   []string `json:"imageUrls" binding:"max=10"`                    // 原始图片URL列表(edit模式必填)
	AspectRatio string   `json:"aspectRatio" binding:"required,max=32"`         // 宽高比
	MaskBase64  string   `json:"maskBase64" binding:"max=16000000"`             // 局部编辑遮罩(base64,可选)
	BizRef      string   `json:"bizRef" binding:"max=256"`                      // 业务来源标识(可选,用于按来源过滤生成历史)
	// PrivateContent 仅供可信的服务端调用方启用，客户端 JSON 无法设置。
	// 启用后任务表、响应、通知、积分备注与异步错误均不得保留提示词或上游原始错误。
	PrivateContent bool `json:"-" form:"-"`
}

// BatchCreateAiImageRequest 批量创建AI图片生成任务请求
type BatchCreateAiImageRequest struct {
	ModelID     uint     `json:"modelId"`
	Model       string   `json:"model" binding:"required,max=128"`
	Action      string   `json:"action" binding:"required,oneof=generate edit"`
	Prompt      string   `json:"prompt" binding:"required,max=20000"`
	ImageUrls   []string `json:"imageUrls" binding:"required,min=1,max=20"`
	AspectRatio string   `json:"aspectRatio" binding:"required,max=32"`
	MaskBase64  string   `json:"maskBase64" binding:"max=16000000"`
}

// AiImageSearchRequest AI图片生成任务查询请求
type AiImageSearchRequest struct {
	request.PageInfo
	Keyword string `json:"keyword" form:"keyword"` // 关键词(搜索提示词)
	Model   string `json:"model" form:"model"`     // 模型名称
	Action  string `json:"action" form:"action"`   // 操作类型
	Status  string `json:"status" form:"status"`   // 状态
	BizRef  string `json:"bizRef" form:"bizRef"`   // 业务来源标识(只看某来源的生成历史)
}

// GetAiImageRequest 获取单个任务请求
type GetAiImageRequest struct {
	ID uint `json:"id" form:"id" binding:"required"` // 任务ID
}

// DeleteAiImageRequest 删除任务请求
type DeleteAiImageRequest struct {
	ID uint `json:"id" form:"id" binding:"required"` // 任务ID
}
