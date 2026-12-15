package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// PromptOptimizeTemplate 提示词优化模板（移植自 prompt-optimizer 的模板概念，后端管理）
// Content 为优化「元提示词」，支持 Go text/template 占位符：
//   - system/user 优化：{{.OriginalPrompt}} {{.Requirements}}
//   - iterate 迭代：{{.LastPrompt}} {{.OriginalPrompt}} {{.Instruction}}
type PromptOptimizeTemplate struct {
	global.GVA_MODEL
	Name        string `json:"name" gorm:"column:name;comment:模板名称;not null"`
	Type        string `json:"type" gorm:"column:type;comment:类型 system/user/iterate;not null;index"`
	Content     string `json:"content" gorm:"column:content;type:text;comment:优化元提示词模板;not null"`
	Description string `json:"description" gorm:"column:description;type:text;comment:说明"`
	BuiltIn     bool   `json:"builtIn" gorm:"column:built_in;comment:是否内置;default:false"`
	Sort        int    `json:"sort" gorm:"column:sort;comment:排序;default:0"`
	Enabled     bool   `json:"enabled" gorm:"column:enabled;comment:是否启用;default:true"`
	CreatedBy   *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (PromptOptimizeTemplate) TableName() string {
	return "agent_prompt_optimize_templates"
}
