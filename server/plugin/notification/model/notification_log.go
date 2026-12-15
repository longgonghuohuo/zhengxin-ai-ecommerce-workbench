package model

import "time"

// 通知记录状态枚举
const (
	LogStatusSent    = "sent"    // 全部启用渠道发送成功
	LogStatusPartial = "partial" // 部分渠道成功
	LogStatusFailed  = "failed"  // 全部失败
	LogStatusSkipped = "skipped" // 被去重跳过 / 无启用渠道
)

// NotificationLog 通知发送记录。
//
// 每次 Send（含被去重跳过、无启用渠道）都落一条，用于追溯告警是否真正送达。
// 不继承 GVA_MODEL：这是只增日志，无需软删除/更新时间，仅保留 CreatedAt。
type NotificationLog struct {
	ID            uint      `json:"id" gorm:"primarykey"`
	Title         string    `json:"title" gorm:"column:title;comment:通知标题"`
	Content       string    `json:"content" gorm:"column:content;type:text;comment:通知正文(截断)"`
	Level         string    `json:"level" gorm:"column:level;comment:级别 info/warning/error"`
	DedupKey      string    `json:"dedupKey" gorm:"column:dedup_key;index;comment:去重键"`
	ChannelsTried string    `json:"channelsTried" gorm:"column:channels_tried;type:text;comment:本次尝试的渠道名,逗号分隔"`
	SuccessCount  int       `json:"successCount" gorm:"column:success_count;comment:成功渠道数"`
	FailCount     int       `json:"failCount" gorm:"column:fail_count;comment:失败渠道数"`
	Status        string    `json:"status" gorm:"column:status;index;comment:状态 sent/partial/failed/skipped"`
	Detail        string    `json:"detail" gorm:"column:detail;type:text;comment:各渠道失败原因摘要"`
	CreatedAt     time.Time `json:"createdAt" gorm:"column:created_at;comment:创建时间"`
}

func (NotificationLog) TableName() string { return "notification_logs" }
