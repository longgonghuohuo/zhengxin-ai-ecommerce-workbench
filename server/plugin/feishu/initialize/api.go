package initialize

import (
	"context"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		{
			Path:        "/feishu/sendMessage",
			Description: "发送飞书消息",
			ApiGroup:    "飞书",
			Method:      "POST",
		},
		{
			Path:        "/feishu/getConfig",
			Description: "获取飞书配置",
			ApiGroup:    "飞书",
			Method:      "GET",
		},
		{
			Path:        "/feishu/updateConfig",
			Description: "更新飞书配置",
			ApiGroup:    "飞书",
			Method:      "PUT",
		},
	}
	utils.RegisterApis(entities...)
}