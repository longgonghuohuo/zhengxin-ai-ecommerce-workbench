package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// StyleTable 一行 = 一次「参考图训练」的完整结果，可复用于后续批量出图。
//
// 这是本插件的核心资产：拆解一次参考图要真实调用一次多模态模型，成本与耗时都不低，
// 所以结果必须沉淀下来反复用，而不是每次出图都重新拆一遍。
type StyleTable struct {
	global.GVA_MODEL
	Name     string `json:"name" gorm:"column:name;comment:表格名称;not null"`
	CoverURL string `json:"coverUrl" gorm:"column:cover_url;comment:首张参考图URL(兼容旧数据)"`
	// JSON 原文用于持久化，List 字段用于 API 输出。
	ReferenceImages    string   `json:"-" gorm:"column:reference_images;type:text;comment:参考图URL列表(JSON)"`
	ReferenceImageURLs []string `json:"referenceImageUrls" gorm:"-"`
	// Fields 60 维度拆解结果(JSON: {维度key: 中文短句})；对外通过 FieldMap 暴露
	Fields       string            `json:"-" gorm:"column:fields;type:text;comment:维度拆解结果(JSON)"`
	FieldMap     map[string]string `json:"fields" gorm:"-"`
	StyleSummary string            `json:"styleSummary" gorm:"column:style_summary;comment:一句话风格概括"`
	RegenPrompt  string            `json:"regenPrompt" gorm:"column:regen_prompt;type:text;comment:模型给出的风格复现提示词"`
	// StylePrompt 从 B 类维度提炼的「视觉基因」，批量出图时作为风格锚点
	StylePrompt       string                   `json:"stylePrompt" gorm:"column:style_prompt;type:text;comment:专属风格提示词"`
	PerImageAnalysis  string                   `json:"-" gorm:"column:per_image_analysis;type:text;comment:逐图拆解证据(JSON)"`
	PerImage          []ReferenceImageAnalysis `json:"perImage" gorm:"-"`
	ConsensusEvidence string                   `json:"-" gorm:"column:consensus_evidence;type:text;comment:跨图共识证据(JSON)"`
	ConsensusGenes    []ConsensusGene          `json:"consensusGenes" gorm:"-"`
	AnalysisVersion   string                   `json:"analysisVersion" gorm:"column:analysis_version;size:64;comment:分析契约版本"`
	UsageCount        int                      `json:"usageCount" gorm:"column:usage_count;comment:被引用出图次数;default:0"`
	OrgID             *uint                    `json:"orgId" gorm:"column:org_id;comment:组织ID(组织级隔离);index"`
	CreatedBy         *uint                    `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (StyleTable) TableName() string { return "style_clone_tables" }
