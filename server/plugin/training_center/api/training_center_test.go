package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestValidateTrainingCenterAccountRejectsStaleTokens(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&systemmodel.SysUser{}); err != nil {
		t.Fatal(err)
	}
	originalDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = originalDB })

	user := systemmodel.SysUser{
		GVA_MODEL:   global.GVA_MODEL{ID: 101},
		Username:    "training-account",
		Enable:      1,
		AuthorityId: 9527,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := validateTrainingCenterAccount(user.ID, 9527); err != nil {
		t.Fatalf("正常账号应通过: %v", err)
	}
	if err := validateTrainingCenterAccount(user.ID, 8881); err == nil || !strings.Contains(err.Error(), "角色已更新") {
		t.Fatalf("旧角色 token 应被拒绝: %v", err)
	}
	if err := db.Model(&user).Update("enable", 2).Error; err != nil {
		t.Fatal(err)
	}
	if err := validateTrainingCenterAccount(user.ID, 9527); err == nil || !strings.Contains(err.Error(), "已冻结") {
		t.Fatalf("冻结账号应被拒绝: %v", err)
	}
	if err := db.Unscoped().Delete(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := validateTrainingCenterAccount(user.ID, 9527); err == nil || !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("删除账号应被拒绝: %v", err)
	}
}

func TestValidateTrainingCenterAccountFailsClosedWithoutDatabase(t *testing.T) {
	originalDB := global.GVA_DB
	global.GVA_DB = nil
	t.Cleanup(func() { global.GVA_DB = originalDB })
	if err := validateTrainingCenterAccount(101, 888); err == nil {
		t.Fatal("数据库不可用时超级管理员旧 token 也必须被拒绝")
	}
}
