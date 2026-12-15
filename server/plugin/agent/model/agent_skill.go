package model

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"

// AgentSkill Agent技能
type AgentSkill struct {
	global.GVA_MODEL
	Name        string `json:"name" gorm:"column:name;size:100;not null;uniqueIndex:idx_agent_skill_name;comment:技能名称;"`
	Description string `json:"description" gorm:"column:description;size:500;comment:技能描述;"`
	Content     string `json:"content" gorm:"column:content;type:text;not null;comment:技能内容;"`
	Status      int    `json:"status" gorm:"column:status;default:1;comment:状态(1启用 0禁用);"`
	// VisibilityScope 可见范围：private=个人技能(仅自己，默认)，organization=团队共享技能
	VisibilityScope string `json:"visibilityScope" gorm:"column:visibility_scope;type:varchar(32);default:'private';comment:可见范围;"`
	OrgID           *uint  `json:"orgID" gorm:"column:org_id;comment:组织ID;"`
	// CategoryID 一级货架分类：与智能体共用 agent_categories，让落地页把技能和智能体按同一套业务分类混排。
	// 为空 = 未分类，落到「其他」分组。
	CategoryID *uint          `json:"categoryID" gorm:"column:category_id;index;comment:一级分类ID;"`
	Category   *AgentCategory `json:"category" gorm:"foreignKey:CategoryID"`
	// Files 技能自带文件(纯文本脚本/数据模板)。会话同时开启该技能与代码沙箱时，
	// 这些文件会被写入沙箱 /skills/<slug>/ 下，技能说明里可让模型用 code_interpreter/shell 运行。
	Files      []SkillFile `json:"files" gorm:"column:files;type:text;serializer:json;comment:技能自带文件(路径+内容);"`
	CreatedBy  uint        `json:"createdBy" gorm:"column:created_by;comment:创建者;"`
	UpdatedBy  uint        `json:"updatedBy" gorm:"column:updated_by;comment:更新者;"`
	UsageCount int64       `json:"usageCount" gorm:"-"`
	// CanManage 当前请求者是否可管理(编辑/删除/查看详情)：创建者本人或超管。详情可见性=管理权限，
	// 非管理者只下发「名片」字段(名称/描述/状态/使用次数)，Content/Files 在 Service 层裁剪掉。
	CanManage bool `json:"canManage" gorm:"-"`
}

// SkillFile 技能自带的一个文本文件。
type SkillFile struct {
	Path    string `json:"path"`    // 相对路径，如 scripts/analyze.py（禁绝对路径/.. 穿越）
	Content string `json:"content"` // 文本内容
}

// TableName AgentSkill自定义表名
func (AgentSkill) TableName() string {
	return "agent_skills"
}
