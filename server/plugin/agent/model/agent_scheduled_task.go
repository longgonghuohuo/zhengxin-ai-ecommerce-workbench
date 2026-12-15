package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// AgentScheduledTask 周期任务(类 Claude Scheduled)：按日/周定时让指定 agent 跑一轮对话，
// 结果累积在专属会话里，侧栏以未读角标提示。
type AgentScheduledTask struct {
	global.GVA_MODEL
	Name        string     `json:"name" gorm:"column:name;size:100;not null;comment:任务名称;"`
	Description string     `json:"description" gorm:"column:description;size:300;comment:任务描述(详情页标题下一句话);"`
	AgentUUID   *uuid.UUID `json:"agentUUID" gorm:"column:agent_uuid;type:uuid;comment:执行 agent 的 uuid;"`
	Prompt      string     `json:"prompt" gorm:"column:prompt;type:text;not null;comment:每次运行发送给 agent 的指令;"`
	// WorkDir 沙箱工作文件夹：每次运行提示 agent 把产出写到该目录(同一文件可逐次迭代)。
	// 默认每任务专属(/home/gem/scheduled/task-<id>)；多个任务填同一路径即共享协作。
	WorkDir string `json:"workDir" gorm:"column:work_dir;size:300;comment:沙箱工作文件夹(产出目录,可多任务共享);"`
	// ScheduleType daily=每天 / weekly=每周(Weekday 生效)
	ScheduleType string `json:"scheduleType" gorm:"column:schedule_type;type:varchar(16);default:'daily';comment:调度类型(daily/weekly);"`
	Hour         int    `json:"hour" gorm:"column:hour;default:9;comment:运行小时(0-23,服务器本地时区);"`
	Minute       int    `json:"minute" gorm:"column:minute;default:0;comment:运行分钟(0-59);"`
	Weekday      int    `json:"weekday" gorm:"column:weekday;default:1;comment:每周几运行(0=周日..6=周六,weekly 生效);"`
	Enabled      bool   `json:"enabled" gorm:"column:enabled;default:true;comment:是否启用;"`
	// SessionID 专属会话：首次运行时创建，之后每次运行都在同一会话追加(累积历史，像 Claude 的定时对话线程)。
	SessionID   *uuid.UUID `json:"sessionID" gorm:"column:session_id;type:uuid;comment:任务专属会话ID;"`
	TenantID    uint       `json:"tenantID" gorm:"column:tenant_id;index;comment:企业租户ID;"`
	OrgID       uint       `json:"orgID" gorm:"column:org_id;index;comment:创建时组织节点ID;"`
	CreatedBy   uint       `json:"createdBy" gorm:"column:created_by;index;comment:创建者;"`
	NextRunAt   *time.Time `json:"nextRunAt" gorm:"column:next_run_at;index;comment:下次运行时间;"`
	LastRunAt   *time.Time `json:"lastRunAt" gorm:"column:last_run_at;comment:上次运行时间;"`
	LastError   string     `json:"lastError" gorm:"column:last_error;size:500;comment:上次运行错误(成功为空);"`
	UnreadCount int        `json:"unreadCount" gorm:"column:unread_count;default:0;comment:未读运行次数(查看会话时清零);"`
	// Running 简单互斥标记：运行中跳过重复触发(单实例部署足够)。
	Running bool `json:"-" gorm:"column:running;default:false;comment:是否正在运行;"`
}

// TableName 自定义表名
func (AgentScheduledTask) TableName() string {
	return "agent_scheduled_tasks"
}
