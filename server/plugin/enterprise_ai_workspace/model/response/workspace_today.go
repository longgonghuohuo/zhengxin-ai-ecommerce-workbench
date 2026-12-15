package response

import "github.com/google/uuid"

// 今日工作条目的推导状态。
const (
	TodayStatusDone    = "done"    // 今日已完成（有会话 / 定时任务已运行）
	TodayStatusPending = "pending" // 定时任务存在但今日未运行
	TodayStatusUnset   = "unset"   // 定时任务尚未创建
	TodayStatusOpen    = "open"    // 无法自动判断（agent 无今日会话 / skill / tool）
)

// WorkspaceTodayItem 是模板条目 + 当前用户的实时推导状态。
type WorkspaceTodayItem struct {
	ID             uint       `json:"ID"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	CapabilityType string     `json:"capabilityType"`
	AgentUUID      *uuid.UUID `json:"agentUUID"`
	AgentName      string     `json:"agentName"`
	SkillID        *uint      `json:"skillID"`
	MenuName       string     `json:"menuName"`
	TaskKeyword    string     `json:"taskKeyword"`
	SortOrder      int        `json:"sortOrder"`
	Status         string     `json:"status"`
	// 推导依据，便于前端直达：今日会话 / 匹配到的定时任务
	SessionID       string `json:"sessionID"`
	ScheduledTaskID uint   `json:"scheduledTaskID"`
	LastRunAt       string `json:"lastRunAt"`
}

// WorkspaceToday 今日工作视图。
type WorkspaceToday struct {
	AuthorityID   uint                 `json:"authorityId"`
	AuthorityName string               `json:"authorityName"`
	Items         []WorkspaceTodayItem `json:"items"`
	DoneCount     int                  `json:"doneCount"`
}
