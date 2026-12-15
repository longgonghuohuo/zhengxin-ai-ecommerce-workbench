package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// Model 模型
type Model struct {
	global.GVA_MODEL
	ProviderId  uint   `json:"providerId" gorm:"column:provider_id;comment:服务商ID;index"`
	Name        string `json:"name" gorm:"column:name;comment:模型ID;size:100;not null"` // e.g., gpt-4o, deepseek-chat
	DisplayName string `json:"displayName" gorm:"column:display_name;comment:展示名称;size:100"`
	ModelType   string `json:"modelType" gorm:"column:model_type;comment:模型类型;size:20;default:llm"` // llm, embedding, rerank, image, video
	Status      *bool  `json:"status" gorm:"column:status;comment:启用状态;default:true"`
	// 模型能力
	Vision                   *bool `json:"vision" gorm:"column:vision;comment:视觉能力;default:false"`
	WebSearch                *bool `json:"webSearch" gorm:"column:web_search;comment:联网搜索;default:false"`
	FunctionCall             *bool `json:"functionCall" gorm:"column:function_call;comment:工具调用;default:false"`
	Reasoning                *bool `json:"reasoning" gorm:"column:reasoning;comment:推理能力;default:false"`
	ReasoningEffortSupported *bool `json:"reasoningEffortSupported,omitempty" gorm:"-"`
	ThinkingTypeSupported    *bool `json:"thinkingTypeSupported,omitempty" gorm:"-"`
	// ClaudeEffortSupported Claude output_config.effort 思考力度(low~max)支持标记，运行时按模型名+推理开关计算
	ClaudeEffortSupported *bool `json:"claudeEffortSupported,omitempty" gorm:"-"`
	// ContextWindow 模型上下文窗口(最大 token 数)。用于对话历史按 token 预算压缩；0=未知(按模型名兜底)。
	ContextWindow int `json:"contextWindow" gorm:"column:context_window;comment:上下文窗口(最大token);default:0"`
	// Modalities 嵌入模型支持的模态(逗号分隔: text,image,video)；空=仅文本。其它类型可忽略。
	Modalities string `json:"modalities" gorm:"column:modalities;comment:支持模态(text,image,video);size:50"`
	// 分组名称 (用于 UI 显示分组)
	GroupName string `json:"groupName" gorm:"column:group_name;comment:分组名称;size:100"`
	// 计费单价(用于 AI 积分扣费；0=不计费/免费)
	InputPrice  float64 `json:"inputPrice" gorm:"column:input_price;comment:输入价(元/百万token);default:0"`   // llm/embedding
	OutputPrice float64 `json:"outputPrice" gorm:"column:output_price;comment:输出价(元/百万token);default:0"` // llm
	// CachedInputRatio 提示词缓存命中的输入价倍率(官方参考: Anthropic 0.1 / OpenAI 0.5 / DeepSeek 0.1)。
	// <=0 视为 1(不打折)，避免误配 0 变成免费；缓存写入溢价上游 usage 无细分，不单独计。
	CachedInputRatio float64 `json:"cachedInputRatio" gorm:"column:cached_input_ratio;comment:缓存命中输入价倍率(<=0视为1不打折);default:1"` // llm
	HourPrice   float64 `json:"hourPrice" gorm:"column:hour_price;comment:每小时价(元/小时);default:0"`         // asr 等按时长计费
	ImagePrice  float64 `json:"imagePrice" gorm:"column:image_price;comment:每张价(元/张);default:0"`         // image 文生图/图生图按张计费
	SecondPrice float64 `json:"secondPrice" gorm:"column:second_price;comment:每秒价(元/秒);default:0"`       // video 视频生成按秒计费
	PagePrice   float64 `json:"pagePrice" gorm:"column:page_price;comment:每页价(元/页);default:0"`           // doc_parse 文档解析按页计费

	// Relations
	Provider ModelProvider `json:"provider" gorm:"foreignKey:ProviderId"`
}

// TableName 自定义表名
func (Model) TableName() string {
	return "mm_model"
}

// 注意: ModelType 常量已在 model_manager.go 中定义为 ModelManagerType
// 这里不再重复定义，直接使用 ModelManagerType
