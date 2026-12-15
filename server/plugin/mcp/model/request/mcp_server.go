package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"gorm.io/datatypes"
)

// McpServerSearch 服务配置搜索条件
type McpServerSearch struct {
	request.PageInfo
	ID             uint       `json:"id" form:"id"`                         // 主键ID
	Name           *string    `json:"name" form:"name"`                     // 服务器名称
	Status         *string    `json:"status" form:"status"`                 // 运维状态
	Type           *string    `json:"type" form:"type"`                     // 服务功能类型
	Description    *string    `json:"description" form:"description"`       // 描述信息
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"` // 开始创建时间
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`     // 结束创建时间
	ConnectionType *string    `json:"connectionType" form:"connectionType"` // 连接类型
}

// CreateMcpServerRequest 创建服务配置请求
type CreateMcpServerRequest struct {
	Name            string         `json:"name" form:"name" binding:"required"`                     // 服务名称
	Type            string         `json:"type" form:"type" binding:"required"`                     // 服务功能类型
	EndpointUrl     string         `json:"endpoint_url" form:"endpoint_url" binding:"required"`     // SSE模式: 服务访问地址
	Description     *string        `json:"description" form:"description"`                          // 描述信息
	Avatar          *string        `json:"avatar" form:"avatar"`                                    // 头像
	ConnectionType  string         `json:"connectionType" form:"connectionType" binding:"required"` // 连接类型
	Headers         datatypes.JSON `json:"headers" form:"headers" swaggertype:"object"`             // 请求头信息
	VisibilityScope string         `json:"visibilityScope" form:"visibilityScope"`
	RiskLevel       string         `json:"riskLevel" form:"riskLevel"`
}

// UpdateMcpServerRequest 更新服务配置请求
type UpdateMcpServerRequest struct {
	ID              uint            `json:"id" form:"id" binding:"required"`             // 主键ID
	Name            *string         `json:"name" form:"name" binding:"required"`         // 服务名称
	Type            *string         `json:"type" form:"type" binding:"required"`         // 服务功能类型
	EndpointUrl     *string         `json:"endpoint_url" form:"endpoint_url"`            // SSE模式: 服务访问地址
	Description     *string         `json:"description" form:"description"`              // 描述信息
	Avatar          *string         `json:"avatar" form:"avatar"`                        // 头像
	ConnectionType  *string         `json:"connectionType" form:"connectionType"`        // 连接类型
	Headers         *datatypes.JSON `json:"headers" form:"headers" swaggertype:"object"` // 请求头信息
	VisibilityScope *string         `json:"visibilityScope" form:"visibilityScope"`
	RiskLevel       *string         `json:"riskLevel" form:"riskLevel"`
}
