package response

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"

// InviteInfo 邀请信息(公开注册页展示,不暴露内部ID等敏感信息)
type InviteInfo struct {
	OrgName     string `json:"orgName"`     // 团队名称
	InviterName string `json:"inviterName"` // 邀请人昵称
	Valid       bool   `json:"valid"`       // 是否可用
	Reason      string `json:"reason"`      // 不可用原因
}

// InviteItem 邀请记录(管理列表)
type InviteItem struct {
	model.OrgInvite
	InviterName   string `json:"inviterName"`   // 邀请人昵称
	AuthorityName string `json:"authorityName"` // 分配角色名
}
