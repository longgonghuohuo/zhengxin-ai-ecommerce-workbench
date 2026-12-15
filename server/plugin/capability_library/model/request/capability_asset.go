package request

import (
	"github.com/google/uuid"
	commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
)

// CapabilityAssetInput is shared by create, update and import.
type CapabilityAssetInput struct {
	AssetUUID         *uuid.UUID             `json:"assetUUID" form:"assetUUID"`
	Name              string                 `json:"name" form:"name" binding:"required,max=191"`
	AssetType         string                 `json:"assetType" form:"assetType" binding:"required,oneof=agent skill"`
	BusinessModule    string                 `json:"businessModule" form:"businessModule" binding:"max=100"`
	Scene             string                 `json:"scene" form:"scene" binding:"max=100"`
	PrimaryCategory   string                 `json:"primaryCategory" form:"primaryCategory" binding:"max=100"`
	SecondaryCategory string                 `json:"secondaryCategory" form:"secondaryCategory" binding:"max=100"`
	Description       string                 `json:"description" form:"description"`
	Problem           string                 `json:"problem" form:"problem"`
	Input             string                 `json:"input" form:"input"`
	Output            string                 `json:"output" form:"output"`
	Platforms         []string               `json:"platforms" form:"platforms"`
	Tags              []string               `json:"tags" form:"tags"`
	MasterContent     string                 `json:"masterContent" form:"masterContent" binding:"required"`
	Files             []model.CapabilityFile `json:"files" form:"files"`
	InternalNote      string                 `json:"internalNote" form:"internalNote"`
	SourceAgentUUID   *uuid.UUID             `json:"sourceAgentUUID" form:"sourceAgentUUID"`
	SourceSkillID     *uint                  `json:"sourceSkillID" form:"sourceSkillID"`
	Status            *int                   `json:"status" form:"status"`
}

type CreateCapabilityAssetRequest struct{ CapabilityAssetInput }

type UpdateCapabilityAssetRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
	CapabilityAssetInput
}

type CapabilityAssetIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type CapabilityAssetSearch struct {
	commonRequest.PageInfo
	AssetType           string   `json:"assetType" form:"assetType"`
	BusinessModule      string   `json:"businessModule" form:"businessModule"`
	Scene               string   `json:"scene" form:"scene"`
	PrimaryCategory     string   `json:"primaryCategory" form:"primaryCategory"`
	SecondaryCategory   string   `json:"secondaryCategory" form:"secondaryCategory"`
	Platform            string   `json:"platform" form:"platform"`
	Tag                 string   `json:"tag" form:"tag"`
	Status              *int     `json:"status" form:"status"`
	MatchMode           string   `json:"matchMode" form:"matchMode"`
	CustomerProfiles    []string `json:"customerProfiles" form:"customerProfiles"`
	BusinessModules     []string `json:"businessModules" form:"businessModules"`
	Scenes              []string `json:"scenes" form:"scenes"`
	PrimaryScene        string   `json:"primaryScene" form:"primaryScene"`
	Platforms           []string `json:"platforms" form:"platforms"`
	PrimaryCategories   []string `json:"primaryCategories" form:"primaryCategories"`
	SecondaryCategories []string `json:"secondaryCategories" form:"secondaryCategories"`
	Products            []string `json:"products" form:"products"`
}

type ImportCapabilityAssetsRequest struct {
	Schema string                 `json:"schema" binding:"required"`
	Assets []CapabilityAssetInput `json:"assets" binding:"required,min=1,max=500"`
}
