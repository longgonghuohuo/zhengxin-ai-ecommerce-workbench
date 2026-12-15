package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model"

type Direction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Hint  string `json:"hint"`
}

type BenefitOption struct {
	Code   string `json:"code"`
	Combo  string `json:"combo"`
	Bottom string `json:"bottom"`
}

type OptionMenus struct {
	Titles   []string        `json:"titles"`
	Benefits []BenefitOption `json:"benefits"`
	Prices   []string        `json:"prices"`
	Layouts  []string        `json:"layouts"`
}

type RulePack struct {
	ID                    string      `json:"id"`
	Name                  string      `json:"name"`
	Description           string      `json:"description"`
	MaxBlockChars         int         `json:"maxBlockChars"`
	Directions            []Direction `json:"directions"`
	CopyRules             []string    `json:"copyRules"`
	VisualRules           []string    `json:"visualRules"`
	FidelityRules         []string    `json:"fidelityRules"`
	BannedTerms           []string    `json:"bannedTerms"`
	BannedBackgroundTerms []string    `json:"bannedBackgroundTerms"`
	OptionMenus           OptionMenus `json:"optionMenus"`
}

type AnalysisModelOption struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

type Config struct {
	PromptVersion string `json:"promptVersion"`
	AnalysisModels              []AnalysisModelOption `json:"analysisModels"`
	AnalysisModelID             uint                  `json:"analysisModelId"`
	PlanCounts                  []int                 `json:"planCounts"`
	RulePacks                   []RulePack            `json:"rulePacks"`
	AnalysisAvailable           bool                  `json:"analysisAvailable"`
	AnalysisUnavailableReason   string                `json:"analysisUnavailableReason,omitempty"`
	AnalysisModel               string                `json:"analysisModel,omitempty"`
	GenerationAvailable         bool                  `json:"generationAvailable"`
	GenerationUnavailableReason string                `json:"generationUnavailableReason,omitempty"`
	GenerationModel             string                `json:"generationModel,omitempty"`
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

type PlanItem struct {
	Plan      model.Plan    `json:"plan"`
	Generated *AssetSummary `json:"generated,omitempty"`
}

type TaskDetail struct {
	Task                  model.Task    `json:"task"`
	Product               AssetSummary  `json:"product"`
	Reference             AssetSummary  `json:"reference"`
	Spokesperson          *AssetSummary `json:"spokesperson,omitempty"`
	SpokespersonSignature *AssetSummary `json:"spokespersonSignature,omitempty"`
	Plans                 []PlanItem    `json:"plans"`
}
