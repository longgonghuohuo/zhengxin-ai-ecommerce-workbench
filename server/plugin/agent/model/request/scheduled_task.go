package request

// SaveScheduledTask 创建/更新周期任务(ID>0 为更新)
type SaveScheduledTask struct {
	ID           uint   `json:"id"`
	Name         string `json:"name" binding:"required"`
	Description  string `json:"description"`
	AgentUUID    string `json:"agentUUID" binding:"required"`
	Prompt       string `json:"prompt" binding:"required"`
	ScheduleType string `json:"scheduleType"` // daily / weekly
	Hour         int    `json:"hour"`
	Minute       int    `json:"minute"`
	Weekday      int    `json:"weekday"`
	Enabled      *bool  `json:"enabled"`
	// WorkDir 沙箱工作文件夹；留空自动分配任务专属目录，多任务填同一路径即共享
	WorkDir string `json:"workDir"`
}

// ScheduledTaskWorkFile 按 ID+文件名操作工作文件夹内文件(预览/下载)
type ScheduledTaskWorkFile struct {
	ID   uint   `json:"id" form:"id" binding:"required"`
	Name string `json:"name" form:"name" binding:"required"`
}

// ScheduledTaskID 按 ID 操作(删除/立即运行/标记已读)
type ScheduledTaskID struct {
	ID uint `json:"id" form:"id" binding:"required"`
}
