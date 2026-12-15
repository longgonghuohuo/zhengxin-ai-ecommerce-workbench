package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/api"

var (
	Router              = new(router)
	apiOrganizational   = api.Api.Organizational
	apiPointTransaction = api.PointTransaction
	apiWxLogin          = api.WxLogin
	apiInvite           = api.Invite
	apiApiCallPrice     = api.Api.ApiCallPrice
)

type router struct {
	Organizational org
}
