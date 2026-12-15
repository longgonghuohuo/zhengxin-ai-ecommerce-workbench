package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	knowledgeModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/model"
)

// Project 项目 结构体（类 Claude Projects）
type Project struct {
	ManagedBy          string `json:"managedBy" gorm:"size:64;index;comment:托管插件来源"`
	ManagedTeamVersion int    `json:"managedTeamVersion" gorm:"default:0;comment:托管项目成员选择版本"`
	global.GVA_MODEL
	UUID            string  `json:"uuid" form:"uuid" gorm:"column:uuid;type:varchar(64);comment:项目UUID;unique;index;"`
	Name            string  `json:"name" form:"name" gorm:"column:name;comment:项目名称;size:191;"`
	Description     *string `json:"description" form:"description" gorm:"column:description;comment:项目描述;type:text;"`
	Icon            *string `json:"icon" form:"icon" gorm:"column:icon;comment:项目图标;size:191;"`
	Instructions    *string `json:"instructions" form:"instructions" gorm:"column:instructions;comment:项目指令;type:text;"`
	Status          *int    `json:"status" form:"status" gorm:"column:status;comment:状态(1正常 2归档);default:1;"`
	IsPinned        bool    `json:"isPinned" form:"isPinned" gorm:"column:is_pinned;default:false;comment:是否置顶;"`
	OrgID           *uint   `json:"orgID" form:"orgID" gorm:"column:org_id;comment:组织ID;"`
	VisibilityScope string  `json:"visibilityScope" form:"visibilityScope" gorm:"column:visibility_scope;type:varchar(32);default:'organization';comment:可见范围;"`
	// MemberAgentUUIDs 项目关联的「团队专家」agent UUID 列表，聊天时项目组长按能力把子任务交接给这些专家。
	// 与 agent.SubAgentUUIDs 同样使用 serializer:json 落库（GORM map Updates 需手动 json.Marshal，见 service）。
	MemberAgentUUIDs []string `json:"memberAgentUUIDs" form:"memberAgentUUIDs" gorm:"column:member_agent_uuids;type:text;serializer:json;comment:团队专家agent"`
	// LeaderSystemPrompt 项目「组长」的提示词（组长是项目自带的编排人格，非游离 agent）。
	// 聊天时 host = 项目组长，用本提示词 + 项目指令构建；系统自动注入编排纪律（一次只派一个/等交回/汇总）。
	LeaderSystemPrompt *string `json:"leaderSystemPrompt" form:"leaderSystemPrompt" gorm:"column:leader_system_prompt;comment:项目组长提示词;type:text;"`
	// LeaderLLMID 项目组长使用的 LLM。空则回退到系统可用默认模型。
	LeaderLLMID *uint `json:"leaderLLMID" form:"leaderLLMID" gorm:"column:leader_llm_id;comment:项目组长LLM ID;"`
	CreatedBy   uint  `json:"-" gorm:"column:created_by;comment:创建者"`
	UpdatedBy   uint  `json:"-" gorm:"column:updated_by;comment:更新者"`
	DeletedBy   uint  `json:"-" gorm:"column:deleted_by;comment:删除者"`
	// 关联资源
	KBs      *[]knowledgeModel.KnowledgeBase `json:"kbs" form:"kbs" gorm:"many2many:project_knowledge;foreignKey:ID;joinForeignKey:ProjectID;References:ID;joinReferences:KnowledgeID"`
	Memories []ProjectMemory                 `json:"memories" form:"memories" gorm:"foreignKey:ProjectID"`
}

// TableName 项目 Project自定义表名 agent_projects
func (Project) TableName() string {
	return "agent_projects"
}

// NewProjectUUID 生成项目UUID
func NewProjectUUID() string {
	return uuid.New().String()
}

// ProjectKnowledge Project和KnowledgeBase的多对多关系中间表
type ProjectKnowledge struct {
	ProjectID   uint `json:"projectID" gorm:"column:project_id;comment:Project ID;index;"`
	KnowledgeID uint `json:"knowledgeID" gorm:"column:knowledge_id;comment:Knowledge ID;index;"`
}

// TableName project_knowledge
func (ProjectKnowledge) TableName() string {
	return "project_knowledge"
}

// ProjectMemory 项目记忆 结构体
type ProjectMemory struct {
	global.GVA_MODEL
	ProjectID *uint   `json:"projectID" form:"projectID" gorm:"column:project_id;index;comment:项目ID;"`
	Title     *string `json:"title" form:"title" gorm:"column:title;comment:记忆标题;size:191;"`
	Content   string  `json:"content" form:"content" gorm:"column:content;comment:记忆内容;type:text;"`
	Source    string  `json:"source" form:"source" gorm:"column:source;type:varchar(32);default:'manual';comment:来源;"`
	CreatedBy uint    `json:"-" gorm:"column:created_by;comment:创建者"`
}

// TableName 项目记忆 ProjectMemory自定义表名 agent_project_memory
func (ProjectMemory) TableName() string {
	return "agent_project_memory"
}
