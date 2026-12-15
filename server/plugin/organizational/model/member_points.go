package model

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
)

// MemberPoints 组织成员积分配额 结构体
// 模型：团队共享池(Organizational.PointsBalance) + 每个成员一个消耗上限。
// 成员消耗时从团队池扣，同时累加 PointsUsed；当 PointsLimit>0 且 PointsUsed+本次 > PointsLimit 时拦截。
// PointsLimit==0 表示该成员不设个人上限（仅受团队池约束）。
type MemberPoints struct {
	global.GVA_MODEL
	OrgNodeId   *uint `json:"orgNodeId" form:"orgNodeId" gorm:"uniqueIndex:idx_org_member;not null;comment:组织节点ID;column:org_node_id;"`
	UserId      *uint `json:"userId" form:"userId" gorm:"uniqueIndex:idx_org_member;not null;comment:成员用户ID;column:user_id;"`
	PointsLimit int   `json:"pointsLimit" form:"pointsLimit" gorm:"default:0;comment:个人消耗上限(0=不限);column:points_limit;"`
	PointsUsed  int   `json:"pointsUsed" form:"pointsUsed" gorm:"default:0;comment:已消耗积分;column:points_used;"`
}

// TableName 组织成员积分配额 MemberPoints 自定义表名 org_member_points
func (MemberPoints) TableName() string {
	return "org_member_points"
}
