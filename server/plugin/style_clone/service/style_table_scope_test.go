package service

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestStyleLibraryPreservesPrivateScopeAndLegacyReuse(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "scope.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	oldDB, oldLog := global.GVA_DB, global.GVA_LOG
	global.GVA_DB, global.GVA_LOG = db, zap.NewNop()
	t.Cleanup(func() {
		global.GVA_DB, global.GVA_LOG = oldDB, oldLog
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := db.AutoMigrate(&model.StyleTable{}); err != nil {
		t.Fatal(err)
	}
	orgA, orgB, userA, userB := uint(1), uint(2), uint(11), uint(22)
	rows := []model.StyleTable{
		{Name: "组织 A 旧风格", OrgID: &orgA, CreatedBy: &userA, Fields: "{}", StylePrompt: "自然光旧风格", CoverURL: "https://example.com/a.png"},
		{Name: "组织 B 私有", OrgID: &orgB, CreatedBy: &userB, Fields: "{}", StylePrompt: "private"},
		{Name: "个人 A", CreatedBy: &userA, Fields: "{}"},
		{Name: "个人 B", CreatedBy: &userB, Fields: "{}"},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	visible, total, err := Service.Table.List(&request.StyleTableSearchRequest{}, userA, orgA)
	if err != nil || total != 1 || len(visible) != 1 || visible[0].ID != rows[0].ID {
		t.Fatalf("org list: %v %d %v", visible, total, err)
	}
	legacy, err := Service.Table.Get(rows[0].ID, userA, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if resolveBatchStylePrompt("tamper", legacy) != "自然光旧风格" {
		t.Fatal("legacy reusable prompt lost")
	}
	if _, err := Service.Table.Get(rows[1].ID, userA, orgA); err == nil {
		t.Fatal("cross-org read accepted")
	}
	if err := Service.Table.Delete(rows[1].ID, userA, orgA); err == nil {
		t.Fatal("cross-org delete accepted")
	}
	if _, err := Service.Table.Get(rows[1].ID, userB, orgB); err != nil {
		t.Fatalf("other org record changed: %v", err)
	}
	personal, total, err := Service.Table.List(&request.StyleTableSearchRequest{}, userA, 0)
	if err != nil || total != 1 || len(personal) != 1 || personal[0].ID != rows[2].ID {
		t.Fatalf("personal scope: %v %d %v", personal, total, err)
	}
}
