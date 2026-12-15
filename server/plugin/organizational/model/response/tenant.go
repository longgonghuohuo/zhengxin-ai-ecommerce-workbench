package response

import "time"

type TenantItem struct {
	ID                uint      `json:"ID"`
	Code              string    `json:"code"`
	Name              string    `json:"name"`
	RootOrgID         uint      `json:"rootOrgId"`
	OwnerUserID       *uint     `json:"ownerUserId"`
	OwnerName         string    `json:"ownerName"`
	Status            string    `json:"status"`
	PlanCode          string    `json:"planCode"`
	MemberLimit       int       `json:"memberLimit"`
	ActiveMemberCount int64     `json:"activeMemberCount"`
	StorageLimitBytes int64     `json:"storageLimitBytes"`
	MonthlyPointLimit int       `json:"monthlyPointLimit"`
	CreatedAt         time.Time `json:"CreatedAt"`
}

type CurrentTenant struct {
	TenantItem
	CurrentRole      string `json:"currentRole"`
	CurrentOrgNodeID uint   `json:"currentOrgNodeId"`
	CanManage        bool   `json:"canManage"`
}

type TenantMemberItem struct {
	ID                 uint       `json:"ID"`
	TenantID           uint       `json:"tenantId"`
	UserID             uint       `json:"userId"`
	Username           string     `json:"username"`
	Nickname           string     `json:"nickname"`
	PrimaryOrgNodeID   uint       `json:"primaryOrgNodeId"`
	PrimaryOrgNodeName string     `json:"primaryOrgNodeName"`
	Role               string     `json:"role"`
	Status             string     `json:"status"`
	JoinedAt           *time.Time `json:"joinedAt"`
}
