package model

import "time"

// AlertConfig 任务失败告警的单行配置（整表仅一行，ID 固定取最早一条）。
//
// 控制 run_observer 在任务最终失败 / panic 时的告警行为：总开关、去重窗口、
// 定向渠道、按 task type 排除。空字段表示采用默认行为（如 ChannelNames 空 = 发所有启用渠道）。
type AlertConfig struct {
	ID             uint      `json:"id" gorm:"primarykey"`
	Enabled        bool      `json:"enabled" gorm:"column:enabled;default:true;comment:告警总开关"`
	DedupWindowSec int       `json:"dedupWindowSec" gorm:"column:dedup_window_sec;default:600;comment:去重窗口秒"`
	ChannelNames   string    `json:"channelNames" gorm:"column:channel_names;type:text;comment:[deprecated]逗号分隔渠道名(改用channelIds,仍作旧配置回填源)"`
	ChannelIDs     string    `json:"channelIds" gorm:"column:channel_ids;type:text;comment:逗号分隔的渠道ID,空=发所有启用渠道"`
	ExcludeTypes   string    `json:"excludeTypes" gorm:"column:exclude_types;type:text;comment:逗号分隔的task type,这些类型不告警"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

func (AlertConfig) TableName() string { return "task_monitor_alert_config" }
