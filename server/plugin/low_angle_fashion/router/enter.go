package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/api"

var Router = new(routerGroup)
var lowAngleAPI = api.Api.LowAngle

type routerGroup struct{ LowAngle LowAngleRouter }
