package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func newDryRunDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}
	return db
}

func TestPersonalSubjectScopeIncludesCreator(t *testing.T) {
	db := newDryRunDB(t)
	var subjects []model.AigSubject
	tx := scopeSubjectByOwner(db.Model(&model.AigSubject{}), 0, 42).Find(&subjects)
	sql := tx.Statement.SQL.String()
	if !strings.Contains(sql, "org_id IS NULL") || !strings.Contains(sql, "created_by") {
		t.Fatalf("personal subject scope missing ownership predicates: %s", sql)
	}
	if len(tx.Statement.Vars) != 1 || tx.Statement.Vars[0] != uint(42) {
		t.Fatalf("personal subject scope vars = %#v, want [42]", tx.Statement.Vars)
	}
}

func TestPersonalSchemeScopeIncludesCreator(t *testing.T) {
	db := newDryRunDB(t)
	var plans []model.AigSchemePlan
	tx := scopeSchemeByOwner(db.Model(&model.AigSchemePlan{}), 0, 84).Find(&plans)
	sql := tx.Statement.SQL.String()
	if !strings.Contains(sql, "org_id IS NULL") || !strings.Contains(sql, "created_by") {
		t.Fatalf("personal scheme scope missing ownership predicates: %s", sql)
	}
	if len(tx.Statement.Vars) != 1 || tx.Statement.Vars[0] != uint(84) {
		t.Fatalf("personal scheme scope vars = %#v, want [84]", tx.Statement.Vars)
	}
}
