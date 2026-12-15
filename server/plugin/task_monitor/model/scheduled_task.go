package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// ScheduledTask 定时任务注册表（DB 驱动动态 cron）
//
// 后端启动时从本表加载 enabled 记录并注册到 GVA_ASYNQ_SCHEDULER，
// 运行时增删改通过 Register/Unregister 同步到 scheduler，做到无需重启热更。
type ScheduledTask struct {
	global.GVA_MODEL
	Name          string     `json:"name" gorm:"column:name;comment:任务名称"`
	TaskType      string     `json:"taskType" gorm:"column:task_type;comment:asynq task type"`
	Cron          string     `json:"cron" gorm:"column:cron;comment:cron 表达式"`
	Payload       string     `json:"payload" gorm:"column:payload;type:text;comment:JSON payload"`
	Queue         string     `json:"queue" gorm:"column:queue;default:default;comment:目标队列"`
	Enabled       bool       `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用"`
	EntryID       string     `json:"entryId" gorm:"column:entry_id;comment:asynq scheduler entry id"`
	LastEnqueueAt *time.Time `json:"lastEnqueueAt" gorm:"column:last_enqueue_at;comment:最近一次入队时间"`
	Remark        string     `json:"remark" gorm:"column:remark;comment:备注"`
}

// TableName 指定表名
func (ScheduledTask) TableName() string {
	return "task_monitor_scheduled_tasks"
}
