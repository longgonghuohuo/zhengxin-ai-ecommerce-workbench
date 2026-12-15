package model

import (
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
)

const (
	TenantStatusActive     = "active"
	TenantStatusSuspended  = "suspended"
	TenantStatusTerminated = "terminated"

	TenantRoleOwner           = "owner"
	TenantRoleAdmin           = "admin"
	TenantRoleDepartmentAdmin = "department_admin"
	TenantRoleAuditor         = "auditor"
	TenantRoleMember          = "member"

	TenantMemberStatusActive    = "active"
	TenantMemberStatusSuspended = "suspended"
	TenantMemberStatusLeft      = "left"
)

// Tenant 是企业级安全边界；RootOrgID 是企业内部组织树的根节点。
type Tenant struct {
	global.GVA_MODEL
	Code              string          `json:"code" gorm:"column:code;size:64;not null;uniqueIndex;comment:企业租户编码"`
	Name              string          `json:"name" gorm:"column:name;size:128;not null;comment:企业名称"`
	RootOrgID         uint            `json:"rootOrgId" gorm:"column:root_org_id;not null;uniqueIndex;comment:企业组织根节点"`
	OwnerUserID       *uint           `json:"ownerUserId" gorm:"column:owner_user_id;index;comment:企业所有者用户ID"`
	Status            string          `json:"status" gorm:"column:status;size:24;not null;default:active;index;comment:企业状态"`
	PlanCode          string          `json:"planCode" gorm:"column:plan_code;size:48;not null;default:pilot;comment:套餐编码"`
	MemberLimit       int             `json:"memberLimit" gorm:"column:member_limit;not null;default:50;comment:成员上限"`
	StorageLimitBytes int64           `json:"storageLimitBytes" gorm:"column:storage_limit_bytes;not null;default:10737418240;comment:存储上限字节"`
	MonthlyPointLimit int             `json:"monthlyPointLimit" gorm:"column:monthly_point_limit;not null;default:100000;comment:月度积分上限"`
	RootOrganization  *Organizational `json:"rootOrganization,omitempty" gorm:"foreignKey:RootOrgID;references:ID"`
	Owner             *system.SysUser `json:"owner,omitempty" gorm:"foreignKey:OwnerUserID;references:ID"`
}

func (Tenant) TableName() string { return "org_tenants" }

// TenantMember 将全局账号与企业成员身份解耦，同一账号可加入多个企业。
type TenantMember struct {
	global.GVA_MODEL
	TenantID         uint            `json:"tenantId" gorm:"column:tenant_id;not null;uniqueIndex:idx_tenant_user;index;comment:企业租户ID"`
	UserID           uint            `json:"userId" gorm:"column:user_id;not null;uniqueIndex:idx_tenant_user;index;comment:全局用户ID"`
	PrimaryOrgNodeID uint            `json:"primaryOrgNodeId" gorm:"column:primary_org_node_id;not null;index;comment:主要部门节点"`
	Role             string          `json:"role" gorm:"column:role;size:32;not null;default:member;index;comment:企业角色"`
	Status           string          `json:"status" gorm:"column:status;size:24;not null;default:active;index;comment:成员状态"`
	InvitedBy        *uint           `json:"invitedBy" gorm:"column:invited_by;comment:邀请人用户ID"`
	JoinedAt         *time.Time      `json:"joinedAt" gorm:"column:joined_at;comment:加入时间"`
	LeftAt           *time.Time      `json:"leftAt" gorm:"column:left_at;comment:离开时间"`
	Tenant           *Tenant         `json:"tenant,omitempty" gorm:"foreignKey:TenantID;references:ID"`
	User             *system.SysUser `json:"user,omitempty" gorm:"foreignKey:UserID;references:ID"`
	PrimaryOrgNode   *Organizational `json:"primaryOrgNode,omitempty" gorm:"foreignKey:PrimaryOrgNodeID;references:ID"`
}

func (TenantMember) TableName() string { return "org_tenant_members" }
