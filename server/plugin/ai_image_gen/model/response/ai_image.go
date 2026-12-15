package response

import (
	"encoding/json"
	"time"
)

// AiImageResponse AI图片生成任务响应
type AiImageResponse struct {
	ID                    uint       `json:"ID"`
	CreatedAt             time.Time  `json:"CreatedAt"`
	UpdatedAt             time.Time  `json:"UpdatedAt"`
	ModelID               *uint      `json:"modelId"`
	Model                 string     `json:"model"`
	TaskID                string     `json:"taskId"`
	Action                string     `json:"action"`
	Prompt                string     `json:"prompt"`
	AspectRatio           string     `json:"aspectRatio"`
	SourceImageList       []string   `json:"sourceImageList"` // 解析后的原始图片URL数组
	ResultImageList       []string   `json:"resultImageList"` // 解析后的生成图片URL数组
	Status                string     `json:"status"`
	ErrorMessage          string     `json:"errorMessage"`
	CreatedBy             *uint      `json:"createdBy"`
	CompletedAt           *time.Time `json:"completedAt"`
	BillingStatus         string     `json:"billingStatus"`
	BillingQuantity       int        `json:"billingQuantity"`
	BillingIntendedPoints int        `json:"billingIntendedPoints"`
	ChargedPoints         int        `json:"chargedPoints"`
	BillingErrorCode      string     `json:"billingErrorCode"`
	BillingAttemptedAt    *time.Time `json:"billingAttemptedAt"`
	BilledAt              *time.Time `json:"billedAt"`
	CanDelete             bool       `json:"canDelete"`
	DeleteBlockedReason   string     `json:"deleteBlockedReason"`
}

// ParseImages 解析图片URL列表
func ParseImages(jsonStr string) []string {
	if jsonStr == "" || jsonStr == "null" {
		return []string{}
	}
	var images []string
	if err := json.Unmarshal([]byte(jsonStr), &images); err != nil || images == nil {
		return []string{}
	}
	return images
}

// SupportedModel 支持的模型信息
type SupportedModel struct {
	ID          uint     `json:"id"`          // model_manager 模型ID
	ProviderID  uint     `json:"providerId"`  // model_manager 服务商ID
	Name        string   `json:"name"`        // 模型名称
	DisplayName string   `json:"displayName"` // 显示名称
	Provider    string   `json:"provider"`    // 提供商
	Enabled     bool     `json:"enabled"`     // 是否启用
	Actions     []string `json:"actions"`     // 支持的操作类型
}
