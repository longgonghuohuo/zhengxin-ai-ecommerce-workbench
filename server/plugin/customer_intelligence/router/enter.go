package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/api"

var (
	Router           = new(routerGroup)
	apiCustomerIntel = api.Api.CustomerIntelligence
)

type routerGroup struct {
	CustomerIntelligence CustomerIntelligenceRouter
}
