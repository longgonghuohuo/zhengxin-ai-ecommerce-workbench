package initialize

import (
	"context"
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// legacyResultUniqueIndex is the pre-module-mode unique index on
// (task_id, reference_asset_id). Module-mode results all carry
// reference_asset_id = 0, so the old two-column index would reject every task
// with more than one module. AutoMigrate creates the new three-column index but
// never drops the superseded one, so it has to go explicitly.
const legacyResultUniqueIndex = "idx_dpg_task_reference"

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("detail_page_generator 数据库未初始化")
		return
	}
	if err := migrateTables(ctx, global.GVA_DB); err != nil {
		global.GVA_LOG.Error("迁移 detail_page_generator 数据表失败", zap.Error(err))
	}
}

// The new four-column uniqueness is created before obsolete constraints are
// removed. PostgreSQL transactional DDL keeps both schema changes atomic; old
// results receive slot_index=0 and retain their IDs, assets and status.
func migrateTables(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.AutoMigrate(&model.Task{}, &model.TaskAsset{}, &model.Result{}); err != nil {
			return err
		}
		migrator := tx.Migrator()
		if !migrator.HasIndex(&model.Result{}, "idx_dpg_task_content_slot") {
			return fmt.Errorf("新结果唯一索引尚未建立，保留旧约束")
		}
		for _, name := range []string{legacyResultUniqueIndex, "idx_dpg_task_slot"} {
			if !migrator.HasIndex(&model.Result{}, name) {
				continue
			}
			if err := migrator.DropIndex(&model.Result{}, name); err != nil {
				return fmt.Errorf("删除旧结果唯一索引 %s 失败: %w", name, err)
			}
		}
		return nil
	})
}
