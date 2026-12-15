package service

import (
	"fmt"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"gorm.io/gorm"
)

// 只有个人技能(org_id 为空)走得进纯内存用例：CanManageOwnedResource 对 org_id=nil 的资源
// 只比对创建者，不查库、不碰 casbin。带 org_id 的分支属于组织权限链路，不在这里覆盖。
func setupSkillCategoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.AgentCategory{}, &model.AgentSkill{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })
	return db
}

func contextWithUser(userID uint) *gin.Context {
	context, _ := gin.CreateTestContext(nil)
	context.Set("claims", &systemRequest.CustomClaims{
		BaseClaims: systemRequest.BaseClaims{ID: userID, AuthorityId: 9527},
	})
	return context
}

// GVA_MODEL 的主键在 sqlite 下不自增，必须显式给 ID。
func ownedSkill(id uint, name string, owner uint, categoryID *uint) *model.AgentSkill {
	return &model.AgentSkill{
		GVA_MODEL: global.GVA_MODEL{ID: id}, Name: name,
		CreatedBy: owner, CategoryID: categoryID, VisibilityScope: "private",
	}
}

func TestAssignAgentSkillCategoryMovesOwnSkills(t *testing.T) {
	db := setupSkillCategoryTestDB(t)
	if err := db.Create(&model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 1}, Key: "ecom", Name: "电商经营", Status: 1}).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	for _, s := range []*model.AgentSkill{
		ownedSkill(10, "主图诊断", 7, nil),
		ownedSkill(11, "笔记选题", 7, nil),
	} {
		if err := db.Create(s).Error; err != nil {
			t.Fatalf("create skill: %v", err)
		}
	}

	updated, err := (&AgentSkillService{}).AssignAgentSkillCategory(
		contextWithUser(7), &request.AssignAgentSkillCategory{IDs: []uint{10, 11, 10}, CategoryID: 1})
	if err != nil {
		t.Fatalf("assign: %v", err)
	}
	if updated != 2 {
		t.Fatalf("重复 ID 必须去重后只算一次，want 2 got %d", updated)
	}

	var got model.AgentSkill
	if err := db.First(&got, 10).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.CategoryID == nil || *got.CategoryID != 1 {
		t.Fatalf("want categoryID=1, got %v", got.CategoryID)
	}
}

// categoryID=0 是「清空归入其他」，必须落成 NULL——落成 0 会指向不存在的分类，
// 货架按 category_id 分组时会多出一个空组。
func TestAssignAgentSkillCategoryZeroClearsToNull(t *testing.T) {
	db := setupSkillCategoryTestDB(t)
	if err := db.Create(ownedSkill(20, "已有分类的技能", 7, uintPtr(3))).Error; err != nil {
		t.Fatalf("create skill: %v", err)
	}

	if _, err := (&AgentSkillService{}).AssignAgentSkillCategory(
		contextWithUser(7), &request.AssignAgentSkillCategory{IDs: []uint{20}, CategoryID: 0}); err != nil {
		t.Fatalf("assign: %v", err)
	}

	var got model.AgentSkill
	if err := db.First(&got, 20).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if got.CategoryID != nil {
		t.Fatalf("want NULL, got %v", *got.CategoryID)
	}
}

func TestAssignAgentSkillCategoryRejectsSkillsOfOthers(t *testing.T) {
	db := setupSkillCategoryTestDB(t)
	if err := db.Create(&model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: 1}, Key: "ecom", Name: "电商经营", Status: 1}).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	if err := db.Create(ownedSkill(30, "我的技能", 7, nil)).Error; err != nil {
		t.Fatalf("create skill: %v", err)
	}
	if err := db.Create(ownedSkill(31, "别人的技能", 8, nil)).Error; err != nil {
		t.Fatalf("create skill: %v", err)
	}

	_, err := (&AgentSkillService{}).AssignAgentSkillCategory(
		contextWithUser(7), &request.AssignAgentSkillCategory{IDs: []uint{30, 31}, CategoryID: 1})
	if err == nil {
		t.Fatal("批里混入别人的技能必须整批拒绝")
	}

	// 整批拒绝 = 事务回滚，自己那个也不能被改。
	var mine model.AgentSkill
	if err := db.First(&mine, 30).Error; err != nil {
		t.Fatalf("reload: %v", err)
	}
	if mine.CategoryID != nil {
		t.Fatalf("拒绝时必须整批回滚，got categoryID=%v", *mine.CategoryID)
	}
}

func TestAssignAgentSkillCategoryRejectsUnknownCategory(t *testing.T) {
	db := setupSkillCategoryTestDB(t)
	if err := db.Create(ownedSkill(40, "我的技能", 7, nil)).Error; err != nil {
		t.Fatalf("create skill: %v", err)
	}

	if _, err := (&AgentSkillService{}).AssignAgentSkillCategory(
		contextWithUser(7), &request.AssignAgentSkillCategory{IDs: []uint{40}, CategoryID: 999}); err == nil {
		t.Fatal("目标分类不存在必须报错")
	}
}
