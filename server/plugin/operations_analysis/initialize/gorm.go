package initialize

import (
	"context"
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
)

func Gorm(ctx context.Context) error {
	if global.GVA_DB == nil {
		return fmt.Errorf("运营分析小组数据库未初始化")
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(&model.Member{}, &model.Share{}, &model.ShareImport{}); err != nil {
		return fmt.Errorf("运营分析小组迁移失败: %w", err)
	}
	if global.GVA_DB.Migrator().HasIndex(&model.Member{}, "idx_operations_member_org_key") {
		if err := global.GVA_DB.Migrator().DropIndex(&model.Member{}, "idx_operations_member_org_key"); err != nil {
			return err
		}
	}
	return nil
}
