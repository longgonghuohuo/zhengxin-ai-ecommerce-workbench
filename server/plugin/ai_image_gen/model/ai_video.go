package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AiVideo AI视频生成任务
type AiVideo struct {
	global.GVA_MODEL
	Model         string `json:"model" gorm:"column:model;comment:模型名称;not null"`
	TaskID        string `json:"taskId" gorm:"column:task_id;comment:任务ID;index"`
	Action        string `json:"action" gorm:"column:action;comment:操作类型(generate/edit);not null"`
	Prompt        string `json:"prompt" gorm:"column:prompt;type:text;comment:提示词"`
	AspectRatio   string `json:"aspectRatio" gorm:"column:aspect_ratio;comment:宽高比"`
	Orientation   string `json:"orientation" gorm:"column:orientation;comment:方向(landscape/portrait)"`
	DurationSec   int    `json:"durationSec" gorm:"column:duration_sec;comment:时长(秒)"`
	Resolution    string `json:"resolution" gorm:"column:resolution;comment:分辨率(Seedance/H3 档位)"`
	FirstFrameUrl string `json:"firstFrameUrl" gorm:"column:first_frame_url;comment:首帧图URL(Seedance/H3 首尾帧)"`
	LastFrameUrl  string `json:"lastFrameUrl" gorm:"column:last_frame_url;comment:尾帧图URL(Seedance/H3 首尾帧)"`
	SourceImages  string `json:"sourceImages" gorm:"column:source_images;type:text;comment:参考图URL列表(JSON)"`
	ResultVideos  string `json:"resultVideos" gorm:"column:result_videos;type:text;comment:生成视频URL列表(JSON)"`
	Status        string `json:"status" gorm:"column:status;comment:状态(pending/processing/completed/failed);not null;default:pending;index"`
	ErrorMessage  string `json:"errorMessage" gorm:"column:error_message;type:text;comment:错误信息"`
	CreatedBy     *uint  `json:"createdBy" gorm:"column:created_by;comment:创建者ID"`
	// OrgID 创建者所属组织（建任务时从 JWT 捕获），生成成功后据此扣组织积分。
	OrgID       *uint      `json:"orgId" gorm:"column:org_id;comment:创建者组织ID(用于AI积分扣费)"`
	CompletedAt *time.Time `json:"completedAt" gorm:"column:completed_at;comment:完成时间"`
}

func (AiVideo) TableName() string {
	return "xhs_ai_videos"
}
