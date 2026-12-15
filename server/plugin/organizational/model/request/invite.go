package request

// CreateInviteRequest 创建邀请链接
type CreateInviteRequest struct {
	OrgNodeId   uint   `json:"orgNodeId" binding:"required"`   // 目标团队节点ID
	AuthorityId uint   `json:"authorityId" binding:"required"` // 注册后分配的角色ID
	MaxUses     int    `json:"maxUses"`                        // 最大使用次数(0=不限)
	ExpireDays  int    `json:"expireDays"`                     // 有效天数(0=永久)
	Remark      string `json:"remark"`                         // 备注
}

// DisableInviteRequest 停用邀请链接
type DisableInviteRequest struct {
	ID uint `json:"id" binding:"required"` // 邀请记录ID
}

// RegisterByInviteRequest 凭邀请码新建账号或使用已有账号加入企业。
type RegisterByInviteRequest struct {
	Code     string `json:"code" binding:"required"`                  // 邀请码
	Username string `json:"username" binding:"required,min=3,max=32"` // 登录用户名
	Password string `json:"password" binding:"required,min=6,max=64"` // 登录密码
	NickName string `json:"nickName" binding:"required,max=32"`       // 昵称
}

// CreateOrgMemberRequest 企业管理员直接为本企业创建员工账号。
type CreateOrgMemberRequest struct {
	OrgNodeId   uint   `json:"orgNodeId" binding:"required"`
	AuthorityId uint   `json:"authorityId" binding:"required"`
	Username    string `json:"username" binding:"required,min=3,max=32"`
	Password    string `json:"password" binding:"required,min=6,max=64"`
	NickName    string `json:"nickName" binding:"required,max=32"`
	Phone       string `json:"phone" binding:"omitempty,max=20"`
	Email       string `json:"email" binding:"omitempty,email,max=64"`
}
