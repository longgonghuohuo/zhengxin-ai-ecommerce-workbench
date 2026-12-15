package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/api"

var (
	Router      = new(routerGroup)
	apiRoleTask = api.Api.RoleTask
	apiToday    = api.Api.Today
)

type routerGroup struct {
	Workspace WorkspaceRouter
}
