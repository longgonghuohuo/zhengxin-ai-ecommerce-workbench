package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// ModelProvider 模型服务商
type ModelProvider struct {
	global.GVA_MODEL
	Name    string `json:"name" gorm:"column:name;comment:服务商名称;size:100;not null"`
	Type    string `json:"type" gorm:"column:type;comment:服务商类型;size:50;default:openai;index"` // openai, anthropic, deepseek, etc.
	ApiKey  string `json:"apiKey" gorm:"column:api_key;comment:API密钥;size:500"`
	BaseUrl string `json:"baseUrl" gorm:"column:base_url;comment:API地址;size:500"`
	// ApiSecret 第二凭证。多数 OpenAI 兼容服务商只需 ApiKey；
	// 但火山(AK/SK)、阿里云(AccessKeyId/Secret)、TextIn(AppID/AppSecret) 这类需要成对凭证，
	// 约定 ApiKey 存前者(AK/AccessKeyId/AppID)，ApiSecret 存后者。
	ApiSecret string `json:"apiSecret" gorm:"column:api_secret;comment:API密钥(第二凭证/SK);size:500"`
	Status    *bool  `json:"status" gorm:"column:status;comment:启用状态;default:false"`
	IsSystem  bool   `json:"isSystem" gorm:"column:is_system;comment:是否系统预置;default:false"`
	// 低余额预警（仅对支持余额查询的服务商有效）
	BalanceAlertEnabled   *bool   `json:"balanceAlertEnabled" gorm:"column:balance_alert_enabled;comment:是否开启低余额预警;default:false"`
	BalanceAlertThreshold float64 `json:"balanceAlertThreshold" gorm:"column:balance_alert_threshold;comment:低余额预警阈值;default:10"`
	// BillingMultiplier 计费倍率：该服务商所有模型的积分扣费在模型单价基础上 ×倍率(加价/不同渠道)。默认 1.0。
	BillingMultiplier float64 `json:"billingMultiplier" gorm:"column:billing_multiplier;comment:计费倍率;default:1"`
	Models            []Model `json:"models" gorm:"foreignKey:ProviderId"`
}

// DefaultBillingMultiplier 默认计费倍率
const DefaultBillingMultiplier = 1.0

// DefaultBalanceAlertThreshold 默认低余额预警阈值（元）
const DefaultBalanceAlertThreshold = 10

// TableName 自定义表名
func (ModelProvider) TableName() string {
	return "mm_provider"
}

// ProviderType 服务商类型常量
type ProviderType string

const (
	ProviderTypeMuskLoveAI ProviderType = "muskloveai"
	ProviderTypeOpenAI     ProviderType = "openai"
	ProviderTypeAnthropic  ProviderType = "anthropic"
	ProviderTypeDeepSeek   ProviderType = "deepseek"
	ProviderTypeGoogle     ProviderType = "google"
	ProviderTypeAzure      ProviderType = "azure"
	ProviderTypeOllama     ProviderType = "ollama"
	ProviderTypeCustom     ProviderType = "custom"
)

func (t ProviderType) String() string {
	return string(t)
}
