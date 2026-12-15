package system

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestDictionaryDetailsUsePersistedParentIDsOnSQLite(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(new(system.SysDictionary), new(system.SysDictionaryDetail)); err != nil {
		t.Fatal(err)
	}

	ctx := context.WithValue(context.Background(), "db", db)
	ctx, err = new(initDict).InitializeData(ctx)
	if err != nil {
		t.Fatal(err)
	}
	parents, ok := ctx.Value(new(initDict).InitializerName()).([]system.SysDictionary)
	if !ok || len(parents) == 0 {
		t.Fatal("dictionary initializer did not expose persisted parents")
	}
	for _, parent := range parents {
		if parent.ID == 0 {
			t.Fatalf("dictionary %q has no persisted primary key", parent.Type)
		}
	}

	if _, err := new(initDictDetail).InitializeData(ctx); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(new(system.SysDictionaryDetail)).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("dictionary detail initializer created no rows")
	}
}
