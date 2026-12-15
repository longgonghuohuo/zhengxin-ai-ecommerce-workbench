package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// PromptTemplate 提示词模板
type PromptTemplate struct {
	global.GVA_MODEL
	Title       string `json:"title" gorm:"column:title;comment:标题;not null"`
	Description string `json:"description" gorm:"column:description;type:text;comment:简介"`
	Content     string `json:"content" gorm:"column:content;type:text;comment:提示词内容;not null"`
	Category    string `json:"category" gorm:"column:category;comment:分类"`
	Sort        int    `json:"sort" gorm:"column:sort;comment:排序;default:0"`
	CreatedBy   *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (PromptTemplate) TableName() string {
	return "ai_gen_prompt_templates"
}
