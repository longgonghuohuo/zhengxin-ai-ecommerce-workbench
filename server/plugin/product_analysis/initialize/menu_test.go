package initialize

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestMenuNestsProductAnalysisUnderAiGen(t *testing.T) {
	db := newMenuTestDB(t)
	parent := systemModel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 101},
		ParentId:  0,
		Path:      "ai-gen",
		Name:      "AiGen",
		Component: "components/layout/RouterHolder.tsx",
		Meta:      systemModel.Meta{Title: "AI生成"},
	}
	if err := db.Create(&parent).Error; err != nil {
		t.Fatalf("seed AiGen parent: %v", err)
	}
	const productMenuID = 102
	rootMenu := systemModel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: productMenuID},
		ParentId:  0,
		Path:      "product-analysis",
		Name:      productAnalysisMenuName,
		Component: productAnalysisMenuComponent,
		Meta:      systemModel.Meta{Title: "产品分析助手"},
	}
	if err := db.Create(&rootMenu).Error; err != nil {
		t.Fatalf("seed product analysis root menu: %v", err)
	}
	if err := db.Create(&systemModel.SysAuthority{
		AuthorityId:   888,
		AuthorityName: "admin",
	}).Error; err != nil {
		t.Fatalf("seed authority: %v", err)
	}

	previousDB, previousLogger := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = previousDB, previousLogger
	})

	Menu(context.Background())

	var stored systemModel.SysBaseMenu
	if err := db.Where("name = ?", productAnalysisMenuName).First(&stored).Error; err != nil {
		t.Fatalf("query product analysis menu: %v", err)
	}
	if stored.ParentId != parent.ID {
		t.Fatalf("expected parent id %d, got %d", parent.ID, stored.ParentId)
	}
	if stored.Component != productAnalysisMenuComponent {
		t.Fatalf("unexpected component: %s", stored.Component)
	}
	if stored.ID != productMenuID {
		t.Fatalf("expected existing menu id %d to be preserved, got %d", productMenuID, stored.ID)
	}

	var grants int64
	if err := db.Table("sys_authority_menus").
		Where("sys_authority_authority_id = ? AND sys_base_menu_id = ?", 888, stored.ID).
		Count(&grants).Error; err != nil {
		t.Fatalf("count product analysis menu grants: %v", err)
	}
	if grants != 1 {
		t.Fatalf("expected one product analysis menu grant, got %d", grants)
	}
}

func newMenuTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sqlite connection: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(
		&systemModel.SysBaseMenu{},
		&systemModel.SysAuthority{},
	); err != nil {
		t.Fatalf("migrate menu test database: %v", err)
	}
	return db
}
