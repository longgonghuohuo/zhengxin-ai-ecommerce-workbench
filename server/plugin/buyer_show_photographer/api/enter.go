package api

import "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/service"

var (
	Api         = new(apiGroup)
	taskService = service.Service.Task
)

type apiGroup struct {
	BuyerShowPhotographer BuyerShowPhotographerAPI
}
