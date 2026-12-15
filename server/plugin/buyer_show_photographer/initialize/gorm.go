package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
	"go.uber.org/zap"
)

// legacyColumns 是插件早期从 main_image_replicator 复制过来、现已废弃的列。
// reference_count 与 reference_asset_id 是 NOT NULL 且无默认值，新代码不再写它们，
// 留着会让每一次插入直接失败；其余是不再有语义的死列。
// 本插件从未发布到生产，只有开发机可能已经建过表，因此按名单精确清理是安全的。
var legacyColumns = map[string][]string{
	"buyer_show_photographer_tasks": {
		"reference_count", "plan", "plan_version", "vision_model_id", "vision_model_name", "queue_version",
	},
	"buyer_show_photographer_results": {
		"reference_asset_id", "plan_summary",
	},
}

// 注意：不要在这里按名字删 idx_mir_* 这类索引。
// PostgreSQL 的索引名在 schema 内全局唯一，idx_mir_task_slot 等三个名字属于
// main_image_replicator 的表；本插件的表从来建不出同名索引（名字早被占用），
// 因此那样的「清理」只会误删另一个插件的唯一索引。本插件的索引一律以 idx_bsp_ 开头。

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Error("buyer_show_photographer 数据库未初始化")
		return
	}
	dropLegacySchema(ctx)
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.Task{}, &model.TaskAsset{}, &model.Result{}); err != nil {
		global.GVA_LOG.Error("迁移 buyer_show_photographer 数据表失败", zap.Error(err))
	}
}

func dropLegacySchema(ctx context.Context) {
	db := global.GVA_DB.WithContext(ctx)
	migrator := db.Migrator()
	for table, columns := range legacyColumns {
		if !migrator.HasTable(table) {
			continue
		}
		for _, column := range columns {
			if !migrator.HasColumn(table, column) {
				continue
			}
			if err := migrator.DropColumn(table, column); err != nil {
				global.GVA_LOG.Error("清理 buyer_show_photographer 遗留列失败",
					zap.Error(err), zap.String("table", table), zap.String("column", column))
				continue
			}
			global.GVA_LOG.Info("已清理 buyer_show_photographer 遗留列",
				zap.String("table", table), zap.String("column", column))
		}
	}
}
