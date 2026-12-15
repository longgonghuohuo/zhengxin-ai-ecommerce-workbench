package service

import (
	"fmt"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	"gorm.io/gorm"
)

func TestBuildPlanItemCopiesMasterAndSnapshotsAsset(t *testing.T) {
	assetID := uint(42)
	asset := model.CapabilityAsset{
		AssetUUID: uuid.New(), Name: "评价分析智能体", AssetType: model.AssetTypeAgent,
		BusinessModule: "选品与竞品", Scene: "评价分析", Problem: "提炼痛点",
		PrimaryCategory: "服饰鞋包", SecondaryCategory: "女装",
		Input: "评价数据", Output: "洞察清单", Tags: []string{"评价", "用户洞察"}, MasterContent: "公共母版",
	}
	asset.ID = assetID

	item := buildPlanItem(asset, request.ClientPlanItemInput{AssetID: assetID, Priority: "首批落地", Reason: "先做评价", SortOrder: 3})
	if item.AssetID == nil || *item.AssetID != assetID || item.AssetUUID != asset.AssetUUID {
		t.Fatalf("asset identity snapshot missing: %#v", item)
	}
	if item.AssetName != asset.Name || item.BusinessModule != asset.BusinessModule || item.Scene != asset.Scene {
		t.Fatalf("asset fields not snapshotted: %#v", item)
	}
	if item.PrimaryCategory != "服饰鞋包" || item.SecondaryCategory != "女装" {
		t.Fatalf("asset category not snapshotted: %#v", item)
	}
	if item.AdaptedContent != "公共母版" {
		t.Fatalf("adaptedContent = %q, want copied master", item.AdaptedContent)
	}
	if item.Priority != "首批落地" || item.Reason != "先做评价" || item.SortOrder != 3 {
		t.Fatalf("plan fields not copied: %#v", item)
	}

	item.AdaptedContent = "客户适配稿"
	if asset.MasterContent != "公共母版" {
		t.Fatalf("mutating plan item changed public master: %q", asset.MasterContent)
	}
}

func TestBuildPlanItemKeepsExplicitAdaptedContent(t *testing.T) {
	asset := model.CapabilityAsset{AssetUUID: uuid.New(), Name: "Skill", AssetType: model.AssetTypeSkill, MasterContent: "公共 Skill"}
	asset.ID = 9
	item := buildPlanItem(asset, request.ClientPlanItemInput{AssetID: 9, AdaptedContent: "客户 Skill"})
	if item.AdaptedContent != "客户 Skill" {
		t.Fatalf("adaptedContent = %q, want explicit customer copy", item.AdaptedContent)
	}
}

func TestBuildPlanItemFromSnapshotKeepsDeletedAssetEditable(t *testing.T) {
	assetID := uint(9)
	snapshot := model.ClientPlanItem{
		AssetID: &assetID, AssetUUID: uuid.New(), AssetName: "已删除能力", AssetType: model.AssetTypeAgent,
		BusinessModule: "内容", Scene: "选题", Problem: "旧问题", Input: "旧输入", Output: "旧输出",
		PrimaryCategory: "通用", SecondaryCategory: "跨品类通用",
		Tags: []string{"旧标签"}, AdaptedContent: "原适配稿",
	}
	item := buildPlanItemFromSnapshot(snapshot, request.ClientPlanItemInput{
		AssetID: assetID, Priority: "首批落地", Reason: "继续沿用", AdaptedContent: "新适配稿", Note: "已复核", SortOrder: 2,
	})
	if item.ID != 0 || item.AssetID == nil || *item.AssetID != assetID {
		t.Fatalf("snapshot identity not reset correctly: %#v", item)
	}
	if item.AssetName != snapshot.AssetName || item.AdaptedContent != "新适配稿" || item.Reason != "继续沿用" {
		t.Fatalf("snapshot content not preserved and adapted: %#v", item)
	}
	if item.PrimaryCategory != snapshot.PrimaryCategory || item.SecondaryCategory != snapshot.SecondaryCategory {
		t.Fatalf("snapshot category not preserved: %#v", item)
	}
	item.Tags[0] = "已修改"
	if snapshot.Tags[0] != "旧标签" {
		t.Fatalf("snapshot tags share backing storage")
	}
}

func TestNormalizePlanMatchContextCleansListsAndKeepsOnePrimaryScene(t *testing.T) {
	context, err := normalizePlanMatchContext(model.ClientPlanMatchContext{
		CustomerProfiles:    []string{"xiaohongshu", " xiaohongshu ", "shelf-ecommerce"},
		BusinessModules:     []string{"产品开发", "IP与内容"},
		Scenes:              []string{"产品与用户需求矩阵", "爆款笔记"},
		PrimaryScene:        "产品与用户需求矩阵",
		PrimaryCategories:   []string{"服饰鞋包"},
		SecondaryCategories: []string{"内衣"},
		Products:            []string{" 无痕内衣 ", "无痕内衣"},
		Owner:               " 陪跑小王 ",
		CurrentStage:        "pilot",
	})
	if err != nil {
		t.Fatalf("normalize match context: %v", err)
	}
	if len(context.CustomerProfiles) != 2 || len(context.Products) != 1 || context.Products[0] != "无痕内衣" {
		t.Fatalf("lists were not trimmed and deduplicated: %#v", context)
	}
	if context.PrimaryScene != "产品与用户需求矩阵" || context.Owner != "陪跑小王" {
		t.Fatalf("primary scene or owner not preserved: %#v", context)
	}

	_, err = normalizePlanMatchContext(model.ClientPlanMatchContext{
		Scenes: []string{"爆款笔记"}, PrimaryScene: "详情页复刻",
	})
	if err == nil {
		t.Fatal("primary scene outside selected scenes must be rejected")
	}
}

func TestClientPlanPersistsStructuredPrescriptionContext(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.CapabilityAsset{}, &model.ClientPlan{}, &model.ClientPlanItem{}); err != nil {
		t.Fatalf("migrate plan tables: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	asset := model.CapabilityAsset{AssetUUID: uuid.New(), Name: "小红书爆款笔记智能体", AssetType: model.AssetTypeAgent, BusinessModule: "IP与内容", Scene: "爆款笔记", MasterContent: "公共母版", Status: 1}
	asset.ID = 42
	if err := db.Create(&asset).Error; err != nil {
		t.Fatalf("create asset: %v", err)
	}
	created, err := (&ClientPlanService{}).CreateClientPlan(request.CreateClientPlanRequest{ClientPlanInput: request.ClientPlanInput{
		CustomerName: "内衣客户 A",
		MatchContext: model.ClientPlanMatchContext{
			CustomerProfiles: []string{"xiaohongshu"}, Scenes: []string{"爆款笔记"}, PrimaryScene: "爆款笔记",
			PrimaryCategories: []string{"服饰鞋包"}, SecondaryCategories: []string{"内衣"}, Products: []string{"无痕内衣"}, CurrentStage: "pilot",
		},
		Items: []request.ClientPlanItemInput{{AssetID: asset.ID, Priority: model.ClientPlanPriorityPrimary}},
	}}, 7)
	if err != nil {
		t.Fatalf("create client plan: %v", err)
	}
	var persisted model.ClientPlan
	if err := db.Where("plan_uuid = ?", created.PlanUUID).First(&persisted).Error; err != nil {
		t.Fatalf("read persisted plan identity: %v", err)
	}
	if persisted.MatchContext.PrimaryScene != "爆款笔记" || len(persisted.MatchContext.Products) != 1 || persisted.MatchContext.Products[0] != "无痕内衣" {
		t.Fatalf("structured context not persisted: %#v", persisted.MatchContext)
	}
	if created.Items[0].Priority != model.ClientPlanPriorityPrimary {
		t.Fatalf("stage priority not persisted: %#v", created.Items[0])
	}
}

func TestUpdateClientPlanPersistsEditedPrescriptionContext(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.CapabilityAsset{}, &model.ClientPlan{}, &model.ClientPlanItem{}); err != nil {
		t.Fatalf("migrate plan tables: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	asset := model.CapabilityAsset{AssetUUID: uuid.New(), Name: "标题智能体", AssetType: model.AssetTypeAgent, MasterContent: "母版", Status: 1}
	asset.ID = 51
	plan := model.ClientPlan{PlanUUID: uuid.New(), CustomerName: "客户 B", MatchContext: model.ClientPlanMatchContext{Scenes: []string{"旧场景"}, PrimaryScene: "旧场景", CurrentStage: "pilot"}, Status: model.ClientPlanStatusDraft}
	plan.ID = 71
	if err := db.Create(&asset).Error; err != nil {
		t.Fatalf("create asset: %v", err)
	}
	if err := db.Create(&plan).Error; err != nil {
		t.Fatalf("create plan: %v", err)
	}

	updated, err := (&ClientPlanService{}).UpdateClientPlan(request.UpdateClientPlanRequest{
		ID: plan.ID,
		ClientPlanInput: request.ClientPlanInput{
			CustomerName: "客户 B",
			MatchContext: model.ClientPlanMatchContext{
				Scenes: []string{"爆款标题", "爆款笔记"}, PrimaryScene: "爆款标题", Products: []string{"无痕内衣"}, CurrentStage: "iteration",
			},
			Items: []request.ClientPlanItemInput{{AssetID: asset.ID, Priority: model.ClientPlanPriorityPrimary}},
		},
	}, 9)
	if err != nil {
		t.Fatalf("update client plan: %v", err)
	}
	if updated.MatchContext.PrimaryScene != "爆款标题" {
		t.Fatalf("returned updated context = %#v", updated.MatchContext)
	}
	var persisted model.ClientPlan
	if err := db.First(&persisted, plan.ID).Error; err != nil {
		t.Fatalf("read updated plan: %v", err)
	}
	if persisted.MatchContext.PrimaryScene != "爆款标题" || persisted.MatchContext.CurrentStage != "iteration" || len(persisted.MatchContext.Products) != 1 {
		t.Fatalf("edited context not persisted: %#v", persisted.MatchContext)
	}
}
