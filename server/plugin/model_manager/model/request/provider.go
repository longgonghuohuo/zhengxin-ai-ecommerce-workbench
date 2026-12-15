package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

// ProviderSearch 服务商搜索请求
type ProviderSearch struct {
	Name   string `json:"name" form:"name"`     // 服务商名称
	Type   string `json:"type" form:"type"`     // 服务商类型
	Status *bool  `json:"status" form:"status"` // 启用状态
	request.PageInfo
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
}

// CreateProviderRequest 创建服务商请求
type CreateProviderRequest struct {
	Name   string `json:"name" form:"name" binding:"required"` // 服务商名称
	Type   string `json:"type" form:"type" binding:"required"` // 服务商类型
	ApiKey string `json:"apiKey" form:"apiKey"`                // API密钥
	// ApiSecret 第二凭证(SK/AccessKeySecret/AppSecret)，仅火山/阿里云/TextIn 这类成对凭证的服务商需要
	ApiSecret string `json:"apiSecret" form:"apiSecret"`
	BaseUrl   string `json:"baseUrl" form:"baseUrl"` // API地址
	Status    *bool  `json:"status" form:"status"`   // 启用状态
}

// UpdateProviderRequest 更新服务商请求
type UpdateProviderRequest struct {
	ID                    uint     `json:"id" form:"id" binding:"required"`                    // ID
	Name                  string   `json:"name" form:"name" binding:"required"`                // 服务商名称
	Type                  string   `json:"type" form:"type" binding:"required"`                // 服务商类型
	ApiKey                *string  `json:"apiKey" form:"apiKey"`                               // API密钥，不传则保持原值
	ApiSecret             *string  `json:"apiSecret" form:"apiSecret"`                         // 第二凭证(SK)，不传则保持原值
	BaseUrl               string   `json:"baseUrl" form:"baseUrl"`                             // API地址
	Status                *bool    `json:"status" form:"status"`                               // 启用状态
	BalanceAlertEnabled   *bool    `json:"balanceAlertEnabled" form:"balanceAlertEnabled"`     // 是否开启低余额预警，不传则保持原值
	BalanceAlertThreshold *float64 `json:"balanceAlertThreshold" form:"balanceAlertThreshold"` // 低余额预警阈值，不传则保持原值
	BillingMultiplier     *float64 `json:"billingMultiplier" form:"billingMultiplier"`         // 计费倍率，不传则保持原值
}

// CheckProviderRequest 检测服务商连接请求
type CheckProviderRequest struct {
	ID uint `json:"id" form:"id" binding:"required"` // 已保存的服务商ID
	// Deprecated: connectivity checks deliberately ignore request-controlled
	// endpoint, credential, and model overrides. They remain in the request
	// shape temporarily for compatibility with older clients.
	BaseUrl string `json:"baseUrl,omitempty" form:"baseUrl"`
	ApiKey  string `json:"apiKey,omitempty" form:"apiKey"`
	Model   string `json:"model,omitempty" form:"model"`
	Timeout int    `json:"timeout" form:"timeout"` // 超时时间（秒），默认15
}
