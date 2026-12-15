package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

var buyerShowPhotographerAPIs = []systemModel.SysApi{
	{Path: "/buyerShowPhotographer/getConfig", Description: "获取买家秀摄影师配置", ApiGroup: "AI真实买家秀摄影师", Method: "GET"},
	{Path: "/buyerShowPhotographer/createTask", Description: "创建买家秀任务", ApiGroup: "AI真实买家秀摄影师", Method: "POST"},
	{Path: "/buyerShowPhotographer/getTaskDetail", Description: "获取买家秀任务详情", ApiGroup: "AI真实买家秀摄影师", Method: "GET"},
	{Path: "/buyerShowPhotographer/getTaskList", Description: "获取买家秀生成历史", ApiGroup: "AI真实买家秀摄影师", Method: "GET"},
	{Path: "/buyerShowPhotographer/retryTask", Description: "重试买家秀任务", ApiGroup: "AI真实买家秀摄影师", Method: "POST"},
	{Path: "/buyerShowPhotographer/deleteTask", Description: "删除买家秀任务", ApiGroup: "AI真实买家秀摄影师", Method: "DELETE"},
}

func Api(_ context.Context) {
	utils.RegisterApis(buyerShowPhotographerAPIs...)
	refreshAPIDescriptions()
}

// refreshAPIDescriptions 修正历史遗留描述。
// utils.RegisterApis 只插入缺失行，不会更新已存在行，早期版本写下的
// 「主图视觉复刻」会一直留在角色权限页和操作审计里。只按本插件自己的
// path + method 更新，不触碰其它插件的接口。
func refreshAPIDescriptions() {
	if global.GVA_DB == nil {
		return
	}
	for _, api := range buyerShowPhotographerAPIs {
		if err := global.GVA_DB.Model(&systemModel.SysApi{}).
			Where("path = ? AND method = ?", api.Path, api.Method).
			Updates(map[string]any{"description": api.Description, "api_group": api.ApiGroup}).Error; err != nil {
			global.GVA_LOG.Error("更新 buyer_show_photographer 接口描述失败",
				zap.Error(err), zap.String("path", api.Path), zap.String("method", api.Method))
		}
	}
}
