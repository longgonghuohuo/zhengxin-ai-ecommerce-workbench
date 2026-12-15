package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// OrgToolBan 组织级工具禁用（黑名单语义）：
// 无记录 = 该工具对该组织默认可用（与「按菜单权限过滤」的现状兼容，新工具默认全开）；
// 存在记录 = 该组织节点及其整棵子树（级联，命中登录组织祖先链即隐藏）不展示该工具入口。
// tool_key 对应前端工作台工具注册表 workbench-tools.ts 的 key，后端只存字符串不解释语义。
type OrgToolBan struct {
	global.GVA_MODEL
	OrgID     uint   `json:"orgID" gorm:"column:org_id;uniqueIndex:idx_org_tool_ban;index;not null;comment:被禁用工具的组织节点ID(级联子树生效);"`
	ToolKey   string `json:"toolKey" gorm:"column:tool_key;type:varchar(64);uniqueIndex:idx_org_tool_ban;not null;comment:工具key(前端工作台注册表);"`
	CreatedBy uint   `json:"createdBy" gorm:"column:created_by;comment:设置人;"`
}

// TableName 组织工具禁用表 org_tool_ban
func (OrgToolBan) TableName() string {
	return "org_tool_ban"
}
