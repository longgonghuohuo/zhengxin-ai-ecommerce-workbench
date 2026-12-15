package service

import (
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
)

func category(id uint, key string) model.AgentCategory {
	return model.AgentCategory{GVA_MODEL: global.GVA_MODEL{ID: id}, Key: key, Name: key, Status: 1}
}

func skill(id uint, name string, categoryID *uint) model.AgentSkill {
	return model.AgentSkill{GVA_MODEL: global.GVA_MODEL{ID: id}, Name: name, CategoryID: categoryID}
}

func uintPtr(v uint) *uint { return &v }

// 技能要按一级分类并进已有分组，且不能打乱分类顺序。
func TestAttachShelfSkillsMergesIntoExistingGroups(t *testing.T) {
	cats := []model.AgentCategory{category(1, "ecom"), category(2, "xhs")}
	ecom := cats[0]
	groups := []agentResponse.AgentCategoryGroup{
		{Category: &ecom, Total: 3, Agents: []model.Agent{{}, {}, {}}},
	}
	skills := []model.AgentSkill{
		skill(10, "主图诊断", uintPtr(1)),
		skill(11, "笔记选题", uintPtr(2)),
	}

	merged := attachShelfSkills(groups, cats, skills, 12)

	if len(merged) != 2 {
		t.Fatalf("want 2 groups (ecom 已有 + xhs 只有技能补建), got %d", len(merged))
	}
	if merged[0].Category.Key != "ecom" || merged[1].Category.Key != "xhs" {
		t.Fatalf("分组顺序必须跟随分类顺序, got %s,%s", merged[0].Category.Key, merged[1].Category.Key)
	}
	if len(merged[0].Skills) != 1 || merged[0].SkillTotal != 1 {
		t.Fatalf("ecom 应带 1 个技能, got %d/%d", len(merged[0].Skills), merged[0].SkillTotal)
	}
	if merged[0].Total != 3 || len(merged[0].Agents) != 3 {
		t.Fatal("并入技能不能动原有的智能体预览与总数")
	}
	// 只有技能的分类要被补建出来，否则这些技能在 chips 上无处可去
	if merged[1].SkillTotal != 1 || len(merged[1].Agents) != 0 {
		t.Fatalf("xhs 应是只含技能的新分组, got skills=%d agents=%d", merged[1].SkillTotal, len(merged[1].Agents))
	}
}

// 无分类、以及分类已停用/已删的技能，都要落到末尾的「其他」组，绝不能凭空消失。
func TestAttachShelfSkillsFallsBackToOtherGroup(t *testing.T) {
	cats := []model.AgentCategory{category(1, "ecom")}
	skills := []model.AgentSkill{
		skill(10, "无分类技能", nil),
		skill(11, "分类已停用", uintPtr(99)),
		skill(12, "电商技能", uintPtr(1)),
	}

	merged := attachShelfSkills(nil, cats, skills, 12)

	if len(merged) != 2 {
		t.Fatalf("want ecom + 其他 两组, got %d", len(merged))
	}
	other := merged[len(merged)-1]
	if other.Category != nil {
		t.Fatal("兜底组的 Category 必须是 nil（前端渲染成「其他」）")
	}
	if other.SkillTotal != 2 {
		t.Fatalf("无分类 + 分类失效共 2 个技能应落到兜底组, got %d", other.SkillTotal)
	}
}

// 预览要截断但总数必须说真话，且空切片不能是 nil（序列化成 null 会让前端 .map 炸）。
func TestAttachShelfSkillsPreviewTruncatesButKeepsTotal(t *testing.T) {
	cats := []model.AgentCategory{category(1, "ecom")}
	skills := make([]model.AgentSkill, 0, 15)
	for i := 0; i < 15; i++ {
		skills = append(skills, skill(uint(i+1), "s", uintPtr(1)))
	}

	merged := attachShelfSkills(nil, cats, skills, 12)

	if len(merged[0].Skills) != 12 {
		t.Fatalf("预览应截到 12, got %d", len(merged[0].Skills))
	}
	if merged[0].SkillTotal != 15 {
		t.Fatalf("总数必须是真实的 15, got %d", merged[0].SkillTotal)
	}

	empty := attachShelfSkills(
		[]agentResponse.AgentCategoryGroup{{Category: &cats[0], Total: 1, Agents: []model.Agent{{}}}},
		cats, nil, 12,
	)
	if empty[0].Skills == nil {
		t.Fatal("Skills 必须是非 nil 空切片")
	}
}
