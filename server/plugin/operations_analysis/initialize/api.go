package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

var apiContracts = []systemModel.SysApi{
	{Path: "/operationsAnalysis/getProjectList", Description: "获取分析项目", ApiGroup: "运营分析小组", Method: "GET"},
	{Path: "/operationsAnalysis/createProject", Description: "创建分析项目", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/copyProject", Description: "创建分析项目副本", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/updateProject", Description: "更新分析项目", ApiGroup: "运营分析小组", Method: "PUT"},
	{Path: "/operationsAnalysis/createConversation", Description: "创建项目会话", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/getConversations", Description: "获取项目会话", ApiGroup: "运营分析小组", Method: "GET"},

	{Path: "/operationsAnalysis/getTeam", Description: "获取运营分析小组", ApiGroup: "运营分析小组", Method: "GET"},
	{Path: "/operationsAnalysis/initializeTeam", Description: "初始化运营分析小组", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/getMemberConfig", Description: "获取分析员指令", ApiGroup: "运营分析小组", Method: "GET"},
	{Path: "/operationsAnalysis/updateMemberConfig", Description: "保存分析员指令", ApiGroup: "运营分析小组", Method: "PUT"},
	{Path: "/operationsAnalysis/getModelOptions", Description: "获取分析模型选项", ApiGroup: "运营分析小组", Method: "GET"},
	{Path: "/operationsAnalysis/createMember", Description: "添加项目组员", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/deleteMember", Description: "删除项目组员", ApiGroup: "运营分析小组", Method: "DELETE"},
	{Path: "/operationsAnalysis/createProjectShare", Description: "创建项目分享", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/createConversationShare", Description: "创建会话分享", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/getSharePreview", Description: "获取分享预览", ApiGroup: "运营分析小组", Method: "GET"},
	{Path: "/operationsAnalysis/importShare", Description: "继承分享快照", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/revokeShare", Description: "撤销分享", ApiGroup: "运营分析小组", Method: "POST"},
	{Path: "/operationsAnalysis/getMyShareList", Description: "获取我的分享", ApiGroup: "运营分析小组", Method: "GET"},
}

func Api(ctx context.Context) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("运营分析小组 API 注册失败: 数据库未初始化")
	}
	return global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, contract := range apiContracts {
			existing := make([]systemModel.SysApi, 0)
			if err := tx.Where("path = ? AND method = ?", contract.Path, contract.Method).Find(&existing).Error; err != nil {
				return fmt.Errorf("查询 API %s %s 失败: %w", contract.Method, contract.Path, err)
			}
			switch len(existing) {
			case 0:
				if err := tx.Create(&contract).Error; err != nil {
					return fmt.Errorf("创建 API %s %s 失败: %w", contract.Method, contract.Path, err)
				}
			case 1:
				if err := tx.Model(&systemModel.SysApi{}).Where("id = ?", existing[0].ID).Updates(map[string]any{
					"description": contract.Description, "api_group": contract.ApiGroup,
				}).Error; err != nil {
					return fmt.Errorf("更新 API %s %s 失败: %w", contract.Method, contract.Path, err)
				}
			default:
				return fmt.Errorf("API %s %s 存在 %d 条重复记录", contract.Method, contract.Path, len(existing))
			}
		}
		return nil
	})
}
