package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"gorm.io/datatypes"
)

const (
	TaskStatusAwaitingConfirmation = "awaiting_confirmation"
	TaskStatusGenerating           = "generating"
	TaskStatusFinalizing           = "finalizing"
	TaskStatusSucceeded            = "succeeded"
	TaskStatusFailed               = "failed"

	ReplacementProduct = "product"
	ReplacementSubject = "subject"
	ReplacementScene   = "scene"

	MinDurationSeconds  = 4.0
	MaxDurationSeconds  = 15.5
	MaxReferenceImages  = 9
	MaxStoryboardFrames = 6
	MaxInFlightTasks    = 3
	PlanVersion         = "viral-video-replicator-plan-v2"

	GenerationModeReferenceVideo = "reference_video"
	GenerationModeStoryboard     = "storyboard"
	GenerationModeKeyframe       = "keyframe"
)

type Task struct {
	global.GVA_MODEL
	OrgID               *uint          `json:"orgId" gorm:"column:org_id;not null;index;comment:公司租户ID"`
	SourceOrgID         *uint          `json:"sourceOrgId" gorm:"column:source_org_id;not null;index;comment:任务发起组织节点ID"`
	OwnerID             uint           `json:"ownerId" gorm:"column:owner_id;not null;index;comment:发起用户ID"`
	Name                string         `json:"name" gorm:"column:name;size:160;not null;comment:任务名称"`
	Status              string         `json:"status" gorm:"column:status;size:32;not null;index;comment:任务状态"`
	ReplacementType     string         `json:"replacementType" gorm:"column:replacement_type;size:32;not null;comment:product/subject/scene"`
	SourceVideoURL      string         `json:"sourceVideoUrl" gorm:"column:source_video_url;type:text;not null;comment:参考视频URL"`
	SourceFilename      string         `json:"sourceFilename" gorm:"column:source_filename;size:255;comment:原始文件名"`
	SourceDuration      float64        `json:"sourceDuration" gorm:"column:source_duration;not null;comment:原视频时长秒"`
	SourceWidth         int            `json:"sourceWidth" gorm:"column:source_width;not null;comment:原视频宽"`
	SourceHeight        int            `json:"sourceHeight" gorm:"column:source_height;not null;comment:原视频高"`
	ReferenceImageURLs  datatypes.JSON `json:"referenceImageUrls" gorm:"column:reference_image_urls;type:jsonb;not null;default:'[]';comment:目标参考图URL"`
	StoryboardFrameURLs datatypes.JSON `json:"storyboardFrameUrls" gorm:"column:storyboard_frame_urls;type:jsonb;not null;default:'[]';comment:从参考视频抽取的结构关键帧URL"`
	Brief               string         `json:"brief" gorm:"column:brief;type:text;comment:补充替换要求"`
	Model               string         `json:"model" gorm:"column:model;size:128;not null;comment:视频模型"`
	GenerationMode      string         `json:"generationMode" gorm:"column:generation_mode;size:32;not null;comment:reference_video/storyboard/keyframe"`
	ModelCapability     datatypes.JSON `json:"modelCapability" gorm:"column:model_capability;type:jsonb;not null;default:'{}';comment:提交时模型能力快照"`
	TargetDuration      int            `json:"targetDuration" gorm:"column:target_duration;not null;comment:按模型归一后的生成时长秒"`
	Resolution          string         `json:"resolution" gorm:"column:resolution;size:16;not null;comment:输出分辨率"`
	PreserveAudio       bool           `json:"preserveAudio" gorm:"column:preserve_audio;not null;default:true;comment:是否封回原音轨"`
	Plan                datatypes.JSON `json:"plan" gorm:"column:plan;type:jsonb;not null;default:'{}';comment:复刻执行计划"`
	PlanVersion         string         `json:"planVersion" gorm:"column:plan_version;size:64;not null;comment:计划版本"`
	ConfirmedPrompt     string         `json:"confirmedPrompt" gorm:"column:confirmed_prompt;type:text;comment:用户确认的实际提示词"`
	ConfirmedAt         *time.Time     `json:"confirmedAt" gorm:"column:confirmed_at;comment:付费确认时间"`
	AiVideoID           *uint          `json:"aiVideoId" gorm:"column:ai_video_id;index;comment:AI视频子任务ID"`
	GeneratedVideoURL   string         `json:"generatedVideoUrl" gorm:"column:generated_video_url;type:text;comment:模型原始结果URL"`
	FinalVideoURL       string         `json:"finalVideoUrl" gorm:"column:final_video_url;type:text;comment:原声封装后交付URL"`
	QA                  datatypes.JSON `json:"qa" gorm:"column:qa;type:jsonb;not null;default:'{}';comment:技术验收结果"`
	ErrorMessage        string         `json:"errorMessage" gorm:"column:error_message;size:1200;comment:最近错误"`
	QueueVersion        int            `json:"-" gorm:"column:queue_version;not null;default:1;comment:异步任务版本"`
	PollAttempt         int            `json:"-" gorm:"column:poll_attempt;not null;default:0;comment:子任务轮询次数"`
	StartedAt           *time.Time     `json:"startedAt" gorm:"column:started_at;comment:开始时间"`
	FinishedAt          *time.Time     `json:"finishedAt" gorm:"column:finished_at;comment:结束时间"`
}

func (Task) TableName() string { return "viral_video_replicator_tasks" }

type WorkflowPlan struct {
	Summary         string          `json:"summary"`
	GoNoGo          string          `json:"goNoGo"`
	Score           int             `json:"score"`
	Evidence        Evidence        `json:"evidence"`
	Invariants      []string        `json:"invariants"`
	Replacement     []string        `json:"replacement"`
	Risks           []string        `json:"risks"`
	Prompt          string          `json:"prompt"`
	Stages          []PlanStage     `json:"stages"`
	Output          OutputSpec      `json:"output"`
	Model           ModelCapability `json:"model"`
	EstimatedPoints int             `json:"estimatedPoints"`
	PricingKnown    bool            `json:"pricingKnown"`
}

// ModelCapability 是插件对已注册视频驱动的可执行能力快照。
// 它描述真实输入协议与限制，不把所有模型伪装成同等的参考视频复刻能力。
type ModelCapability struct {
	Name                 string   `json:"name"`
	Driver               string   `json:"driver"`
	Mode                 string   `json:"mode"`
	Fidelity             string   `json:"fidelity"`
	NativeReferenceVideo bool     `json:"nativeReferenceVideo"`
	MaxReferenceImages   int      `json:"maxReferenceImages"`
	MaxStoryboardFrames  int      `json:"maxStoryboardFrames"`
	AllowedResolutions   []string `json:"allowedResolutions"`
	DefaultResolution    string   `json:"defaultResolution"`
	OutputResolution     string   `json:"outputResolution"`
	MinDuration          int      `json:"minDuration"`
	MaxDuration          int      `json:"maxDuration"`
	OutputDurations      []int    `json:"outputDurations"`
	Notes                []string `json:"notes"`
}

type Evidence struct {
	Duration float64 `json:"duration"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Ratio    string  `json:"ratio"`
	Images   int     `json:"images"`
}

type PlanStage struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Note   string `json:"note"`
}

type OutputSpec struct {
	Duration    int    `json:"duration"`
	Ratio       string `json:"ratio"`
	Orientation string `json:"orientation"`
	Resolution  string `json:"resolution"`
}

type QAResult struct {
	DecodePassed     bool    `json:"decodePassed"`
	VideoStream      bool    `json:"videoStream"`
	AudioRequested   bool    `json:"audioRequested"`
	AudioPreserved   bool    `json:"audioPreserved"`
	DurationSeconds  float64 `json:"durationSeconds"`
	DurationDelta    float64 `json:"durationDelta"`
	FinalizationNote string  `json:"finalizationNote"`
}
