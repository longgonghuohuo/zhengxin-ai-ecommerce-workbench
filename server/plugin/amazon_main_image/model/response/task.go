package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"

type Config struct {
	MaxProductImages            int    `json:"maxProductImages"`
	MaxReferenceImages          int    `json:"maxReferenceImages"`
	OutputCount                 int    `json:"outputCount"`
	OutputWidth                 int    `json:"outputWidth"`
	OutputHeight                int    `json:"outputHeight"`
	PlanningAvailable           bool   `json:"planningAvailable"`
	PlanningUnavailableReason   string `json:"planningUnavailableReason,omitempty"`
	VisionModel                 string `json:"visionModel,omitempty"`
	GenerationAvailable         bool   `json:"generationAvailable"`
	GenerationUnavailableReason string `json:"generationUnavailableReason,omitempty"`
	ImageModel                  string `json:"imageModel,omitempty"`
	Marketplace                 string `json:"marketplace"`
	OutputLocale                string `json:"outputLocale"`
	SkillVersion                string `json:"skillVersion"`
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

type ResultItem struct {
	Result    model.Result  `json:"result"`
	Reference *AssetSummary `json:"reference,omitempty"`
	Generated *AssetSummary `json:"generated,omitempty"`
}

type TaskDetail struct {
	Task       model.Task     `json:"task"`
	Products   []AssetSummary `json:"products"`
	References []AssetSummary `json:"references"`
	Results    []ResultItem   `json:"results"`
}
