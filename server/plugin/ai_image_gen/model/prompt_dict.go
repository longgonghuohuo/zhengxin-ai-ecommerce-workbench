package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// PromptDictWord 提示词词典词条（词点）
// 参考 OpenPromptStudio 的词典模型，但完全由本系统后端管理（不依赖 Notion）。
type PromptDictWord struct {
	global.GVA_MODEL
	Text      string `json:"text" gorm:"column:text;comment:提示词原文(英文);not null;index"`
	LangZh    string `json:"langZh" gorm:"column:lang_zh;comment:中文翻译"`
	SubType   string `json:"subType" gorm:"column:sub_type;comment:类型 normal/style/quality/command;default:normal;index"`
	Dir       string `json:"dir" gorm:"column:dir;comment:分类路径(用/分隔子类);index"`
	Alias     string `json:"alias" gorm:"column:alias;type:text;comment:别名(逗号分隔)"`
	Desc      string `json:"desc" gorm:"column:description;type:text;comment:说明"`
	Sort      int    `json:"sort" gorm:"column:sort;comment:排序;default:0"`
	Enabled   bool   `json:"enabled" gorm:"column:enabled;comment:是否启用;default:true"`
	CreatedBy *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
}

func (PromptDictWord) TableName() string {
	return "ai_gen_prompt_dict_words"
}
