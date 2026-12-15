package model

import (
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

const (
	ClientPlanStatusDraft = "draft"
	ClientPlanStatusReady = "ready"

	ClientPlanPriorityPrimary  = "S级首战"
	ClientPlanPriorityParallel = "并行试点"
	ClientPlanPrioritySecond   = "第二阶段"
	ClientPlanPriorityReserve  = "长期储备"
)

// ClientPlanMatchContext preserves the diagnosis used to produce a prescription.
type ClientPlanMatchContext struct {
	CustomerProfiles    []string `json:"customerProfiles"`
	Platforms           []string `json:"platforms"`
	BusinessModules     []string `json:"businessModules"`
	Scenes              []string `json:"scenes"`
	PrimaryScene        string   `json:"primaryScene"`
	PrimaryCategories   []string `json:"primaryCategories"`
	SecondaryCategories []string `json:"secondaryCategories"`
	Products            []string `json:"products"`
	CurrentStage        string   `json:"currentStage"`
	Owner               string   `json:"owner"`
	SuccessMetric       string   `json:"successMetric"`
	AvailableMaterials  string   `json:"availableMaterials"`
}

// ClientPlan is an internal prescription prepared for one customer.
type ClientPlan struct {
	global.GVA_MODEL
	PlanUUID        uuid.UUID              `json:"planUUID" gorm:"column:plan_uuid;type:uuid;not null;uniqueIndex;comment:客户方案UUID"`
	CustomerName    string                 `json:"customerName" gorm:"column:customer_name;size:191;not null;index;comment:客户或项目名称"`
	CustomerContext string                 `json:"customerContext" gorm:"column:customer_context;type:text;comment:客户情况"`
	Diagnosis       string                 `json:"diagnosis" gorm:"column:diagnosis;type:text;comment:专家诊断"`
	MatchContext    ClientPlanMatchContext `json:"matchContext" gorm:"column:match_context;type:text;serializer:json;comment:结构化匹配诊断快照"`
	Status          string                 `json:"status" gorm:"column:status;size:32;default:draft;index;comment:方案状态 draft/ready"`
	CreatedBy       uint                   `json:"createdBy" gorm:"column:created_by;index;comment:创建人"`
	UpdatedBy       uint                   `json:"updatedBy" gorm:"column:updated_by;index;comment:更新人"`
	Items           []ClientPlanItem       `json:"items" gorm:"foreignKey:PlanID;constraint:OnDelete:CASCADE"`
}

func (ClientPlan) TableName() string { return "capability_library_client_plans" }

// ClientPlanItem preserves a capability snapshot and a customer-specific copy.
type ClientPlanItem struct {
	global.GVA_MODEL
	PlanID            uint             `json:"planID" gorm:"column:plan_id;not null;index;comment:客户方案ID"`
	AssetID           *uint            `json:"assetID" gorm:"column:asset_id;index;comment:来源能力资产ID"`
	AssetUUID         uuid.UUID        `json:"assetUUID" gorm:"column:asset_uuid;type:uuid;index;comment:来源能力资产UUID快照"`
	AssetName         string           `json:"assetName" gorm:"column:asset_name;size:191;not null;comment:能力名称快照"`
	AssetType         string           `json:"assetType" gorm:"column:asset_type;size:16;not null;comment:能力类型快照"`
	BusinessModule    string           `json:"businessModule" gorm:"column:business_module;size:100;comment:业务模块快照"`
	Scene             string           `json:"scene" gorm:"column:scene;size:100;comment:细分场景快照"`
	PrimaryCategory   string           `json:"primaryCategory" gorm:"column:primary_category;size:100;comment:一级品类快照"`
	SecondaryCategory string           `json:"secondaryCategory" gorm:"column:secondary_category;size:100;comment:二级品类快照"`
	Problem           string           `json:"problem" gorm:"column:problem;type:text;comment:解决问题快照"`
	Input             string           `json:"input" gorm:"column:input_content;type:text;comment:输入快照"`
	Output            string           `json:"output" gorm:"column:output_content;type:text;comment:输出快照"`
	Tags              []string         `json:"tags" gorm:"column:tags;type:text;serializer:json;comment:标签快照"`
	Files             []CapabilityFile `json:"files" gorm:"column:files;type:text;serializer:json;comment:Skill文件快照"`
	Priority          string           `json:"priority" gorm:"column:priority;size:32;comment:落地优先级"`
	Reason            string           `json:"reason" gorm:"column:reason;type:text;comment:推荐理由"`
	AdaptedContent    string           `json:"adaptedContent" gorm:"column:adapted_content;type:text;not null;comment:客户适配稿"`
	Note              string           `json:"note" gorm:"column:note;type:text;comment:陪跑备注"`
	SortOrder         int              `json:"sortOrder" gorm:"column:sort_order;default:0;comment:方案项排序"`
}

func (ClientPlanItem) TableName() string { return "capability_library_client_plan_items" }
