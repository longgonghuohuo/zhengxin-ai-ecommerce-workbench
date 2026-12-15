package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/router/example"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System  system.RouterGroup
	Example example.RouterGroup
}
