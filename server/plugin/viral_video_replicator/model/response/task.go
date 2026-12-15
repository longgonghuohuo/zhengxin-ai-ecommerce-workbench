package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/viral_video_replicator/model"

type Config struct {
	MinDurationSeconds  float64                 `json:"minDurationSeconds"`
	MaxDurationSeconds  float64                 `json:"maxDurationSeconds"`
	MaxReferenceImages  int                     `json:"maxReferenceImages"`
	MaxStoryboardFrames int                     `json:"maxStoryboardFrames"`
	ReplacementTypes    []string                `json:"replacementTypes"`
	Models              []string                `json:"models"`
	ModelCapabilities   []model.ModelCapability `json:"modelCapabilities"`
	DefaultModel        string                  `json:"defaultModel,omitempty"`
	FFmpegAvailable     bool                    `json:"ffmpegAvailable"`
	FFmpegVersion       string                  `json:"ffmpegVersion,omitempty"`
	FFmpegReason        string                  `json:"ffmpegReason,omitempty"`
}

type TaskDetail struct {
	Task model.Task `json:"task"`
}

type PageResult struct {
	List     []model.Task `json:"list"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
}
