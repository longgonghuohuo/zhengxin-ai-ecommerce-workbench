package initialize

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
)

func TestSeedAssetsInventory(t *testing.T) {
	assets := seedAssets()
	if len(assets) != 129 {
		t.Fatalf("seedAssets() count = %d, want 129", len(assets))
	}
	seedKeys := make(map[string]struct{}, len(assets))
	modules := make(map[string]struct{})
	agentCount := 0
	skillCount := 0
	for _, asset := range assets {
		if asset.AssetUUID.String() == "00000000-0000-0000-0000-000000000000" {
			t.Fatalf("asset %q has zero UUID", asset.Name)
		}
		if asset.SeedKey == nil || *asset.SeedKey == "" {
			t.Fatalf("asset %q has empty seed key", asset.Name)
		}
		if _, exists := seedKeys[*asset.SeedKey]; exists {
			t.Fatalf("duplicate seed key %q", *asset.SeedKey)
		}
		seedKeys[*asset.SeedKey] = struct{}{}
		modules[asset.BusinessModule] = struct{}{}
		switch asset.AssetType {
		case model.AssetTypeAgent:
			agentCount++
		case model.AssetTypeSkill:
			skillCount++
		default:
			t.Fatalf("asset %q has invalid type %q", asset.Name, asset.AssetType)
		}
		if strings.TrimSpace(asset.MasterContent) == "" {
			t.Fatalf("asset %q has empty master content", asset.Name)
		}
	}
	if agentCount != 75 || skillCount != 54 || len(modules) != 11 {
		t.Fatalf("counts agent=%d skill=%d modules=%d, want 75/54/11", agentCount, skillCount, len(modules))
	}
}

func TestSeedAssetsIncludeBossCandidateScreeningSkill(t *testing.T) {
	assets := seedAssets()
	byName := make(map[string]model.CapabilityAsset, len(assets))
	for _, asset := range assets {
		byName[asset.Name] = asset
	}

	asset, exists := byName["BOSS知识IP人才筛选Skill"]
	if !exists {
		t.Fatal("missing BOSS candidate screening seed asset")
	}
	if asset.AssetType != model.AssetTypeSkill {
		t.Fatalf("asset type = %q, want skill", asset.AssetType)
	}
	if asset.BusinessModule != "人事与组织" || asset.Scene != "招聘筛选" {
		t.Fatalf("asset module/scene = %s/%s, want 人事与组织/招聘筛选", asset.BusinessModule, asset.Scene)
	}
	if strings.TrimSpace(asset.Input) == "" || strings.TrimSpace(asset.Output) == "" || len(asset.Tags) == 0 {
		t.Fatal("BOSS skill input, output and tags must be populated")
	}
	if !strings.Contains(asset.MasterContent, "stage authorizations") || !strings.Contains(asset.MasterContent, "never performs unattended external sending") {
		t.Fatal("BOSS skill master content is missing stage authorization or manual-send boundary")
	}
	if len(asset.Files) != 2 {
		t.Fatalf("BOSS skill files = %d, want 2", len(asset.Files))
	}
	if asset.Files[0].Path != "references/role-standard.md" || asset.Files[1].Path != "references/manual-send-contract.md" {
		t.Fatalf("BOSS skill reference paths = %q, %q", asset.Files[0].Path, asset.Files[1].Path)
	}
}

func TestSeedAssetsKeepCuratedPromptOverrides(t *testing.T) {
	assets := seedAssets()
	byName := make(map[string]model.CapabilityAsset, len(assets))
	for _, asset := range assets {
		byName[asset.Name] = asset
	}
	if !strings.Contains(byName["人生缩影智能体"].MasterContent, "每次只问一个问题") {
		t.Fatalf("人生缩影智能体 curated prompt missing")
	}
	if !strings.Contains(byName["小红书买家分享图 Skill"].MasterContent, "禁止磨皮") {
		t.Fatalf("小红书买家分享图 Skill curated prompt missing")
	}
}

func TestSeedAssetsIncludeXiaohongshuCapabilityPack(t *testing.T) {
	assets := seedAssets()
	byName := make(map[string]model.CapabilityAsset, len(assets))
	for _, asset := range assets {
		byName[asset.Name] = asset
	}

	required := []string{
		"小红书电商内容策划智能体",
		"小红书对标笔记筛选 Skill",
		"小红书爆文结构拆解 Skill",
		"小红书爆款标题 Skill",
		"小红书爆文正文 Skill",
		"小红书标签组合 Skill",
		"小红书封面策划 Skill",
		"小红书图文编排 Skill",
		"小红书评论区运营 Skill",
		"小红书超级模板裂变 Skill",
		"小红书笔记复盘诊断 Skill",
		"小红书女装内容策略 Skill",
	}
	for _, name := range required {
		asset, exists := byName[name]
		if !exists {
			t.Errorf("missing Xiaohongshu seed asset %q", name)
			continue
		}
		if !strings.Contains(asset.MasterContent, "自检") {
			t.Errorf("asset %q master content missing self-check", name)
		}
	}

	commentSkill, exists := byName["小红书评论区运营 Skill"]
	if exists && !strings.Contains(commentSkill.MasterContent, "禁止虚构") {
		t.Errorf("comment operation skill missing compliance boundary")
	}
	womenswearSkill, exists := byName["小红书女装内容策略 Skill"]
	if exists {
		if womenswearSkill.PrimaryCategory != "服饰鞋包" || womenswearSkill.SecondaryCategory != "女装" {
			t.Errorf("womenswear category = %s/%s, want 服饰鞋包/女装", womenswearSkill.PrimaryCategory, womenswearSkill.SecondaryCategory)
		}
		if len(womenswearSkill.Files) != 2 {
			t.Errorf("womenswear skill files = %d, want 2", len(womenswearSkill.Files))
		}
	}
}
