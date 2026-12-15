package request

// ListTasksRequest 按队列+状态分页查询任务请求
type ListTasksRequest struct {
	Queue    string `json:"queue" form:"queue"`       // 队列名 critical/default/low
	State    string `json:"state" form:"state"`       // active/pending/scheduled/retry/archived/completed
	Page     int    `json:"page" form:"page"`         // 页码，从 1 开始
	PageSize int    `json:"pageSize" form:"pageSize"` // 每页大小
}

// TaskDetailRequest 任务详情请求
type TaskDetailRequest struct {
	Queue  string `json:"queue" form:"queue"`   // 队列名
	TaskID string `json:"taskId" form:"taskId"` // 任务 ID
}

// TaskActionRequest 单任务操作请求（run/delete/archive/cancel）
type TaskActionRequest struct {
	Queue  string `json:"queue" form:"queue"`   // 队列名（cancel 可不传）
	TaskID string `json:"taskId" form:"taskId"` // 任务 ID
}

// BatchTaskActionRequest 批量任务操作请求
type BatchTaskActionRequest struct {
	Queue  string `json:"queue" form:"queue"`   // 队列名
	State  string `json:"state" form:"state"`   // 目标状态 pending/scheduled/retry/archived/completed
	Action string `json:"action" form:"action"` // delete-all / archive-all / run-all
}

// CreateScheduledTaskRequest 创建定时任务请求
type CreateScheduledTaskRequest struct {
	Name     string `json:"name" form:"name"`         // 任务名称
	TaskType string `json:"taskType" form:"taskType"` // asynq task type
	Cron     string `json:"cron" form:"cron"`         // cron 表达式
	Payload  string `json:"payload" form:"payload"`   // JSON payload
	Queue    string `json:"queue" form:"queue"`       // 目标队列
	Enabled  *bool  `json:"enabled" form:"enabled"`   // 是否启用
	Remark   string `json:"remark" form:"remark"`     // 备注
}

// UpdateScheduledTaskRequest 更新定时任务请求
type UpdateScheduledTaskRequest struct {
	ID       uint   `json:"id" form:"id"`             // 记录 ID
	Name     string `json:"name" form:"name"`         // 任务名称
	TaskType string `json:"taskType" form:"taskType"` // asynq task type
	Cron     string `json:"cron" form:"cron"`         // cron 表达式
	Payload  string `json:"payload" form:"payload"`   // JSON payload
	Queue    string `json:"queue" form:"queue"`       // 目标队列
	Enabled  *bool  `json:"enabled" form:"enabled"`   // 是否启用
	Remark   string `json:"remark" form:"remark"`     // 备注
}

// PauseQueueRequest 暂停/恢复队列请求
type PauseQueueRequest struct {
	Queue string `json:"queue" form:"queue"` // 队列名 critical/default/low
}

// EnqueueNowRequest 立即入队一次请求
type EnqueueNowRequest struct {
	Type    string `json:"type" form:"type"`       // asynq task type（必填）
	Payload string `json:"payload" form:"payload"` // JSON payload（可空）
	Queue   string `json:"queue" form:"queue"`     // 目标队列（可空，空时入 default）
}

// IDRequest 通用 ID 请求
type IDRequest struct {
	ID uint `json:"id" form:"id"` // 记录 ID
}

// ClearTaskErrorRequest 清除某 task type 报错记录请求
type ClearTaskErrorRequest struct {
	Type string `json:"type" form:"type"` // asynq task type
}

// ToggleScheduledTaskRequest 启停定时任务请求
type ToggleScheduledTaskRequest struct {
	ID      uint `json:"id" form:"id"`           // 记录 ID
	Enabled bool `json:"enabled" form:"enabled"` // 目标启用状态
}

// UpdateAlertConfigRequest 更新任务失败告警配置请求
type UpdateAlertConfigRequest struct {
	Enabled        bool   `json:"enabled" form:"enabled"`               // 告警总开关
	DedupWindowSec int    `json:"dedupWindowSec" form:"dedupWindowSec"` // 去重窗口秒（<=0 兜底 600）
	ChannelNames   string `json:"channelNames" form:"channelNames"`     // [deprecated]逗号分隔渠道名，改用 channelIds
	ChannelIDs     string `json:"channelIds" form:"channelIds"`         // 逗号分隔的渠道ID，空=发所有启用渠道
	ExcludeTypes   string `json:"excludeTypes" form:"excludeTypes"`     // 逗号分隔的 task type，这些类型不告警
}
