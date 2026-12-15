package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const (
	AssetTypeAgent = "agent"
	AssetTypeSkill = "skill"

	MatchGroupPrimaryScene    = "primary-scene"
	MatchGroupCategoryProduct = "category-product"
	MatchGroupChannel         = "channel"
	MatchGroupGeneral         = "general"
)

// CapabilityFile is a text file bundled with a Skill capability.
type CapabilityFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// CapabilityAsset stores the internal master copy of an Agent prompt or Skill.
type CapabilityAsset struct {
	global.GVA_MODEL
	AssetUUID         uuid.UUID        `json:"assetUUID" gorm:"column:asset_uuid;type:uuid;not null;uniqueIndex;comment:能力资产UUID"`
	Name              string           `json:"name" gorm:"column:name;size:191;not null;index;comment:能力名称"`
	AssetType         string           `json:"assetType" gorm:"column:asset_type;size:16;not null;index;comment:能力类型 agent/skill"`
	BusinessModule    string           `json:"businessModule" gorm:"column:business_module;size:100;index;comment:业务模块"`
	Scene             string           `json:"scene" gorm:"column:scene;size:100;index;comment:细分场景"`
	PrimaryCategory   string           `json:"primaryCategory" gorm:"column:primary_category;size:100;index;comment:一级品类"`
	SecondaryCategory string           `json:"secondaryCategory" gorm:"column:secondary_category;size:100;index;comment:二级品类"`
	Description       string           `json:"description" gorm:"column:description;type:text;comment:能力简介"`
	Problem           string           `json:"problem" gorm:"column:problem;type:text;comment:解决的问题"`
	Input             string           `json:"input" gorm:"column:input_content;type:text;comment:需要输入"`
	Output            string           `json:"output" gorm:"column:output_content;type:text;comment:预期输出"`
	Platforms         []string         `json:"platforms" gorm:"column:platforms;type:text;serializer:json;comment:平台渠道列表"`
	Tags              []string         `json:"tags" gorm:"column:tags;type:text;serializer:json;comment:标签列表"`
	MasterContent     string           `json:"masterContent" gorm:"column:master_content;type:text;not null;comment:公共提示词或Skill母版"`
	Files             []CapabilityFile `json:"files" gorm:"column:files;type:text;serializer:json;comment:Skill附带文本文件"`
	InternalNote      string           `json:"internalNote" gorm:"column:internal_note;type:text;comment:内部备注"`
	SourceAgentUUID   *uuid.UUID       `json:"sourceAgentUUID" gorm:"column:source_agent_uuid;type:uuid;index;comment:已关联Agent UUID"`
	SourceSkillID     *uint            `json:"sourceSkillID" gorm:"column:source_skill_id;index;comment:已关联AgentSkill ID"`
	SeedKey           *string          `json:"seedKey" gorm:"column:seed_key;size:191;uniqueIndex;comment:内置种子幂等键"`
	Status            int              `json:"status" gorm:"column:status;default:1;index;comment:状态 1启用 0停用"`
	CreatedBy         uint             `json:"createdBy" gorm:"column:created_by;index;comment:创建人"`
	UpdatedBy         uint             `json:"updatedBy" gorm:"column:updated_by;index;comment:更新人"`
	MatchScore        int              `json:"matchScore" gorm:"-"`
	MatchGroup        string           `json:"matchGroup" gorm:"-"`
	MatchReasons      []string         `json:"matchReasons" gorm:"-"`
}

func (CapabilityAsset) TableName() string { return "capability_library_assets" }
