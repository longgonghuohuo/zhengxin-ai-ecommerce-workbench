package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"

type Config struct {
	MaxProductImages            int                  `json:"maxProductImages"`
	MaxReferenceImages          int                  `json:"maxReferenceImages"`
	MaxModules                  int                  `json:"maxModules"`
	MaxProductSetImages         int                  `json:"maxProductSetImages"`
	MaxProductSetPerRole        int                  `json:"maxProductSetPerRole"`
	ProductSetRoles             []model.DetailModule `json:"productSetRoles"`
	GenerationAvailable         bool                 `json:"generationAvailable"`
	GenerationUnavailableReason string               `json:"generationUnavailableReason,omitempty"`
	GenerationModel             string               `json:"generationModel,omitempty"`
	Modules                     []model.DetailModule `json:"modules"`
	Platforms                   []model.Platform     `json:"platforms"`
	Languages                   []model.Language     `json:"languages"`
}

// SellingPointsResult carries the AI-drafted selling points back to the form.
type SellingPointsResult struct {
	SellingPoints string `json:"sellingPoints"`
}

type AssetSummary struct {
	ID               uint   `json:"ID"`
	Name             string `json:"name"`
	OriginalFilename string `json:"originalFilename"`
	MIMEType         string `json:"mimeType"`
	FileSize         int64  `json:"fileSize"`
	Width            int    `json:"width"`
	Height           int    `json:"height"`
	ProcessingStatus string `json:"processingStatus"`
}

// ResultItem pairs one result with its source. Reference is nil for module-mode
// results, which have no reference image.
type ResultItem struct {
	Result     model.Result  `json:"result"`
	Reference  *AssetSummary `json:"reference,omitempty"`
	ModuleName string        `json:"moduleName,omitempty"`
	Generated  *AssetSummary `json:"generated,omitempty"`
}

type TaskDetail struct {
	Task       model.Task     `json:"task"`
	Products   []AssetSummary `json:"products"`
	References []AssetSummary `json:"references"`
	Results    []ResultItem   `json:"results"`
}
