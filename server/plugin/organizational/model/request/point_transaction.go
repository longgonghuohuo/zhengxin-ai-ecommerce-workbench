package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

type PointTransactionSearch struct {
	StartCreatedAt  *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt    *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	OrgNodeId       *uint      `json:"orgNodeId" form:"orgNodeId"`
	TransactionType *string    `json:"transactionType" form:"transactionType"`
	OperatorId      *string    `json:"operatorId" form:"operatorId"` // 按操作者过滤(查看某成员的积分记录)
	request.PageInfo
}

// PointsRequest 积分操作请求结构体（金额单位：分）
type PointsRequest struct {
	OrgNodeId       uint   `json:"orgNodeId" binding:"required"`       // 组织节点ID
	Points          int    `json:"points" binding:"required,min=1"`    // 金额（分，必须为正数）
	TransactionType string `json:"transactionType" binding:"required"` // 交易类型
	Remarks         string `json:"remarks"`                            // 备注
	OperatorID      uint   `json:"operatorId" binding:"required"`      // 操作者ID
	OperatorType    string `json:"operatorType"`                       // 操作者类型（可选，默认为"plugin"）
	Source          string `json:"source" binding:"required"`          // 来源
	RelatedOrderId  string `json:"relatedOrderId"`                     // 相关订单ID（可选）
	// 消费明细（可选，扣费时填写，前端账单可展开查看「什么模型、多少 token/张/秒、多少钱」）
	ModelName    string  `json:"modelName"`    // 模型名
	InputTokens  int     `json:"inputTokens"`  // 输入 token（LLM）
	OutputTokens int     `json:"outputTokens"` // 输出 token（LLM）
	CachedTokens int     `json:"cachedTokens"` // 输入中缓存命中的 token（LLM，已含在 InputTokens 内，按折扣价计费）
	Quantity     float64 `json:"quantity"`     // 通用用量（张/秒/小时/token）
	Unit         string  `json:"unit"`         // 用量单位：token/image/second/hour
}

// SystemPointsRequest 系统级积分操作请求结构体
type SystemPointsRequest struct {
	OrgNodeId  uint   `json:"orgNodeId" binding:"required"`    // 组织节点ID
	Points     int    `json:"points" binding:"required,min=1"` // 积分数量
	Remarks    string `json:"remarks"`                         // 备注
	OperatorID uint   `json:"operatorId" binding:"required"`   // 操作者ID（系统管理员）
}
