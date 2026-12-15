package common

type TaskStatus int

const (
	TaskStatusFailed    TaskStatus = -1 // 失败
	TaskStatusPending   TaskStatus = 0  // 待发送
	TaskStatusCompleted TaskStatus = 1  // 已发送
	TaskStatusRunning   TaskStatus = 2  // 发送中
	TaskStatusNotified  TaskStatus = 3  // 已通知
	TaskStatusCancelled TaskStatus = 4  // 取消
)
