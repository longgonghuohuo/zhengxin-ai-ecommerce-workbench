package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/service"

var (
	Api             = new(apiGroup)
	customerService = service.Service.Customer
	sessionService  = service.Service.Session
)

type apiGroup struct {
	CustomerIntelligence CustomerIntelligenceApi
}
