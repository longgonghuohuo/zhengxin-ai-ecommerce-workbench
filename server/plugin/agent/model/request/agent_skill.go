package request

import (
	commonReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

// CreateAgentSkill 创建技能请求
type CreateAgentSkill struct {
	Name            string            `json:"name" form:"name" binding:"required"`
	Description     string            `json:"description" form:"description"`
	Content         string            `json:"content" form:"content" binding:"required"`
	Status          *int              `json:"status" form:"status"`
	VisibilityScope string            `json:"visibilityScope" form:"visibilityScope"` // private=个人 organization=团队共享
	Files           []model.SkillFile `json:"files" form:"files"`                     // 技能自带文本文件(路径+内容)
	CategoryID      *uint             `json:"categoryID" form:"categoryID"`           // 一级分类；空或 0 = 未分类
}

// UpdateAgentSkill 更新技能请求
type UpdateAgentSkill struct {
	ID              uint              `json:"id" form:"id" binding:"required"`
	Name            string            `json:"name" form:"name" binding:"required"`
	Description     string            `json:"description" form:"description"`
	Content         string            `json:"content" form:"content" binding:"required"`
	Status          *int              `json:"status" form:"status"`
	VisibilityScope string            `json:"visibilityScope" form:"visibilityScope"`
	Files           []model.SkillFile `json:"files" form:"files"`
	// CategoryID 缺省(nil) = 不更新分类，0 = 显式清空归入「其他」。
	// 列表页的状态开关等局部更新不带该字段，绝不能因此把分类悄悄抹掉。
	CategoryID *uint `json:"categoryID" form:"categoryID"`
}

// AgentSkillSearch 技能列表查询请求
type AgentSkillSearch struct {
	Name   string `json:"name" form:"name"`
	Status *int   `json:"status" form:"status"`
	Scope  string `json:"scope" form:"scope"` // 筛选：organization=团队共享 private=我的私有 mine=我创建的(不限范围)
	commonReq.PageInfo
}

// DeleteAgentSkill 删除技能请求
type DeleteAgentSkill struct {
	ID uint `json:"id" form:"id" binding:"required"`
}

// AgentSkillIDs 技能ID列表（批量删除）
type AgentSkillIDs struct {
	IDs []uint `json:"ids" form:"ids" binding:"required"`
}

// AssignAgentSkillCategory 将一组技能原子移动到同一一级分类；CategoryID=0 表示清空归入「其他」。
// 与 AssignAgentCategory（智能体侧）同口径，方便两边货架行为一致。
type AssignAgentSkillCategory struct {
	IDs        []uint `json:"ids" form:"ids" binding:"required,min=1,max=200,dive,required"`
	CategoryID uint   `json:"categoryID" form:"categoryID"`
}
