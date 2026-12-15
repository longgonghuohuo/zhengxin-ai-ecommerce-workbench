package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 来源类型：粘贴文本 / 上传文稿 / 现场录音。
const (
	SourceTypePaste     = "paste"
	SourceTypeFile      = "file"
	SourceTypeRecording = "recording"
)

// 状态机：transcribing → transcribed → generating → completed → imported，
// 失败分支 transcribe_failed / generate_failed（可重试）。粘贴文本直接从 transcribed 起步。
const (
	StatusTranscribing     = "transcribing"
	StatusTranscribeFailed = "transcribe_failed"
	StatusTranscribed      = "transcribed"
	StatusGenerating       = "generating"
	StatusGenerateFailed   = "generate_failed"
	StatusCompleted        = "completed"
	StatusImported         = "imported"
)

// MeetingMinutes 一次会议的记录：来源 → 转写稿 → 结构化纪要 → 导入知识库。
type MeetingMinutes struct {
	global.GVA_MODEL
	OrgID            *uint  `json:"orgId" gorm:"column:org_id;not null;index;comment:所属组织ID"`
	CreatedBy        uint   `json:"createdBy" gorm:"column:created_by;not null;index;comment:创建人用户ID"`
	Title            string `json:"title" gorm:"column:title;size:255;comment:会议标题(空则由生成结果首行回填)"`
	SourceType       string `json:"sourceType" gorm:"column:source_type;size:16;not null;comment:来源类型 paste/file/recording"`
	SourceFileURL    string `json:"sourceFileUrl" gorm:"column:source_file_url;size:1024;comment:上传文件或录音的七牛URL"`
	AudioDurationSec int    `json:"audioDurationSec" gorm:"column:audio_duration_sec;not null;default:0;comment:录音时长(秒,ASR计费提示用)"`
	Transcript       string `json:"transcript" gorm:"column:transcript;type:text;comment:转写/粘贴的原始文字"`
	MinutesMD        string `json:"minutesMd" gorm:"column:minutes_md;type:text;comment:生成的结构化纪要Markdown"`
	Status           string `json:"status" gorm:"column:status;size:32;not null;index;comment:状态 transcribing/transcribe_failed/transcribed/generating/generate_failed/completed/imported"`
	ErrorMessage     string `json:"errorMessage" gorm:"column:error_message;size:1000;comment:最近一次失败原因(给前端展示)"`
	KnowledgeBaseID  *uint  `json:"knowledgeBaseId" gorm:"column:knowledge_base_id;index;comment:导入的知识库ID"`
	ImportedDocTitle string `json:"importedDocTitle" gorm:"column:imported_doc_title;size:255;comment:导入时的文档标题"`
	QueueVersion     int    `json:"-" gorm:"column:queue_version;not null;default:1;comment:入队版本(幂等TaskID组成部分,重试/恢复时递增)"`
}

// TableName 表名带插件前缀。
func (MeetingMinutes) TableName() string { return "meeting_assistant_minutes" }
