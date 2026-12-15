package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

const apiGroupName = "企业 AI 工作台"

// memberAPIs 所有能打开工作台的角色都需要的只读接口。
var memberAPIs = []systemModel.SysApi{
	{Path: "/enterpriseWorkspace/getWorkspaceToday", Description: "获取今日工作（岗位模板 + 推导状态）", ApiGroup: apiGroupName, Method: "GET"},
}

// adminAPIs 仅超管可用的岗位工作模板管理接口。
var adminAPIs = []systemModel.SysApi{
	{Path: "/enterpriseWorkspace/getWorkspaceRoleTaskList", Description: "获取岗位工作模板列表", ApiGroup: apiGroupName, Method: "GET"},
	{Path: "/enterpriseWorkspace/createWorkspaceRoleTask", Description: "创建岗位工作模板", ApiGroup: apiGroupName, Method: "POST"},
	{Path: "/enterpriseWorkspace/updateWorkspaceRoleTask", Description: "更新岗位工作模板", ApiGroup: apiGroupName, Method: "PUT"},
	{Path: "/enterpriseWorkspace/deleteWorkspaceRoleTask", Description: "删除岗位工作模板", ApiGroup: apiGroupName, Method: "DELETE"},
}

func apiPaths(apis []systemModel.SysApi) []string {
	paths := make([]string, 0, len(apis))
	for _, api := range apis {
		paths = append(paths, api.Path)
	}
	return paths
}

func Api(_ context.Context) {
	utils.RegisterApis(memberAPIs...)
	utils.RegisterApis(adminAPIs...)
}
