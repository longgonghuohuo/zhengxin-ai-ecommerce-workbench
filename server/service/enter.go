package service

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/example"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/service/system"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  system.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
}
