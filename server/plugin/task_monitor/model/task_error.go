package model

import "time"

// TaskError 记录每个 task type「最近一次执行报错」。
//
// 由挂在 global.GVA_ASYNQ_MUX 上的中间件在 handler 返回 error / panic 时 upsert。
// 按 task_type 唯一，行数有界（≤ 任务类型数），不是逐次追加的全量日志——
// 目的是给定时任务表提供「最近报错 + 累计失败次数」列。成功的任务 asynq 直接删除不留痕，
// 故本表只记失败。
type TaskError struct {
	ID          uint       `json:"id" gorm:"primarykey"`
	TaskType    string     `json:"taskType" gorm:"column:task_type;uniqueIndex;comment:asynq task type"`
	Queue       string     `json:"queue" gorm:"column:queue;comment:所属队列"`
	Plugin      string     `json:"plugin" gorm:"column:plugin;comment:所属插件"`
	LastError   string     `json:"lastError" gorm:"column:last_error;type:text;comment:最近一次报错信息"`
	LastErrorAt *time.Time `json:"lastErrorAt" gorm:"column:last_error_at;comment:最近一次报错时间"`
	FailCount   int64      `json:"failCount" gorm:"column:fail_count;comment:累计失败次数"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func (TaskError) TableName() string { return "task_monitor_task_errors" }
