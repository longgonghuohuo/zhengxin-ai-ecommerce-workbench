package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// 触发方式
const (
	TaskRunTriggerSchedule = "schedule" // 定时触发
	TaskRunTriggerManual   = "manual"   // 手动触发
)

// 运行记录状态
const (
	TaskRunStatusRunning = "running" // 执行中
	TaskRunStatusSuccess = "success" // 成功
	TaskRunStatusFailed  = "failed"  // 失败
	TaskRunStatusSkipped = "skipped" // 到点但上一次仍在跑，本次跳过
)

// AgentScheduledTaskRun 周期任务运行记录(类 Claude 任务详情页的 History)：
// 每次触发(定时/手动)记一条，含状态与错误，详情页与会话右面板都靠它。
type AgentScheduledTaskRun struct {
	global.GVA_MODEL
	TaskID uint `json:"taskID" gorm:"column:task_id;index;not null;comment:任务ID;"`
	// TriggerType schedule=定时触发 / manual=手动触发(trigger 是 SQL 关键字，列名避开)
	TriggerType string     `json:"triggerType" gorm:"column:trigger_type;type:varchar(16);default:'schedule';comment:触发方式(schedule/manual);"`
	Status      string     `json:"status" gorm:"column:status;type:varchar(16);default:'running';comment:状态(running/success/failed/skipped);"`
	StartedAt   time.Time  `json:"startedAt" gorm:"column:started_at;not null;comment:开始时间;"`
	FinishedAt  *time.Time `json:"finishedAt" gorm:"column:finished_at;comment:结束时间;"`
	Error       string     `json:"error" gorm:"column:error;size:500;comment:失败原因(成功为空);"`
}

// TableName 自定义表名
func (AgentScheduledTaskRun) TableName() string {
	return "agent_scheduled_task_runs"
}
