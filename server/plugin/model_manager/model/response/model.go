package response

import (
	"time"
)

// ModelResponse 模型响应
type ModelResponse struct {
	ID                       uint              `json:"ID"`
	ProviderId               uint              `json:"providerId"`
	Name                     string            `json:"name"`
	DisplayName              string            `json:"displayName"`
	ModelType                string            `json:"modelType"`
	Status                   bool              `json:"status"`
	GroupName                string            `json:"groupName"`
	Vision                   *bool             `json:"vision,omitempty"`
	WebSearch                *bool             `json:"webSearch,omitempty"`
	FunctionCall             *bool             `json:"functionCall,omitempty"`
	Reasoning                *bool             `json:"reasoning,omitempty"`
	ReasoningEffortSupported *bool             `json:"reasoningEffortSupported,omitempty"`
	ThinkingTypeSupported    *bool             `json:"thinkingTypeSupported,omitempty"`
	ClaudeEffortSupported    *bool             `json:"claudeEffortSupported,omitempty"`
	InputPrice               float64           `json:"inputPrice"`  // 输入价(元/百万token)
	OutputPrice              float64           `json:"outputPrice"` // 输出价(元/百万token)
	HourPrice                float64           `json:"hourPrice"`   // 每小时价(元/小时, asr)
	ImagePrice               float64           `json:"imagePrice"`  // 每张价(元/张, image)
	SecondPrice              float64           `json:"secondPrice"` // 每秒价(元/秒, video/digital_human)
	PagePrice                float64           `json:"pagePrice"`   // 每页价(元/页, doc_parse)
	Provider                 *ProviderResponse `json:"provider,omitempty"`
	CreatedAt                time.Time         `json:"CreatedAt"`
	UpdatedAt                time.Time         `json:"UpdatedAt"`
}

// AllModelResponse 所有启用模型的响应（用于前台选择）
type AllModelResponse struct {
	ID                       uint   `json:"id"`
	ProviderId               uint   `json:"providerId"`
	ProviderName             string `json:"providerName"`
	ProviderType             string `json:"providerType"`
	Name                     string `json:"name"`
	DisplayName              string `json:"displayName"`
	ModelType                string `json:"modelType"`
	BaseUrl                  string `json:"baseUrl"`
	Modalities               string `json:"modalities"`
	Vision                   *bool  `json:"vision"`
	Reasoning                *bool  `json:"reasoning"`
	ReasoningEffortSupported *bool  `json:"reasoningEffortSupported,omitempty"`
	ThinkingTypeSupported    *bool  `json:"thinkingTypeSupported,omitempty"`
	ClaudeEffortSupported    *bool  `json:"claudeEffortSupported,omitempty"`
	// ApiKey 不暴露给前台
}

// DefaultModelResponse 默认模型配置响应
type DefaultModelResponse struct {
	Key     string            `json:"key"`             // 配置键
	ModelId uint              `json:"modelId"`         // 模型ID
	Model   *AllModelResponse `json:"model,omitempty"` // 模型信息
}

// DefaultsResponse 所有默认模型配置
type DefaultsResponse struct {
	LLM            *DefaultModelResponse `json:"llm,omitempty"`             // 默认LLM
	Embedding      *DefaultModelResponse `json:"embedding,omitempty"`       // 默认Embedding
	Fast           *DefaultModelResponse `json:"fast,omitempty"`            // 快速模型
	Image          *DefaultModelResponse `json:"image,omitempty"`           // 默认图片模型
	Video          *DefaultModelResponse `json:"video,omitempty"`           // 默认视频模型
	Music          *DefaultModelResponse `json:"music,omitempty"`           // 默认音乐模型
	ASR            *DefaultModelResponse `json:"asr,omitempty"`             // 默认语音识别模型
	Rerank         *DefaultModelResponse `json:"rerank,omitempty"`          // 默认重排模型
	ImageEmbedding *DefaultModelResponse `json:"image_embedding,omitempty"` // 默认图片(多模态)嵌入模型
	Vision         *DefaultModelResponse `json:"vision,omitempty"`          // 默认视觉模型(看图理解，视觉转述桥)
	DigitalHuman   *DefaultModelResponse `json:"digital_human,omitempty"`   // 默认数字人模型
	Search         *DefaultModelResponse `json:"search,omitempty"`          // 默认搜索引擎(agent web_search：知乎/博查)
	DocParse       *DefaultModelResponse `json:"doc_parse,omitempty"`       // 默认文档解析服务(PDF转Markdown：火山/阿里云/TextIn)
	OCR            *DefaultModelResponse `json:"ocr,omitempty"`             // 默认图片识别/OCR模型
}
