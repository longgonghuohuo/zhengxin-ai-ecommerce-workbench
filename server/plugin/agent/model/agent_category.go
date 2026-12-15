package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

const (
	AgentCategoryToneBlue  = "blue"
	AgentCategoryToneCyan  = "cyan"
	AgentCategoryToneGreen = "green"
	AgentCategoryToneAmber = "amber"
	AgentCategoryToneRose  = "rose"
	AgentCategoryToneSlate = "slate"
)

// AgentCategory Agent 的一级货架分类。标签继续承担多维筛选，不与分类混用。
type AgentCategory struct {
	global.GVA_MODEL
	Key         string `json:"key" form:"key" gorm:"column:key;size:64;uniqueIndex;not null;comment:稳定分类标识"`
	Name        string `json:"name" form:"name" gorm:"column:name;size:64;not null;comment:分类名称"`
	Description string `json:"description" form:"description" gorm:"column:description;size:240;comment:分类说明"`
	Icon        string `json:"icon" form:"icon" gorm:"column:icon;size:32;comment:分类图标或emoji"`
	Tone        string `json:"tone" form:"tone" gorm:"column:tone;size:16;default:'slate';comment:前台色调"`
	SortOrder   int    `json:"sortOrder" form:"sortOrder" gorm:"column:sort_order;index;default:0;comment:前台排序"`
	Status      int    `json:"status" form:"status" gorm:"column:status;index;default:1;comment:状态1启用0停用"`
	CreatedBy   uint   `json:"createdBy" gorm:"column:created_by;comment:创建者"`
	UpdatedBy   uint   `json:"updatedBy" gorm:"column:updated_by;comment:更新者"`
}

func (AgentCategory) TableName() string {
	return "agent_categories"
}
