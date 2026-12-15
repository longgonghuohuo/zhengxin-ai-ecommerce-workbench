package initialize

import (
	"context"
	"fmt"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemmodel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"gorm.io/gorm"
)

func TestDisableRetractsTrainingCenterAccessAndIsIdempotent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&systemmodel.SysBaseMenu{},
		&systemmodel.SysAuthorityMenu{},
		&adapter.CasbinRule{},
	); err != nil {
		t.Fatal(err)
	}
	originalDB := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = originalDB })

	trainingMenu := systemmodel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 101},
		Name:      "TrainingCenter",
		Path:      "training-center",
	}
	otherMenu := systemmodel.SysBaseMenu{
		GVA_MODEL: global.GVA_MODEL{ID: 102},
		Name:      "Other",
		Path:      "other",
	}
	if err := db.Create(&trainingMenu).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&otherMenu).Error; err != nil {
		t.Fatal(err)
	}
	grants := []systemmodel.SysAuthorityMenu{
		{MenuId: fmt.Sprint(trainingMenu.ID), AuthorityId: "888"},
		{MenuId: fmt.Sprint(trainingMenu.ID), AuthorityId: "9527"},
		{MenuId: fmt.Sprint(otherMenu.ID), AuthorityId: "888"},
	}
	if err := db.Create(&grants).Error; err != nil {
		t.Fatal(err)
	}
	rules := []adapter.CasbinRule{
		{Ptype: "p", V0: "888", V1: "/trainingCenter/getCourse", V2: "GET"},
		{Ptype: "p", V0: "9527", V1: "/trainingCenter/getCourseList", V2: "GET"},
		{Ptype: "p", V0: "888", V1: "/other/list", V2: "GET"},
	}
	if err := db.Create(&rules).Error; err != nil {
		t.Fatal(err)
	}

	result, err := Disable(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.MenuGrantsRemoved != 2 || result.MenusHidden != 1 || result.CasbinRulesRemoved != 2 {
		t.Fatalf("撤销数量不正确: %#v", result)
	}

	var stored systemmodel.SysBaseMenu
	if err := db.First(&stored, trainingMenu.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !stored.Hidden {
		t.Fatal("培训中心菜单应被隐藏")
	}
	var trainingGrantCount, otherGrantCount, trainingRuleCount, otherRuleCount int64
	db.Model(&systemmodel.SysAuthorityMenu{}).Where("sys_base_menu_id = ?", trainingMenu.ID).Count(&trainingGrantCount)
	db.Model(&systemmodel.SysAuthorityMenu{}).Where("sys_base_menu_id = ?", otherMenu.ID).Count(&otherGrantCount)
	db.Model(&adapter.CasbinRule{}).Where("v1 LIKE ?", "/trainingCenter/%").Count(&trainingRuleCount)
	db.Model(&adapter.CasbinRule{}).Where("v1 = ?", "/other/list").Count(&otherRuleCount)
	if trainingGrantCount != 0 || trainingRuleCount != 0 || otherGrantCount != 1 || otherRuleCount != 1 {
		t.Fatalf(
			"撤销边界错误: training grants=%d rules=%d, other grants=%d rules=%d",
			trainingGrantCount,
			trainingRuleCount,
			otherGrantCount,
			otherRuleCount,
		)
	}

	second, err := Disable(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if second.MenuGrantsRemoved != 0 || second.MenusHidden != 0 || second.CasbinRulesRemoved != 0 {
		t.Fatalf("重复撤销应无新增变化: %#v", second)
	}
}
