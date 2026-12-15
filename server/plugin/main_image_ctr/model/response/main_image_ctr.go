package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_ctr/model"

type Config struct {
	AnalysisPointsPerImage      int      `json:"analysisPointsPerImage"`
	GenerationPoints            int      `json:"generationPoints"`
	MaxImages                   int      `json:"maxImages"`
	MaxFileSizeMB               int      `json:"maxFileSizeMB"`
	Platforms                   []string `json:"platforms"`
	Placements                  []string `json:"placements"`
	Goal                        string   `json:"goal"`
	AnalysisAvailable           bool     `json:"analysisAvailable"`
	AnalysisUnavailableReason   string   `json:"analysisUnavailableReason,omitempty"`
	AnalysisModel               string   `json:"analysisModel,omitempty"`
	GenerationAvailable         bool     `json:"generationAvailable"`
	GenerationUnavailableReason string   `json:"generationUnavailableReason,omitempty"`
	GenerationModel             string   `json:"generationModel,omitempty"`
}

type TaskDetail struct {
	Task        model.Task         `json:"task"`
	Images      []model.TaskImage  `json:"images"`
	Generations []model.Generation `json:"generations"`
}
