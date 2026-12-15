package initialize

import (
	"context"
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestMenuMovesLegacyNestedRecordBackToTopLevel(t *testing.T) {
	db := newStyleCloneMenuTestDB(t)
	legacy := systemModel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 125},
		ParentId:  91,
		Path:      "style-clone",
		Name:      "StyleClone",
		Component: "plugins/style-clone/pages/style-clone-page.tsx",
		Sort:      90,
		Meta:      systemModel.Meta{Title: "风格复制·批量出图"},
	}
	if err := db.Create(&legacy).Error; err != nil {
		t.Fatalf("seed legacy menu: %v", err)
	}
	if err := db.Create(&systemModel.SysAuthority{AuthorityId: 9999, AuthorityName: "team owner"}).Error; err != nil {
		t.Fatalf("seed authority: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	Menu(context.Background())

	var stored systemModel.SysBaseMenu
	if err := db.Where("name = ?", "StyleClone").First(&stored).Error; err != nil {
		t.Fatalf("query style clone menu: %v", err)
	}
	if stored.ParentId != 0 {
		t.Fatalf("expected top-level parent 0, got %d", stored.ParentId)
	}
	if stored.Sort != 17 {
		t.Fatalf("expected sort 17, got %d", stored.Sort)
	}
}

func TestGrantMenusToAllAuthoritiesIsCompleteAndIdempotent(t *testing.T) {
	db := newStyleCloneMenuTestDB(t)
	menu := systemModel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 125},
		Path:      "style-clone",
		Name:      "StyleClone",
		Component: "plugins/style-clone/pages/style-clone-page.tsx",
		Meta:      systemModel.Meta{Title: "风格复制·批量出图"},
	}
	if err := db.Create(&menu).Error; err != nil {
		t.Fatalf("seed menu: %v", err)
	}
	for _, authority := range []systemModel.SysAuthority{
		{AuthorityId: 888, AuthorityName: "admin"},
		{AuthorityId: 9999, AuthorityName: "team owner"},
	} {
		if err := db.Create(&authority).Error; err != nil {
			t.Fatalf("seed authority %d: %v", authority.AuthorityId, err)
		}
	}
	if err := db.Exec(
		"INSERT INTO sys_authority_menus (sys_base_menu_id, sys_authority_authority_id) VALUES (?, ?)",
		menu.ID,
		888,
	).Error; err != nil {
		t.Fatalf("seed existing grant: %v", err)
	}

	previousDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previousDB })

	if err := grantMenusToAllAuthorities([]string{"StyleClone"}); err != nil {
		t.Fatalf("first grant: %v", err)
	}
	if err := grantMenusToAllAuthorities([]string{"StyleClone"}); err != nil {
		t.Fatalf("second grant: %v", err)
	}

	for _, authorityID := range []uint{888, 9999} {
		var count int64
		if err := db.Table("sys_authority_menus").
			Where("sys_base_menu_id = ? AND sys_authority_authority_id = ?", menu.ID, authorityID).
			Count(&count).Error; err != nil {
			t.Fatalf("count authority %d grants: %v", authorityID, err)
		}
		if count != 1 {
			t.Fatalf("expected one grant for authority %d, got %d", authorityID, count)
		}
	}
}

func newStyleCloneMenuTestDB(t *testing.T) *gorm.DB {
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
	if err := db.AutoMigrate(&systemModel.SysBaseMenu{}, &systemModel.SysAuthority{}); err != nil {
		t.Fatalf("migrate menu database: %v", err)
	}
	return db
}
