package request

import commonRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateProductRequest struct {
	Name      string   `json:"name" form:"name" binding:"required,max=255"`
	Code      string   `json:"code" form:"code" binding:"omitempty,max=128"`
	Brand     string   `json:"brand" form:"brand" binding:"omitempty,max=128"`
	Category  string   `json:"category" form:"category" binding:"omitempty,max=128"`
	Platform  string   `json:"platform" form:"platform" binding:"omitempty,max=64"`
	StoreName string   `json:"storeName" form:"storeName" binding:"omitempty,max=128"`
	Tags      []string `json:"tags" form:"tags" binding:"max=30,dive,max=64"`
}

type UpdateProductRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
	CreateProductRequest
	Status string `json:"status" form:"status" binding:"omitempty,oneof=active archived"`
}

type ProductSearch struct {
	commonRequest.PageInfo
	Status   string `json:"status" form:"status" binding:"omitempty,oneof=active archived"`
	Category string `json:"category" form:"category"`
}

type IDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type ProductIDRequest struct {
	ProductID uint `json:"productId" form:"productId" binding:"required,gt=0"`
}

type CreateSKURequest struct {
	ProductID  uint              `json:"productId" form:"productId" binding:"required,gt=0"`
	Code       string            `json:"code" form:"code" binding:"omitempty,max=128"`
	Name       string            `json:"name" form:"name" binding:"required,max=255"`
	Attributes map[string]string `json:"attributes" form:"attributes" binding:"max=30"`
}

type UpdateSKURequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
	CreateSKURequest
	Status string `json:"status" form:"status" binding:"omitempty,oneof=active archived"`
}

type CreateSectionRequest struct {
	ProductID uint   `json:"productId" form:"productId" binding:"required,gt=0"`
	Name      string `json:"name" form:"name" binding:"required,max=128"`
	SortOrder int    `json:"sortOrder" form:"sortOrder" binding:"min=0,max=10000"`
}

type UpdateSectionRequest struct {
	ID        uint   `json:"id" form:"id" binding:"required,gt=0"`
	Name      string `json:"name" form:"name" binding:"required,max=128"`
	SortOrder int    `json:"sortOrder" form:"sortOrder" binding:"min=0,max=10000"`
}

type CreateAssetVersionRequest struct {
	ProductID       uint   `json:"productId" form:"productId" binding:"required,gt=0"`
	SKUID           *uint  `json:"skuId" form:"skuId" binding:"omitempty,gt=0"`
	SectionID       *uint  `json:"sectionId" form:"sectionId" binding:"omitempty,gt=0"`
	MediaAssetID    uint   `json:"mediaAssetId" form:"mediaAssetId" binding:"required,gt=0"`
	AssetType       string `json:"assetType" form:"assetType" binding:"required,oneof=main detail source"`
	ParentVersionID *uint  `json:"parentVersionId" form:"parentVersionId" binding:"omitempty,gt=0"`
	Source          string `json:"source" form:"source" binding:"omitempty,oneof=upload ai-generated"`
	Title           string `json:"title" form:"title" binding:"omitempty,max=255"`
	Note            string `json:"note" form:"note" binding:"omitempty,max=2000"`
}

type SetAssetVersionStatusRequest struct {
	ID     uint   `json:"id" form:"id" binding:"required,gt=0"`
	Status string `json:"status" form:"status" binding:"required,oneof=active archived"`
}

type AssetVersionSearch struct {
	commonRequest.PageInfo
	ProductID uint   `json:"productId" form:"productId" binding:"required,gt=0"`
	SKUID     *uint  `json:"skuId" form:"skuId" binding:"omitempty,gt=0"`
	SectionID *uint  `json:"sectionId" form:"sectionId" binding:"omitempty,gt=0"`
	AssetType string `json:"assetType" form:"assetType" binding:"omitempty,oneof=main detail source"`
	Status    string `json:"status" form:"status" binding:"omitempty,oneof=draft active archived"`
}

type CreatePublicationRequest struct {
	AssetVersionID uint   `json:"assetVersionId" form:"assetVersionId" binding:"required,gt=0"`
	Platform       string `json:"platform" form:"platform" binding:"required,max=64"`
	StoreName      string `json:"storeName" form:"storeName" binding:"omitempty,max=128"`
	ListingID      string `json:"listingId" form:"listingId" binding:"omitempty,max=128"`
	Placement      string `json:"placement" form:"placement" binding:"required,max=128"`
	StartedAt      string `json:"startedAt" form:"startedAt" binding:"required"`
	EndedAt        string `json:"endedAt" form:"endedAt"`
	Note           string `json:"note" form:"note" binding:"omitempty,max=1000"`
}

type CreateDetailGenerationRequest struct {
	ProductID        uint   `json:"productId" form:"productId" binding:"required,gt=0"`
	SKUID            *uint  `json:"skuId" form:"skuId" binding:"omitempty,gt=0"`
	SectionID        uint   `json:"sectionId" form:"sectionId" binding:"required,gt=0"`
	ProductAssetIDs  []uint `json:"productAssetIds" form:"productAssetIds" binding:"required,min=1,max=6,dive,gt=0"`
	ReferenceAssetID uint   `json:"referenceAssetId" form:"referenceAssetId" binding:"required,gt=0"`
	Prompt           string `json:"prompt" form:"prompt" binding:"omitempty,max=2000"`
}

type DetailGenerationSearch struct {
	commonRequest.PageInfo
	ProductID uint   `json:"productId" form:"productId" binding:"required,gt=0"`
	SectionID *uint  `json:"sectionId" form:"sectionId" binding:"omitempty,gt=0"`
	Status    string `json:"status" form:"status" binding:"omitempty,oneof=queued processing succeeded failed"`
}
