package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/low_angle_fashion/service"

var Api = new(apiGroup)
var taskService = &service.Service.Task

type apiGroup struct{ LowAngle LowAngleAPI }
