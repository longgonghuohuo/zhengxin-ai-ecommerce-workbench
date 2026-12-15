package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// PromptOptimizeFavorite 提示词优化收藏（把优化结果落库为可复用资产）
type PromptOptimizeFavorite struct {
	global.GVA_MODEL
	Title           string `json:"title" gorm:"column:title;comment:标题;not null"`
	Mode            string `json:"mode" gorm:"column:mode;comment:system/user"`
	OriginalPrompt  string `json:"originalPrompt" gorm:"column:original_prompt;type:text;comment:原始提示词"`
	OptimizedPrompt string `json:"optimizedPrompt" gorm:"column:optimized_prompt;type:text;comment:优化后提示词"`
	ModelName       string `json:"modelName" gorm:"column:model_name;comment:使用的模型"`
	CreatedBy       *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID;index"`
	TenantID        uint   `json:"tenantID" gorm:"column:tenant_id;not null;index;comment:企业租户ID"`
	OrgID           uint   `json:"orgID" gorm:"column:org_id;not null;index;comment:创建时组织节点ID"`
}

func (PromptOptimizeFavorite) TableName() string {
	return "agent_prompt_optimize_favorites"
}
