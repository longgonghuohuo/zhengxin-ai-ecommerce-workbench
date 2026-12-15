package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	capabilityRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type capabilitySQLCollector struct {
	statements []string
}

func (collector *capabilitySQLCollector) LogMode(logger.LogLevel) logger.Interface      { return collector }
func (collector *capabilitySQLCollector) Info(context.Context, string, ...interface{})  {}
func (collector *capabilitySQLCollector) Warn(context.Context, string, ...interface{})  {}
func (collector *capabilitySQLCollector) Error(context.Context, string, ...interface{}) {}
func (collector *capabilitySQLCollector) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	statement, _ := fc()
	collector.statements = append(collector.statements, statement)
}

func TestCapabilityNaturalLanguageSearchUsesConceptsAndAllBusinessFields(t *testing.T) {
	collector := &capabilitySQLCollector{}
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               collector,
	})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	_, _, err = (&CapabilityAssetService{}).GetCapabilityAssetList(capabilityRequest.CapabilityAssetSearch{
		PageInfo: request.PageInfo{Page: 1, PageSize: 18, Keyword: "服装客户想提高主图点击率"},
	})
	if err != nil {
		t.Fatalf("GetCapabilityAssetList returned error: %v", err)
	}
	statements := strings.Join(collector.statements, "\n")
	if !strings.Contains(statements, "%主图%") || !strings.Contains(statements, "%点击率%") {
		t.Fatalf("natural-language search did not extract business concepts: %s", statements)
	}
	for _, column := range []string{"input_content", "output_content", "platforms", "tags"} {
		if !strings.Contains(statements, column) {
			t.Errorf("search SQL missing %s: %s", column, statements)
		}
	}
}

func TestBuildCapabilitySearchTermsPrefersKnownConceptsOverGenericWords(t *testing.T) {
	terms := buildCapabilitySearchTerms("销售 团队 话术")
	if strings.Join(terms, ",") != "销售,话术" {
		t.Fatalf("buildCapabilitySearchTerms returned %v, want [销售 话术]", terms)
	}
	for _, term := range buildCapabilitySearchTerms("script 生成") {
		if term == "IP" {
			t.Fatalf("English word script must not be treated as the IP business concept")
		}
	}
	if terms := strings.Join(buildCapabilitySearchTerms("短视频脚本"), ","); terms != "短视频,脚本" {
		t.Fatalf("overlapping concepts = %s, want 短视频,脚本", terms)
	}
	if escaped := escapeCapabilityLike("50%_off!"); escaped != "50!%!_off!!" {
		t.Fatalf("escapeCapabilityLike returned %q", escaped)
	}
}

func TestKnowledgeProfileDoesNotTreatScriptAsIP(t *testing.T) {
	asset := model.CapabilityAsset{Name: "script generator", AssetType: model.AssetTypeSkill, MasterContent: "script"}
	ranked := rankCapabilityAssets([]model.CapabilityAsset{asset}, capabilityRequest.CapabilityAssetSearch{
		MatchMode: "prescription", CustomerProfiles: []string{"knowledge-ip"},
	})
	if len(ranked) != 0 {
		t.Fatalf("script must not match the standalone IP concept: %#v", ranked)
	}
}

func TestStructuredFiltersUseExactJSONMembers(t *testing.T) {
	collector := &capabilitySQLCollector{}
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               collector,
	})
	if err != nil {
		t.Fatalf("open dry-run database: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	_, _, err = (&CapabilityAssetService{}).GetCapabilityAssetList(capabilityRequest.CapabilityAssetSearch{
		PageInfo:          request.PageInfo{Page: 1, PageSize: 18},
		Platform:          "Amazon",
		Tag:               "主图",
		PrimaryCategory:   "服饰鞋包",
		SecondaryCategory: "女装",
	})
	if err != nil {
		t.Fatalf("GetCapabilityAssetList returned error: %v", err)
	}
	statements := strings.Join(collector.statements, "\n")
	for _, expected := range []string{"COALESCE(platforms, '')", `"Amazon"`, "COALESCE(tags, '')", `"主图"`, "primary_category", "secondary_category"} {
		if !strings.Contains(statements, expected) {
			t.Fatalf("exact JSON member filter missing %q: %s", expected, statements)
		}
	}
}

func TestStructuredFiltersMatchExactSerializedMembers(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.CapabilityAsset{}); err != nil {
		t.Fatalf("migrate capability assets: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "小红书标题", AssetType: model.AssetTypeSkill, Platforms: []string{"小红书"}, Tags: []string{"爆文"}, MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "前缀干扰项", AssetType: model.AssetTypeSkill, Platforms: []string{"小红书笔记"}, Tags: []string{"爆文拆解"}, MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "多平台能力", AssetType: model.AssetTypeAgent, Platforms: []string{"淘宝", "小红书"}, Tags: []string{"爆文", "电商"}, MasterContent: "prompt", Status: 1},
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatalf("seed capability assets: %v", err)
	}

	service := &CapabilityAssetService{}
	list, total, err := service.GetCapabilityAssetList(capabilityRequest.CapabilityAssetSearch{
		PageInfo: request.PageInfo{Page: 1, PageSize: 18},
		Platform: "小红书",
	})
	if err != nil {
		t.Fatalf("filter platform: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("platform filter total/list = %d/%d, want 2/2", total, len(list))
	}

	list, total, err = service.GetCapabilityAssetList(capabilityRequest.CapabilityAssetSearch{
		PageInfo: request.PageInfo{Page: 1, PageSize: 18},
		Tag:      "爆文",
	})
	if err != nil {
		t.Fatalf("filter tag: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("tag filter total/list = %d/%d, want 2/2", total, len(list))
	}
}

func TestGetCapabilityFiltersGroupsScenesAndCountsModules(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.CapabilityAsset{}); err != nil {
		t.Fatalf("migrate capability assets: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "主图 A", AssetType: model.AssetTypeAgent, BusinessModule: "视觉设计", Scene: "主图点击预测", MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "主图 B", AssetType: model.AssetTypeSkill, BusinessModule: "视觉设计", Scene: "主图点击预测", MasterContent: "skill", Status: 1},
		{AssetUUID: uuid.New(), Name: "详情页", AssetType: model.AssetTypeAgent, BusinessModule: "视觉设计", Scene: "详情页复刻", MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "停用项", AssetType: model.AssetTypeAgent, BusinessModule: "视觉设计", Scene: "详情页复刻", MasterContent: "prompt", Status: 0},
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatalf("seed capability assets: %v", err)
	}
	if err := db.Model(&model.CapabilityAsset{}).Where("name = ?", "停用项").Update("status", 0).Error; err != nil {
		t.Fatalf("disable capability asset: %v", err)
	}

	options, err := (&CapabilityAssetService{}).GetCapabilityFilters()
	if err != nil {
		t.Fatalf("GetCapabilityFilters returned error: %v", err)
	}
	encoded, err := json.Marshal(options)
	if err != nil {
		t.Fatalf("marshal filter options: %v", err)
	}
	var contract map[string]any
	if err := json.Unmarshal(encoded, &contract); err != nil {
		t.Fatalf("unmarshal filter options: %v", err)
	}
	moduleOptions, ok := contract["moduleOptions"].([]any)
	if !ok || len(moduleOptions) != 1 {
		t.Fatalf("moduleOptions = %#v, want one active module", contract["moduleOptions"])
	}
	module := moduleOptions[0].(map[string]any)
	if module["value"] != "视觉设计" || module["count"] != float64(3) {
		t.Fatalf("moduleOptions[0] = %#v, want 视觉设计 count 3", module)
	}
	sceneGroups, ok := contract["sceneGroups"].(map[string]any)
	if !ok {
		t.Fatalf("sceneGroups = %#v, want object", contract["sceneGroups"])
	}
	scenes := sceneGroups["视觉设计"].([]any)
	firstScene := scenes[0].(map[string]any)
	if firstScene["value"] != "主图点击预测" || firstScene["count"] != float64(2) {
		t.Fatalf("first grouped scene = %#v, want 主图点击预测 count 2", firstScene)
	}
	categoryTree, ok := contract["categoryTree"].([]any)
	if !ok || len(categoryTree) == 0 {
		t.Fatalf("categoryTree = %#v, want non-empty ordered defaults", contract["categoryTree"])
	}
}

func TestRankCapabilityAssetsKeepsGenericAbilitiesAndPrioritizesPrimaryScene(t *testing.T) {
	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "小红书通用爆款笔记智能体", AssetType: model.AssetTypeAgent, BusinessModule: "IP与内容", Scene: "爆款笔记", Platforms: []string{"小红书"}, PrimaryCategory: "通用", SecondaryCategory: "跨品类通用", Problem: "生成小红书笔记", MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "内衣用户需求矩阵 Skill", AssetType: model.AssetTypeSkill, BusinessModule: "产品开发", Scene: "产品与用户需求矩阵", Platforms: []string{"小红书"}, PrimaryCategory: "服饰鞋包", SecondaryCategory: "内衣", Problem: "提炼用户需求", MasterContent: "skill", Status: 1},
		{AssetUUID: uuid.New(), Name: "详情页复刻", AssetType: model.AssetTypeAgent, BusinessModule: "视觉设计", Scene: "详情页复刻", Platforms: []string{"淘宝"}, PrimaryCategory: "通用", MasterContent: "prompt", Status: 1},
	}
	search := capabilityRequest.CapabilityAssetSearch{
		MatchMode:           "prescription",
		CustomerProfiles:    []string{"xiaohongshu"},
		BusinessModules:     []string{"产品开发", "IP与内容"},
		Scenes:              []string{"产品与用户需求矩阵", "爆款笔记"},
		PrimaryScene:        "产品与用户需求矩阵",
		Platforms:           []string{"小红书"},
		PrimaryCategories:   []string{"服饰鞋包"},
		SecondaryCategories: []string{"内衣"},
		Products:            []string{"无痕内衣"},
	}

	ranked := rankCapabilityAssets(assets, search)
	if len(ranked) != 2 {
		t.Fatalf("ranked abilities = %d, want 2 relevant abilities", len(ranked))
	}
	if ranked[0].Name != "内衣用户需求矩阵 Skill" || ranked[0].MatchGroup != model.MatchGroupPrimaryScene {
		t.Fatalf("first ranked asset = %#v, want primary-scene ability", ranked[0])
	}
	if ranked[1].Name != "小红书通用爆款笔记智能体" {
		t.Fatalf("generic Xiaohongshu ability was filtered out: %#v", ranked)
	}
	if len(ranked[0].MatchReasons) == 0 || ranked[0].MatchScore <= ranked[1].MatchScore {
		t.Fatalf("match explanation or score ordering missing: %#v", ranked)
	}
}

func TestRankCapabilityAssetsDoesNotPromotePartialSceneTagsToPrimary(t *testing.T) {
	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "内容数据分析 Skill", AssetType: model.AssetTypeSkill, BusinessModule: "IP与内容", Scene: "内容数据", Tags: []string{"内容", "数据"}, MasterContent: "skill", Status: 1},
		{AssetUUID: uuid.New(), Name: "天猫投放 ROI 复盘智能体", AssetType: model.AssetTypeAgent, BusinessModule: "财务与投放", Scene: "投放复盘", Tags: []string{"数据"}, MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "培训内容生产智能体", AssetType: model.AssetTypeAgent, BusinessModule: "人事与组织", Scene: "培训生产", Tags: []string{"内容"}, MasterContent: "prompt", Status: 1},
	}
	search := capabilityRequest.CapabilityAssetSearch{
		MatchMode:       "prescription",
		BusinessModules: []string{"IP与内容", "财务与投放", "人事与组织"},
		Scenes:          []string{"内容数据"},
		PrimaryScene:    "内容数据",
	}

	ranked := rankCapabilityAssets(assets, search)
	if len(ranked) != 3 {
		t.Fatalf("ranked abilities = %d, want all module matches retained", len(ranked))
	}
	if ranked[0].Name != "内容数据分析 Skill" || ranked[0].MatchGroup != model.MatchGroupPrimaryScene {
		t.Fatalf("exact primary scene did not rank first: %#v", ranked)
	}
	for _, asset := range ranked[1:] {
		if asset.MatchGroup == model.MatchGroupPrimaryScene {
			t.Fatalf("partial tag promoted unrelated asset to primary scene: %#v", asset)
		}
	}
}

func TestPrescriptionSearchUsesSoftCategoryMatchingInsteadOfHardIntersection(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.CapabilityAsset{}); err != nil {
		t.Fatalf("migrate capability assets: %v", err)
	}
	previous := global.GVA_DB
	global.GVA_DB = db
	t.Cleanup(func() { global.GVA_DB = previous })

	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "通用卖点提炼智能体", AssetType: model.AssetTypeAgent, BusinessModule: "产品开发", Scene: "卖点提炼", PrimaryCategory: "通用", SecondaryCategory: "跨品类通用", Problem: "提炼产品卖点", MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "保健食品竞品分析", AssetType: model.AssetTypeSkill, BusinessModule: "选品与竞品", Scene: "竞品分析", PrimaryCategory: "大健康", SecondaryCategory: "保健食品", Problem: "分析竞品", MasterContent: "skill", Status: 1},
	}
	if err := db.Create(&assets).Error; err != nil {
		t.Fatalf("seed capability assets: %v", err)
	}

	list, total, err := (&CapabilityAssetService{}).GetCapabilityAssetList(capabilityRequest.CapabilityAssetSearch{
		PageInfo:            request.PageInfo{Page: 1, PageSize: 18},
		MatchMode:           "prescription",
		BusinessModules:     []string{"产品开发"},
		Scenes:              []string{"卖点提炼"},
		PrimaryScene:        "卖点提炼",
		PrimaryCategories:   []string{"大健康"},
		SecondaryCategories: []string{"保健食品"},
	})
	if err != nil {
		t.Fatalf("prescription search: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("prescription category search total/list = %d/%d, want 2/2", total, len(list))
	}
	if list[0].Name != "通用卖点提炼智能体" || list[0].MatchGroup != model.MatchGroupPrimaryScene {
		t.Fatalf("primary scene did not rank first: %#v", list)
	}
}

func TestRankCapabilityAssetsKeepsGenericFallbackForCategoryOnlyDiagnosis(t *testing.T) {
	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "保健食品卖点 Skill", AssetType: model.AssetTypeSkill, BusinessModule: "产品开发", Scene: "卖点提炼", PrimaryCategory: "大健康", SecondaryCategory: "保健食品", MasterContent: "skill", Status: 1},
		{AssetUUID: uuid.New(), Name: "通用卖点智能体", AssetType: model.AssetTypeAgent, BusinessModule: "产品开发", Scene: "卖点提炼", PrimaryCategory: "通用", SecondaryCategory: "跨品类通用", MasterContent: "prompt", Status: 1},
	}

	ranked := rankCapabilityAssets(assets, capabilityRequest.CapabilityAssetSearch{
		MatchMode:           "prescription",
		PrimaryCategories:   []string{"大健康"},
		SecondaryCategories: []string{"保健食品"},
		Products:            []string{"维生素软糖"},
	})
	if len(ranked) != 2 {
		t.Fatalf("category-only prescription = %#v, want exact and generic abilities", ranked)
	}
	if ranked[0].Name != "保健食品卖点 Skill" || ranked[0].MatchGroup != model.MatchGroupCategoryProduct {
		t.Fatalf("category-specific ability did not rank first: %#v", ranked)
	}
	if ranked[1].Name != "通用卖点智能体" || ranked[1].MatchGroup != model.MatchGroupGeneral {
		t.Fatalf("generic fallback missing: %#v", ranked)
	}
}

func TestRankCapabilityAssetsSupportsParallelLiveAndRecruitingWorkflows(t *testing.T) {
	assets := []model.CapabilityAsset{
		{AssetUUID: uuid.New(), Name: "HR 简历筛选智能体", AssetType: model.AssetTypeAgent, BusinessModule: "人事与组织", Scene: "简历筛选", Problem: "筛选候选人", MasterContent: "prompt", Status: 1},
		{AssetUUID: uuid.New(), Name: "直播弹幕互动 Skill", AssetType: model.AssetTypeSkill, BusinessModule: "短视频与直播", Scene: "直播弹幕互动", Platforms: []string{"直播", "快手"}, Problem: "提高直播间互动", MasterContent: "skill", Status: 1},
		{AssetUUID: uuid.New(), Name: "财务利润核算", AssetType: model.AssetTypeAgent, BusinessModule: "财务与投放", Scene: "利润核算", MasterContent: "prompt", Status: 1},
	}
	search := capabilityRequest.CapabilityAssetSearch{
		MatchMode:        "prescription",
		CustomerProfiles: []string{"live-commerce"},
		BusinessModules:  []string{"短视频与直播", "人事与组织"},
		Scenes:           []string{"直播弹幕互动", "简历筛选"},
		PrimaryScene:     "简历筛选",
		Platforms:        []string{"快手"},
	}

	ranked := rankCapabilityAssets(assets, search)
	if len(ranked) != 2 {
		t.Fatalf("parallel prescription = %#v, want recruiting and live abilities", ranked)
	}
	if ranked[0].Name != "HR 简历筛选智能体" || ranked[0].MatchGroup != model.MatchGroupPrimaryScene {
		t.Fatalf("recruiting primary scene did not rank first: %#v", ranked)
	}
	if ranked[1].Name != "直播弹幕互动 Skill" || ranked[1].MatchGroup != model.MatchGroupChannel {
		t.Fatalf("parallel live workflow missing: %#v", ranked)
	}
}
