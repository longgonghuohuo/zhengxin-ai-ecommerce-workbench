package service

// Service is the enterprise_ai_workspace service group.
var Service = &serviceGroup{
	RoleTask: &WorkspaceRoleTaskService{},
	Today:    &WorkspaceTodayService{},
}

type serviceGroup struct {
	RoleTask *WorkspaceRoleTaskService
	Today    *WorkspaceTodayService
}
