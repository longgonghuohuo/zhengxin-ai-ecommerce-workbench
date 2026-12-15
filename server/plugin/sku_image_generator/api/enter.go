package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/service"

var Api = new(apiGroup)
var taskService = &service.Service.Task

type apiGroup struct{ SKU SKUAPI }
