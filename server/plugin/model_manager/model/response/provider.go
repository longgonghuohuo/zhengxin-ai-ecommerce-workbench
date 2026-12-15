package response

import (
	"time"
)

// ProviderResponse 服务商响应（不含敏感信息）
type ProviderResponse struct {
	ID        uint   `json:"ID"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	BaseUrl   string `json:"baseUrl"`
	Status    bool   `json:"status"`
	IsSystem  bool   `json:"isSystem"`
	HasApiKey bool   `json:"hasApiKey"`
	// HasApiSecret 是否已填第二凭证(SK)；与 ApiKey 一样只回布尔，不回明文
	HasApiSecret bool `json:"hasApiSecret"`
	// NeedsApiSecret 该服务商类型是否需要第二凭证，前端据此决定是否显示 SK 输入框
	NeedsApiSecret bool `json:"needsApiSecret"`
	// 低余额预警
	SupportsBalance       bool            `json:"supportsBalance"`       // 该服务商类型是否支持余额查询
	BalanceAlertEnabled   bool            `json:"balanceAlertEnabled"`   // 是否开启低余额预警
	BalanceAlertThreshold float64         `json:"balanceAlertThreshold"` // 低余额预警阈值
	BillingMultiplier     float64         `json:"billingMultiplier"`     // 计费倍率
	Models                []ModelResponse `json:"models,omitempty"`
	CreatedAt             time.Time       `json:"CreatedAt"`
	UpdatedAt             time.Time       `json:"UpdatedAt"`
}

// ProviderWithKeyResponse 服务商响应（含API Key，仅管理员使用）
type ProviderWithKeyResponse struct {
	ID           uint            `json:"ID"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	ApiKeyMasked string          `json:"apiKeyMasked,omitempty"`
	BaseUrl      string          `json:"baseUrl"`
	Status       bool            `json:"status"`
	IsSystem     bool            `json:"isSystem"`
	HasApiKey    bool            `json:"hasApiKey"`
	Models       []ModelResponse `json:"models,omitempty"`
	CreatedAt    time.Time       `json:"CreatedAt"`
	UpdatedAt    time.Time       `json:"UpdatedAt"`
}

// ProviderBalanceResponse 服务商账户余额（归一化后的统一结构）
type ProviderBalanceResponse struct {
	Supported       bool    `json:"supported"`                 // 该服务商类型是否支持余额查询
	IsAvailable     bool    `json:"isAvailable"`               // 账户当前是否可用（有余额）
	Currency        string  `json:"currency,omitempty"`        // 币种，如 CNY / USD
	TotalBalance    float64 `json:"totalBalance"`              // 可用总余额
	GrantedBalance  float64 `json:"grantedBalance,omitempty"`  // 赠送/代金券余额
	ToppedUpBalance float64 `json:"toppedUpBalance,omitempty"` // 充值余额
	Raw             string  `json:"raw,omitempty"`             // 原始响应（调试用）
	Error           string  `json:"error,omitempty"`           // 查询失败信息（supported=true 但查询出错时）
}

// CheckProviderResponse 检测服务商连接响应
type CheckProviderResponse struct {
	Success bool   `json:"success"` // 是否连接成功
	Latency int64  `json:"latency"` // 延迟时间（毫秒）
	Error   string `json:"error"`   // 错误信息（如果失败）
	Model   string `json:"model"`   // 测试用的模型名称
}
