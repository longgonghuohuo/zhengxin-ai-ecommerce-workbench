package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/service"

// Api is the enterprise_ai_workspace API group.
var Api = &apiGroup{
	RoleTask: &WorkspaceRoleTaskApi{},
	Today:    &WorkspaceTodayApi{},
}

type apiGroup struct {
	RoleTask *WorkspaceRoleTaskApi
	Today    *WorkspaceTodayApi
}

var (
	roleTaskService = service.Service.RoleTask
	todayService    = service.Service.Today
)
