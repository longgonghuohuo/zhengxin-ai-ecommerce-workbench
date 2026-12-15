package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"

var (
	Api                   = new(api)
	serviceOrganizational = service.Service.Organizational
	serviceTenant         = service.Service.Tenant
	serviceInvite         = service.InviteService
)

type api struct {
	Organizational   org
	PointTransaction pointTransaction
	WxLogin          wxLogin
	Invite           invite
	ApiCallPrice     apiCallPrice
}
