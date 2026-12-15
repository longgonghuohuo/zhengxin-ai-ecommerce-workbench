package service

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"

var (
	Service           = new(service)
	PermissionService = new(permission.Service)
)

type service struct {
	Organizational org
	Tenant         tenantService
}
