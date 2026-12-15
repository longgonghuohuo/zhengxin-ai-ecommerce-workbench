package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	entities := []model.SysApi{
		// MCP服务管理 - 写操作（需要操作记录）
		{Path: "/MCP/createMcpServer", Description: "新增MCP服务配置", ApiGroup: "MCP服务", Method: "POST"},
		{Path: "/MCP/updateMcpServer", Description: "更新MCP服务配置", ApiGroup: "MCP服务", Method: "PUT"},
		{Path: "/MCP/deleteMcpServer", Description: "删除MCP服务配置", ApiGroup: "MCP服务", Method: "DELETE"},
		{Path: "/MCP/deleteMcpServerByIds", Description: "批量删除MCP服务配置", ApiGroup: "MCP服务", Method: "DELETE"},
		{Path: "/MCP/refreshMcpServer", Description: "刷新MCP服务配置", ApiGroup: "MCP服务", Method: "POST"},

		// MCP服务管理 - 读操作（需要鉴权）
		{Path: "/MCP/getMcpServer", Description: "根据ID获取MCP服务配置", ApiGroup: "MCP服务", Method: "GET"},
		{Path: "/MCP/getMcpServerList", Description: "获取MCP服务配置列表", ApiGroup: "MCP服务", Method: "GET"},
		{Path: "/MCP/getAllMCPType", Description: "获取所有MCP类型", ApiGroup: "MCP服务", Method: "GET"},
	}
	utils.RegisterApis(entities...)
}
