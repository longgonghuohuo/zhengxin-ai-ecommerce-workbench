package response

// QueueOverview 队列总览
type QueueOverview struct {
	Queues []QueueStat `json:"queues"` // 各队列指标
}

// QueueStat 单队列指标（来自 asynq Inspector QueueInfo）
type QueueStat struct {
	Queue          string `json:"queue"`          // 队列名
	Size           int    `json:"size"`           // 队列总任务数
	Active         int    `json:"active"`         // 处理中
	Pending        int    `json:"pending"`        // 等待中
	Scheduled      int    `json:"scheduled"`      // 计划中
	Retry          int    `json:"retry"`          // 重试中
	Archived       int    `json:"archived"`       // 已归档
	Completed      int    `json:"completed"`      // 已完成（保留中）
	Processed      int    `json:"processed"`      // 当日已处理
	Failed         int    `json:"failed"`         // 当日失败
	ProcessedTotal int    `json:"processedTotal"` // 累计已处理
	FailedTotal    int    `json:"failedTotal"`    // 累计失败
	Paused         bool   `json:"paused"`         // 是否暂停
	LatencyMs      int64  `json:"latencyMs"`      // 队首延迟（毫秒）
	MemoryUsage    int64  `json:"memoryUsage"`    // 内存占用（字节，近似）
}

// TaskItem 任务列表项 / 详情
type TaskItem struct {
	ID            string `json:"id"`            // 任务 ID
	Queue         string `json:"queue"`         // 所属队列
	Type          string `json:"type"`          // task type
	TypeName      string `json:"typeName"`      // task type 中文名（来自注册中心）
	Plugin        string `json:"plugin"`        // 所属插件
	State         string `json:"state"`         // 任务状态
	Payload       string `json:"payload"`       // payload（字符串化）
	MaxRetry      int    `json:"maxRetry"`      // 最大重试次数
	Retried       int    `json:"retried"`       // 已重试次数
	LastErr       string `json:"lastErr"`       // 最后错误
	LastFailedAt  int64  `json:"lastFailedAt"`  // 最后失败时间（unix 秒，0 表示无）
	NextProcessAt int64  `json:"nextProcessAt"` // 下次处理时间（unix 秒，0 表示无）
	CompletedAt   int64  `json:"completedAt"`   // 完成时间（unix 秒，0 表示无）
	Result        string `json:"result"`        // 结果数据
	IsOrphaned    bool   `json:"isOrphaned"`    // 是否孤儿任务
}

// TaskListResult 任务分页结果
type TaskListResult struct {
	List     []TaskItem `json:"list"`     // 当前页任务
	Page     int        `json:"page"`     // 当前页
	PageSize int        `json:"pageSize"` // 每页大小
	Total    int        `json:"total"`    // 该状态总任务数
}

// SchedulerEntryItem 运行中的定时任务条目（来自 asynq Inspector.SchedulerEntries，
// 覆盖全进程所有插件代码注册 + 本平台 DB 注册的定时任务）。
type SchedulerEntryItem struct {
	EntryID  string `json:"entryId"`  // asynq scheduler entry id
	Spec     string `json:"spec"`     // cron 表达式
	Type     string `json:"type"`     // task type
	TypeName string `json:"typeName"` // task type 中文名（来自注册中心）
	Plugin   string `json:"plugin"`   // 所属插件
	Payload  string `json:"payload"`  // payload（字符串化）
	NextAt   int64  `json:"nextAt"`   // 下次入队时间（unix 秒，0 表示无）
	PrevAt   int64  `json:"prevAt"`   // 上次入队时间（unix 秒，0 表示从未）
	Managed  bool   `json:"managed"`  // true=本平台 DB 管理(可编辑/启停)；false=插件代码硬注册(只读)

	// 最近执行报错（来自任务中间件记录，按 task type）
	LastError   string `json:"lastError"`   // 最近一次报错信息，空表示暂无
	LastErrorAt int64  `json:"lastErrorAt"` // 最近一次报错时间（unix 秒，0 表示无）
	FailCount   int64  `json:"failCount"`   // 累计失败次数
}

// ServerInfoItem worker 服务存活信息（来自 asynq Inspector.Servers，
// 每个运行中的 asynq Server 进程一条记录）。
type ServerInfoItem struct {
	ID             string         `json:"id"`             // server 唯一标识
	Host           string         `json:"host"`           // 运行主机名
	PID            int            `json:"pid"`            // 进程 PID
	Concurrency    int            `json:"concurrency"`    // 并发 worker 数配置
	Queues         map[string]int `json:"queues"`         // 监听的队列 -> 优先级权重
	StrictPriority bool           `json:"strictPriority"` // 是否严格优先级
	Status         string         `json:"status"`         // server 状态（active/stopped 等）
	StartedAt      int64          `json:"startedAt"`      // 启动时间（unix 秒，0 表示无）
	ActiveWorkers  int            `json:"activeWorkers"`  // 当前正在处理任务的 worker 数
}

// EnqueueNowResult 立即入队结果
type EnqueueNowResult struct {
	TaskID string `json:"taskId"` // 新任务 ID
	Queue  string `json:"queue"`  // 实际入队的队列
	State  string `json:"state"`  // 入队后状态（通常 pending）
}

// TaskTypeMeta task type 注册元数据
type TaskTypeMeta struct {
	Type         string `json:"type"`         // task type 字符串
	Name         string `json:"name"`         // 中文名
	Plugin       string `json:"plugin"`       // 所属插件
	DefaultQueue string `json:"defaultQueue"` // 默认队列
	Schedulable  bool   `json:"schedulable"`  // 是否适合作为定时任务（payload 可空触发）
}

// NotificationChannelItem 告警渠道选项（供前端渠道多选用，仅暴露必要字段）
type NotificationChannelItem struct {
	Name    string `json:"name"`    // 渠道名称（ChannelNames 精确匹配用）
	Type    string `json:"type"`    // 渠道类型 feishu/wecom/dingtalk/email
	Enabled bool   `json:"enabled"` // 是否启用
}
