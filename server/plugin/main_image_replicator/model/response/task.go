package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"

type Config struct {
	MaxProductImages            int     `json:"maxProductImages"`
	MaxReferenceImages          int     `json:"maxReferenceImages"`
	OutputCount                 int     `json:"outputCount"`
	OutputWidth                 int     `json:"outputWidth"`
	OutputHeight                int     `json:"outputHeight"`
	OutputSizingMode            string  `json:"outputSizingMode"`
	OutputAspectTolerance       float64 `json:"outputAspectTolerance"`
	PlanningAvailable           bool    `json:"planningAvailable"`
	PlanningUnavailableReason   string  `json:"planningUnavailableReason,omitempty"`
	VisionModel                 string  `json:"visionModel,omitempty"`
	GenerationAvailable         bool    `json:"generationAvailable"`
	GenerationUnavailableReason string  `json:"generationUnavailableReason,omitempty"`
	ImageModel                  string  `json:"imageModel,omitempty"`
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
	Reference AssetSummary  `json:"reference"`
	Generated *AssetSummary `json:"generated,omitempty"`
}

type TaskDetail struct {
	Task       model.Task     `json:"task"`
	Products   []AssetSummary `json:"products"`
	References []AssetSummary `json:"references"`
	Results    []ResultItem   `json:"results"`
}
