package request

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
)

type AgentSessionSearch struct {
	AgentUUID      *string    `json:"agentUUID" form:"agentUUID"`
	StartCreatedAt *time.Time `json:"startCreatedAt" form:"startCreatedAt"`
	EndCreatedAt   *time.Time `json:"endCreatedAt" form:"endCreatedAt"`
	request.PageInfo
}

type AgentSessionCreate struct {
	AgentUUID *string `json:"agentUUID" form:"agentUUID"`
	ProjectID *uint   `json:"projectID" form:"projectID"` // 会话归属项目（可选）
}

type AgentSessionUpdate struct {
	SessionID *string `json:"sessionID" form:"sessionID"`
	Title     *string `json:"title" form:"title"`
	IsPinned  *bool   `json:"isPinned" form:"isPinned"`
	// ProjectID 归属项目：传 >0 = 加入/移动到该项目；传 0 = 移出项目（置空）；不传 = 不变更。
	ProjectID *uint `json:"projectID" form:"projectID"`
	// LLMID 本会话选用的模型：传 >0 = 保存该模型；传 0 = 清除(回到默认)；不传 = 不变更。
	LLMID *uint `json:"llmID" form:"llmID"`
	// SessionSkillNames 会话级临时启用的技能名：传数组(可空数组=清空)保存；不传(nil) = 不变更。
	SessionSkillNames *[]string `json:"sessionSkillNames" form:"sessionSkillNames"`
	// SessionMcpIDs 会话级临时启用的连接器(MCP)ID：传数组(可空数组=清空)保存；不传(nil) = 不变更。
	SessionMcpIDs *[]uint `json:"sessionMcpIDs" form:"sessionMcpIDs"`
	// WebSearch 联网搜索开关：传 true/false 保存；不传(nil) = 不变更。
	WebSearch *bool `json:"webSearch" form:"webSearch"`
}

type AgentSessionDelete struct {
	SessionID *string `json:"sessionID" form:"sessionID"`
}
