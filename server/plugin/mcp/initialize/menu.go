package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Menu(ctx context.Context) {

	entities := []model.SysBaseMenu{
		{ParentId: 0, Path: "mcp", Name: "Mcp", Hidden: false, Component: "components/layout/RouterHolder.tsx", Sort: 14, Meta: model.Meta{Title: "MCP服务", Icon: "cpu"}},
		{ParentId: 0, Path: "list", Name: "McpServerList", Hidden: false, Component: "plugins/agent/pages/mcp-server-list.tsx", Sort: 0, Meta: model.Meta{Title: "服务配置管理", Icon: "setting"}},
	}
	utils.RegisterMenus(entities...)
}
