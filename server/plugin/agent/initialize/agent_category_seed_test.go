package initialize

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"gorm.io/gorm"
)

func TestSeedAgentCategoriesIsIdempotentAfterSoftDelete(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AgentCategory{}); err != nil {
		t.Fatalf("migrate category: %v", err)
	}
	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	if err := seedAgentCategories(context.Background()); err != nil {
		t.Fatalf("first seed: %v", err)
	}
	var defaultCount int64
	if err := db.Model(&model.AgentCategory{}).Count(&defaultCount).Error; err != nil {
		t.Fatal(err)
	}
	if defaultCount != 12 {
		t.Fatalf("default categories = %d, want 12", defaultCount)
	}
	var category model.AgentCategory
	if err := db.Where("key = ?", "image-design").First(&category).Error; err != nil {
		t.Fatalf("find seeded category: %v", err)
	}
	if err := db.Where("key = ?", category.Key).Delete(&model.AgentCategory{}).Error; err != nil {
		t.Fatalf("soft delete category: %v", err)
	}

	if err := seedAgentCategories(context.Background()); err != nil {
		t.Fatalf("seed after soft delete must not hit the unique key: %v", err)
	}
	var count int64
	if err := db.Unscoped().Model(&model.AgentCategory{}).
		Where("key = ?", "image-design").Count(&count).Error; err != nil {
		t.Fatalf("count category: %v", err)
	}
	if count != 1 {
		t.Fatalf("category count = %d, want 1", count)
	}
}
