package router

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sku_image_generator/api"

var Router = new(routerGroup)
var skuAPI = api.Api.SKU

type routerGroup struct{ SKU SKURouter }
