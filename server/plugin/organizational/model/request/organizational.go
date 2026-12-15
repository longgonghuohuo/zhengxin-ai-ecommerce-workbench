package request

import "encoding/json"

type PageInfo struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"pageSize" form:"pageSize"`
}

type OrganizationalSearch struct {
	PageInfo
	ID uint `json:"ID" form:"ID"`
}
type SetAuthorityLevel struct {
	AuthorityId *uint `json:"authority_id" binding:"required" `
	Level       *int  `json:"level" binding:"required" `
}

type Organizational struct {
	ID       *uint   `json:"ID" `
	Name     *string `json:"name" binding:"required"`
	Type     *int    `json:"type" ` //类型 1:公司 2:部门 3:其它
	ParentID *uint   `json:"parent_id" binding:"required"`
	Sort     *int    `json:"sort" `
	Status   *int    `json:"status" ` //状态 1:正常 2:禁用
}

// SetOrgBranding 设置组织品牌(名称+Logo+启用开关)。
type SetOrgBranding struct {
	OrgId   uint    `json:"org_id" binding:"required"`
	Name    *string `json:"name"`    // 不传或空串则不修改名称
	NameEn  *string `json:"nameEn"`  // 组织英文名;传空字符串=清除
	Logo    *string `json:"logo"`    // 传空字符串=清除Logo
	Enabled *bool   `json:"enabled"` // 是否启用组织品牌;不传则不修改。关闭后回落公司级/系统默认
}

type JoinOrganizationalMember struct {
	UserIds []uint `json:"user_ids" binding:"required" `
	OrgId   uint   `json:"org_id" binding:"required" `
}
type SetOrganizationalMemberAuthority struct {
	UserIds     []uint `json:"user_ids" binding:"required" `
	OrgId       uint   `json:"org_id" binding:"required" `
	AuthorityId uint   `json:"authority_id" binding:"required" `
}

type OrgId struct {
	OrgId uint `json:"orgId" form:"orgId" binding:"required"`
}

// UnmarshalJSON 兼容 orgId 和 org_id 两种请求字段，避免前后端字段风格不一致导致绑定失败。
func (o *OrgId) UnmarshalJSON(data []byte) error {
	type alias struct {
		OrgIdCamel *uint `json:"orgId"`
		OrgIdSnake *uint `json:"org_id"`
	}

	var payload alias
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	switch {
	case payload.OrgIdCamel != nil:
		o.OrgId = *payload.OrgIdCamel
	case payload.OrgIdSnake != nil:
		o.OrgId = *payload.OrgIdSnake
	default:
		o.OrgId = 0
	}

	return nil
}

// //设置节点管理员
type SetNodeAdmin struct {
	UserId  uint  `json:"user_id" binding:"required" `
	OrgId   uint  `json:"org_id" binding:"required" `
	IsAdmin *bool `json:"is_admin" binding:"required" `
}
