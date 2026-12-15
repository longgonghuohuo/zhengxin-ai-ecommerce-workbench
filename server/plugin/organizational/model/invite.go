package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

// OrgInvite 团队邀请注册链接：团队负责人生成邀请码，新人凭码在公开页注册后自动加入该团队
type OrgInvite struct {
	global.GVA_MODEL
	Code          string               `json:"code" gorm:"column:code;uniqueIndex;comment:邀请码"`
	OrgNodeId     *uint                `json:"orgNodeId" gorm:"column:org_node_id;index;comment:目标团队节点ID"`
	InviterUserId *uint                `json:"inviterUserId" gorm:"column:inviter_user_id;comment:发起邀请的用户ID"`
	AuthorityId   *uint                `json:"authorityId" gorm:"column:authority_id;comment:注册后分配的角色ID"`
	MaxUses       int                  `json:"maxUses" gorm:"default:0;column:max_uses;comment:最大使用次数(0=不限)"`
	UsedCount     int                  `json:"usedCount" gorm:"default:0;column:used_count;comment:已使用次数"`
	ExpiresAt     *time.Time           `json:"expiresAt" gorm:"column:expires_at;comment:过期时间(空=永久)"`
	Status        int                  `json:"status" gorm:"default:1;column:status;comment:状态 1:启用 2:停用"`
	Remark        string               `json:"remark" gorm:"column:remark;comment:备注"`
	Inviter       *system.SysUser      `json:"inviter,omitempty" gorm:"foreignKey:InviterUserId;references:id"`
	Authority     *system.SysAuthority `json:"authority,omitempty" gorm:"foreignKey:AuthorityId;references:AuthorityId"`
}

// TableName OrgInvite 自定义表名 org_invite
func (OrgInvite) TableName() string {
	return "org_invite"
}
