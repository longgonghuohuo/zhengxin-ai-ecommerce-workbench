package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"

type SceneOption struct {
	Value       string `json:"value"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type Config struct {
	MaxProductImages            int           `json:"maxProductImages"`
	OutputCount                 int           `json:"outputCount"`
	OutputWidth                 int           `json:"outputWidth"`
	OutputHeight                int           `json:"outputHeight"`
	Scenes                      []SceneOption `json:"scenes"`
	VisualRoles                 []string      `json:"visualRoles"`
	GenerationAvailable         bool          `json:"generationAvailable"`
	GenerationUnavailableReason string        `json:"generationUnavailableReason,omitempty"`
	ImageModel                  string        `json:"imageModel,omitempty"`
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
	Generated *AssetSummary `json:"generated,omitempty"`
}

type TaskDetail struct {
	Task     model.Task     `json:"task"`
	Products []AssetSummary `json:"products"`
	Results  []ResultItem   `json:"results"`
}
