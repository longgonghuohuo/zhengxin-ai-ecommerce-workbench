package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model"
	"go.uber.org/zap"
)

func Gorm(_ context.Context) {
	if global.GVA_DB == nil {
		return
	}
	if err := global.GVA_DB.AutoMigrate(&model.WorkspaceRoleTask{}); err != nil {
		global.GVA_LOG.Error("迁移 enterprise_ai_workspace 表失败", zap.Error(err),
			zap.String("table", model.WorkspaceRoleTask{}.TableName()))
	}
}
