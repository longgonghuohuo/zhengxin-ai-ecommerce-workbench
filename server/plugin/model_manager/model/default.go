package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// ModelDefault 默认模型配置
type ModelDefault struct {
	global.GVA_MODEL
	Key     string `json:"key" gorm:"column:key;comment:配置键;size:50;uniqueIndex;not null"` // llm, embedding
	ModelId uint   `json:"modelId" gorm:"column:model_id;comment:模型ID"`
	Model   Model  `json:"model" gorm:"foreignKey:ModelId"`
}

// TableName 自定义表名
func (ModelDefault) TableName() string {
	return "mm_default"
}

// 默认模型配置键常量
const (
	DefaultKeyLLM            = "llm"             // 默认对话模型
	DefaultKeyEmbedding      = "embedding"       // 默认向量模型
	DefaultKeyFast           = "fast"            // 快速模型(用于话题命名、关键字提炼、会话总结等简单任务)
	DefaultKeyImage          = "image"           // 默认图片模型
	DefaultKeyVideo          = "video"           // 默认视频模型
	DefaultKeyMusic          = "music"           // 默认音乐模型
	DefaultKeyASR            = "asr"             // 默认语音识别模型
	DefaultKeyRerank         = "rerank"          // 默认重排模型
	DefaultKeyImageEmbedding = "image_embedding" // 默认图片(多模态)嵌入模型
	DefaultKeyVision         = "vision"          // 默认视觉模型(看图理解)：对话模型不识图时的「视觉转述桥」
	DefaultKeyDigitalHuman   = "digital_human"   // 默认数字人模型(按每秒价计费)
	DefaultKeySearch         = "search"          // 默认搜索引擎(agent web_search 用哪个：知乎/博查)
	DefaultKeyDocParse       = "doc_parse"       // 默认文档解析服务(PDF/扫描件转Markdown：火山/阿里云/TextIn，按每页价计费)
	// DefaultKeyOCR 默认图片识别(OCR)模型：把图片里的文字/版面转成文本或 Markdown(如 DeepSeek-OCR)。
	// 与 DefaultKeyVision 的分工：OCR 负责「转写」，Vision 才负责「看懂/问答」。
	// DeepSeek-OCR 这类模型被问画面语义时会照答不误，但实测掺假严重(把冲调饮品说成冰淇淋、
	// 凭空多出物件)，不能拿来当视觉模型用。
	DefaultKeyOCR = "ocr"
)

// DefaultKeyModelType 各默认配置键所要求的模型类型(fast 也是 llm)
var DefaultKeyModelType = map[string]string{
	DefaultKeyLLM:            "llm",
	DefaultKeyFast:           "llm",
	DefaultKeyEmbedding:      "embedding",
	DefaultKeyImage:          "image",
	DefaultKeyVideo:          "video",
	DefaultKeyMusic:          "music",
	DefaultKeyASR:            "asr",
	DefaultKeyRerank:         "rerank",
	DefaultKeyImageEmbedding: "embedding",     // 图片嵌入也是 embedding 类型(靠 modalities 区分)
	DefaultKeyVision:         "llm",           // 视觉模型也是 llm 类型(需具备 vision 能力，如豆包)
	DefaultKeyDigitalHuman:   "digital_human", // 数字人模型(按每秒价计费，同 video 用 SecondPrice)
	DefaultKeySearch:         "search",        // 默认搜索引擎(知乎/博查)
	DefaultKeyDocParse:       "doc_parse",     // 文档解析服务(按 PagePrice 每页计费)
	DefaultKeyOCR:            "ocr",           // 图片识别/OCR(按 token 计费，走 OpenAI 兼容 chat/completions)
}
