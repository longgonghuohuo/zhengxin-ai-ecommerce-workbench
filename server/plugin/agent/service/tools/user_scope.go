package tools

import "context"

// —— 登录用户身份通过 ctx 注入：仅登录聊天路径注入(见 chat.go)。
//
// 这个文件原本属于 semantic_query.go（语义层查询工具）。纯净版不含 semantic 插件，
// 该工具已移除，但「把登录身份带进工具调用链」这个机制是通用的：
// 会话感知型工具（如生图、文件工具）要在深层调用点拿到 userID/orgID 都靠它。
// 因此把 ctx 助手单独保留在这里。

type userIdentityKey struct{}

type userIdentity struct{ UserID, TenantID, OrgID uint }

// WithUserScope 把登录用户身份放进 ctx。
// authorityID 参数保留（历史签名，调用方 chat.go 不用改）；纯净版内部暂未使用。
func WithUserScope(ctx context.Context, userID, authorityID, orgID uint) context.Context {
	return WithEnterpriseScope(ctx, userID, authorityID, 0, orgID)
}

// WithEnterpriseScope 把可信登录态中的用户、企业和组织身份传入深层工具调用。
func WithEnterpriseScope(ctx context.Context, userID, authorityID, tenantID, orgID uint) context.Context {
	if userID == 0 {
		return ctx
	}
	_ = authorityID
	return context.WithValue(ctx, userIdentityKey{}, userIdentity{UserID: userID, TenantID: tenantID, OrgID: orgID})
}

// UserIdentityFromCtx 返回 WithUserScope 注入的登录用户 userID/orgID；未注入(公开页/机器人)时全 0。
func UserIdentityFromCtx(ctx context.Context) (userID, orgID uint) {
	if v, ok := ctx.Value(userIdentityKey{}).(userIdentity); ok {
		return v.UserID, v.OrgID
	}
	return 0, 0
}

// EnterpriseIdentityFromCtx 返回完整企业身份；未注入时全部为 0。
func EnterpriseIdentityFromCtx(ctx context.Context) (userID, tenantID, orgID uint) {
	if v, ok := ctx.Value(userIdentityKey{}).(userIdentity); ok {
		return v.UserID, v.TenantID, v.OrgID
	}
	return 0, 0, 0
}
