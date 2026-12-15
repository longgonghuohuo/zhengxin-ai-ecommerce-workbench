package request

import common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"

type CreateTaskRequest struct {
	Name                string   `json:"name" binding:"required,max=160"`
	ReplacementType     string   `json:"replacementType" binding:"required,oneof=product subject scene"`
	SourceVideoURL      string   `json:"sourceVideoUrl" binding:"required,url,max=4096"`
	SourceFilename      string   `json:"sourceFilename" binding:"max=255"`
	SourceDuration      float64  `json:"sourceDuration" binding:"required,min=4,max=15.5"`
	SourceWidth         int      `json:"sourceWidth" binding:"required,min=1,max=8192"`
	SourceHeight        int      `json:"sourceHeight" binding:"required,min=1,max=8192"`
	ReferenceImageURLs  []string `json:"referenceImageUrls" binding:"required,min=1,max=9,dive,url,max=4096"`
	StoryboardFrameURLs []string `json:"storyboardFrameUrls" binding:"max=6,dive,url,max=4096"`
	Brief               string   `json:"brief" binding:"max=2000"`
	Model               string   `json:"model" binding:"required,max=128"`
	Resolution          string   `json:"resolution" binding:"required,oneof=auto 480p 720p 1080p 4K"`
	PreserveAudio       bool     `json:"preserveAudio"`
}

type ConfirmTaskRequest struct {
	ID     uint   `json:"id" binding:"required,gt=0"`
	Prompt string `json:"prompt" binding:"required,max=20000"`
}

type TaskIDRequest struct {
	ID uint `json:"id" form:"id" binding:"required,gt=0"`
}

type TaskSearch struct {
	common.PageInfo
	Status string `json:"status" form:"status" binding:"omitempty,oneof=awaiting_confirmation generating finalizing succeeded failed"`
}
