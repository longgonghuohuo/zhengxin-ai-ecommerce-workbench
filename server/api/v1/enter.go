package v1

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/api/v1/example"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/api/v1/system"
)

var ApiGroupApp = new(ApiGroup)

type ApiGroup struct {
	SystemApiGroup  system.ApiGroup
	ExampleApiGroup example.ApiGroup
}
