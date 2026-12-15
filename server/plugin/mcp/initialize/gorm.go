package initialize

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model"
	"go.uber.org/zap"
)

func Gorm() {
	err := global.GVA_DB.AutoMigrate(
		&model.McpServer{},
	)
	if err != nil {
		global.GVA_LOG.Error("MCP插件数据库迁移失败", zap.Error(err))
	} else {
		if err := global.GVA_DB.Exec(
			"UPDATE mcp_server SET visibility_scope = 'organization' WHERE visibility_scope IS NULL OR visibility_scope = ''",
		).Error; err != nil {
			global.GVA_LOG.Warn("回填MCP可见范围失败", zap.Error(err))
		}
		if err := global.GVA_DB.Exec(
			"UPDATE mcp_server SET risk_level = 'medium' WHERE risk_level IS NULL OR risk_level = ''",
		).Error; err != nil {
			global.GVA_LOG.Warn("回填MCP风险等级失败", zap.Error(err))
		}
		global.GVA_LOG.Info("MCP插件数据库迁移成功")
	}
}
