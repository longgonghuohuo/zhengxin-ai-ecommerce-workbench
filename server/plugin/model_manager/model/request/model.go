package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// ModelSearch 模型搜索请求
type ModelSearch struct {
	ProviderId uint   `json:"providerId" form:"providerId"` // 服务商ID
	Name       string `json:"name" form:"name"`             // 模型名称
	ModelType  string `json:"modelType" form:"modelType"`   // 模型类型
	Status     *bool  `json:"status" form:"status"`         // 启用状态
	request.PageInfo
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
}

// CreateModelRequest 创建模型请求
type CreateModelRequest struct {
	ProviderId   uint   `json:"providerId" form:"providerId" binding:"required"` // 服务商ID
	Name         string `json:"name" form:"name" binding:"required"`             // 模型名称
	DisplayName  string `json:"displayName" form:"displayName"`                  // 展示名称
	ModelType    string `json:"modelType" form:"modelType"`                      // 模型类型
	Status       *bool  `json:"status" form:"status"`                            // 启用状态
	GroupName    string `json:"groupName" form:"groupName"`                      // 分组名称
	Vision       *bool  `json:"vision" form:"vision"`                            // 视觉能力
	WebSearch    *bool  `json:"webSearch" form:"webSearch"`                      // 联网搜索
	FunctionCall *bool  `json:"functionCall" form:"functionCall"`                // 工具调用
	Reasoning    *bool  `json:"reasoning" form:"reasoning"`                      // 推理能力
	Modalities   string `json:"modalities" form:"modalities"`                    // 支持模态(text,image,video)，逗号分隔
	// 计费单价
	InputPrice  float64 `json:"inputPrice" form:"inputPrice"`   // 输入价(元/百万token)
	OutputPrice float64 `json:"outputPrice" form:"outputPrice"` // 输出价(元/百万token)
	HourPrice   float64 `json:"hourPrice" form:"hourPrice"`     // 每小时价(元/小时, asr)
	ImagePrice  float64 `json:"imagePrice" form:"imagePrice"`   // 每张价(元/张, image)
	SecondPrice float64 `json:"secondPrice" form:"secondPrice"` // 每秒价(元/秒, video/digital_human)
	PagePrice   float64 `json:"pagePrice" form:"pagePrice"`     // 每页价(元/页, doc_parse)
}

// UpdateModelRequest 更新模型请求
type UpdateModelRequest struct {
	ID           uint   `json:"ID" form:"ID" binding:"required"`                 // ID
	ProviderId   uint   `json:"providerId" form:"providerId" binding:"required"` // 服务商ID
	Name         string `json:"name" form:"name" binding:"required"`             // 模型名称
	DisplayName  string `json:"displayName" form:"displayName"`                  // 展示名称
	ModelType    string `json:"modelType" form:"modelType"`                      // 模型类型
	Status       *bool  `json:"status" form:"status"`                            // 启用状态
	GroupName    string `json:"groupName" form:"groupName"`                      // 分组名称
	Vision       *bool  `json:"vision" form:"vision"`                            // 视觉能力
	WebSearch    *bool  `json:"webSearch" form:"webSearch"`                      // 联网搜索
	FunctionCall *bool  `json:"functionCall" form:"functionCall"`                // 工具调用
	Reasoning    *bool  `json:"reasoning" form:"reasoning"`                      // 推理能力
	Modalities   string `json:"modalities" form:"modalities"`                    // 支持模态(text,image,video)，逗号分隔
	// 计费单价
	InputPrice  float64 `json:"inputPrice" form:"inputPrice"`   // 输入价(元/百万token)
	OutputPrice float64 `json:"outputPrice" form:"outputPrice"` // 输出价(元/百万token)
	HourPrice   float64 `json:"hourPrice" form:"hourPrice"`     // 每小时价(元/小时, asr)
	ImagePrice  float64 `json:"imagePrice" form:"imagePrice"`   // 每张价(元/张, image)
	SecondPrice float64 `json:"secondPrice" form:"secondPrice"` // 每秒价(元/秒, video/digital_human)
	PagePrice   float64 `json:"pagePrice" form:"pagePrice"`     // 每页价(元/页, doc_parse)
}

// AllModelSearch 获取所有启用模型的搜索条件
type AllModelSearch struct {
	ModelType string `json:"modelType" form:"modelType"` // 模型类型筛选
}

// SetTypeStatusRequest 按服务商+模型类型批量启停请求
// 用于「某服务商在某个模态(文本/图片/视频...)下整体启用或停用」，
// 互不影响其它模态——避免一个全局开关把该服务商所有模态一起关掉。
type SetTypeStatusRequest struct {
	ProviderId uint   `json:"providerId" form:"providerId" binding:"required"` // 服务商ID
	ModelType  string `json:"modelType" form:"modelType" binding:"required"`   // 模型类型: llm/embedding/image/video/music/asr/rerank
	Status     bool   `json:"status" form:"status"`                            // 目标启用状态
}

// SetDefaultRequest 设置默认模型请求
type SetDefaultRequest struct {
	Key     string `json:"key" form:"key" binding:"required"`         // 配置键: llm, embedding
	ModelId uint   `json:"modelId" form:"modelId" binding:"required"` // 模型ID
}
