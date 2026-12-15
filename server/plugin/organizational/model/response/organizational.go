package response

// OrgBranding 组织品牌信息(名称+Logo)。
// 当前组织未设置 Logo 时回落到最顶级(公司级)节点；全链路都未设置时字段为空，前端使用系统默认品牌。
type OrgBranding struct {
	OrgId       uint   `json:"orgId"`       // 当前登录组织ID
	SourceOrgId uint   `json:"sourceOrgId"` // 品牌实际来源组织ID(本组织或顶级公司),0=未配置
	Name        string `json:"name"`
	NameEn      string `json:"nameEn"` // 组织英文名(英文场景展示备选)
	Logo        string `json:"logo"`
}

// TenantMemberOption 供「把成员分配进部门」的候选项。
// 刻意只有 ID + 昵称:这个列表会发给企业管理员,绝不能带出邮箱、手机号、用户名、UUID
// (历史上这里错用平台级用户列表接口,把全平台账号的联系方式泄露给了客户企业老板)。
type TenantMemberOption struct {
	ID       uint   `json:"ID"`
	NickName string `json:"nickName"`
}
