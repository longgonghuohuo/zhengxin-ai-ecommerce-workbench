package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const legacyTenantUniqueIndex = "idx_annotation_agent_profiles_tenant_id"

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("annotation_agent 数据库未初始化")
		return
	}
	if err := migrateAnnotationAgentSchema(ctx, global.GVA_DB); err != nil {
		global.GVA_LOG.Error("迁移 annotation_agent 数据表失败", zap.Error(err))
	}
}

func migrateAnnotationAgentSchema(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(ctx)
	// v1 declared tenant_id as unique, which enforced a singleton profile. Drop
	// that physical index before AutoMigrate recreates the same name as a normal
	// lookup index for the multi-agent workspace.
	if db.Migrator().HasIndex(&model.Profile{}, legacyTenantUniqueIndex) {
		if err := db.Migrator().DropIndex(&model.Profile{}, legacyTenantUniqueIndex); err != nil {
			return fmt.Errorf("移除旧的企业单智能体唯一索引失败: %w", err)
		}
	}
	if err := db.AutoMigrate(
		&model.Profile{}, &model.Maintainer{}, &model.PromptVersion{}, &model.GrayAssignment{},
		&model.VersionEvent{}, &model.SessionBinding{}, &model.MessageAnnotation{}, &model.ExportEvent{},
		&model.DeletionRequest{},
	); err != nil {
		return err
	}
	return nil
}
