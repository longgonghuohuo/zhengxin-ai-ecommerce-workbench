package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"

// ScheduledTaskDetail 任务详情页数据：任务 + 最近运行记录(History)
type ScheduledTaskDetail struct {
	Task model.AgentScheduledTask      `json:"task"`
	Runs []model.AgentScheduledTaskRun `json:"runs"`
}

// ScheduledTaskWorkFile 工作文件夹内的文件
type ScheduledTaskWorkFile struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"` // Unix 秒
}

// ScheduledTaskWorkFileURL 工作文件下载/预览地址(沙箱取回后转存七牛)
type ScheduledTaskWorkFileURL struct {
	URL string `json:"url"`
}
