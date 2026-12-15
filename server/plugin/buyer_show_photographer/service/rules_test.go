package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/buyer_show_photographer/model"
)

func TestAggregateResultStatuses(t *testing.T) {
	tests := []struct {
		name          string
		statuses      []string
		wantStatus    string
		wantSucceeded int
		wantTerminal  bool
		wantErr       bool
	}{
		{name: "all queued", statuses: []string{"queued", "queued", "queued", "queued"}, wantStatus: "generating"},
		{name: "processing remains active", statuses: []string{"succeeded", "processing", "queued", "queued"}, wantStatus: "generating", wantSucceeded: 1},
		{name: "all succeeded", statuses: []string{"succeeded", "succeeded", "succeeded", "succeeded"}, wantStatus: "succeeded", wantSucceeded: 4, wantTerminal: true},
		{name: "partial success", statuses: []string{"succeeded", "succeeded", "failed", "failed"}, wantStatus: "partial_succeeded", wantSucceeded: 2, wantTerminal: true},
		{name: "all failed", statuses: []string{"failed", "failed", "failed", "failed"}, wantStatus: "failed", wantTerminal: true},
		{name: "unknown status fails", statuses: []string{"succeeded", "mystery"}, wantErr: true},
		{name: "empty fails", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, succeeded, terminal, err := aggregateResultStatuses(tt.statuses)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("aggregateResultStatuses(%v) expected error", tt.statuses)
				}
				return
			}
			if err != nil {
				t.Fatalf("aggregateResultStatuses(%v) unexpected error: %v", tt.statuses, err)
			}
			if status != tt.wantStatus || succeeded != tt.wantSucceeded || terminal != tt.wantTerminal {
				t.Fatalf("aggregateResultStatuses(%v) = (%q, %d, %t), want (%q, %d, %t)", tt.statuses, status, succeeded, terminal, tt.wantStatus, tt.wantSucceeded, tt.wantTerminal)
			}
		})
	}
}

func TestValidateTaskInput(t *testing.T) {
	tests := []struct {
		name     string
		products []uint
		wantErr  bool
	}{
		{name: "single product image is valid", products: []uint{1}},
		{name: "five product images are valid", products: []uint{1, 2, 3, 4, 5}},
		{name: "empty product images fail", wantErr: true},
		{name: "six product images fail", products: []uint{1, 2, 3, 4, 5, 6}, wantErr: true},
		{name: "duplicate product images fail", products: []uint{1, 1}, wantErr: true},
		{name: "zero asset id fails", products: []uint{0}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTaskInput(tt.products)
			if tt.wantErr && err == nil {
				t.Fatalf("validateTaskInput(%v) expected error", tt.products)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("validateTaskInput(%v) unexpected error: %v", tt.products, err)
			}
		})
	}
}

func TestSceneCatalogMatchesRequestEnum(t *testing.T) {
	// 与 request.CreateTaskRequest 的 oneof 保持同步；漏一个用户就选不到。
	want := []string{
		model.SceneHomeLifestyle, model.SceneCommute, model.SceneUnboxing,
		model.SceneHandheldDetail, model.SceneOutdoorLifestyle,
	}
	options := SceneOptions()
	if len(options) != len(want) {
		t.Fatalf("SceneOptions() 数量 = %d, want %d", len(options), len(want))
	}
	for index, value := range want {
		if options[index].Value != value {
			t.Fatalf("SceneOptions()[%d].Value = %q, want %q", index, options[index].Value, value)
		}
		if strings.TrimSpace(options[index].Label) == "" || strings.TrimSpace(options[index].Description) == "" {
			t.Fatalf("场景 %q 缺少展示文案: %+v", value, options[index])
		}
	}
	if _, err := sceneByValue("not_a_scene"); err == nil {
		t.Fatal("sceneByValue() 对未知场景应当报错")
	}
}

func TestVisualRolesCoverEveryOutputSlot(t *testing.T) {
	roles := VisualRoles()
	if len(roles) != model.OutputCount {
		t.Fatalf("VisualRoles() 数量 = %d, want %d", len(roles), model.OutputCount)
	}
	seen := make(map[string]struct{}, len(roles))
	for slot := 1; slot <= model.OutputCount; slot++ {
		role := defaultVisualRole(slot)
		if role != roles[slot-1] {
			t.Fatalf("defaultVisualRole(%d) = %q, want %q", slot, role, roles[slot-1])
		}
		if _, exists := seen[role]; exists {
			t.Fatalf("镜头角色重复，四张图会同构图: %q", role)
		}
		seen[role] = struct{}{}
	}
}

func TestBuildDirectBuyerShowPromptCarriesSceneAndRole(t *testing.T) {
	task := model.Task{
		Scene:              model.SceneOutdoorLifestyle,
		ProductDescription: "帆布双肩包，米白色，皮革肩带",
		StyleInstruction:   "黄昏暖光",
	}
	prompt, err := buildDirectBuyerShowPrompt(task, defaultVisualRole(3))
	if err != nil {
		t.Fatalf("buildDirectBuyerShowPrompt() unexpected error: %v", err)
	}
	for _, fragment := range []string{
		"户外生活", "近景使用细节", "帆布双肩包，米白色，皮革肩带", "黄昏暖光", "1024x1536",
	} {
		if !strings.Contains(prompt, fragment) {
			t.Fatalf("提示词缺少 %q:\n%s", fragment, prompt)
		}
	}
	// 商品真实性与禁止项属于服务端硬约束，不能被用户补充要求顶掉。
	for _, guard := range []string{"唯一来源", "禁止", "可识别真实人物身份", "品牌 Logo"} {
		if !strings.Contains(prompt, guard) {
			t.Fatalf("提示词缺少服务端约束 %q:\n%s", guard, prompt)
		}
	}
}

// TestPromptsDifferAcrossSlotsForEveryScene 守住产品承诺：一次任务的四张图必须不同构图。
// 只要某个镜头角色缺了专属指引、退化成同一段文案，这里就会红。
func TestPromptsDifferAcrossSlotsForEveryScene(t *testing.T) {
	for _, option := range SceneOptions() {
		t.Run(option.Value, func(t *testing.T) {
			task := model.Task{Scene: option.Value}
			seen := make(map[string]int, model.OutputCount)
			for slot := 1; slot <= model.OutputCount; slot++ {
				prompt, err := buildDirectBuyerShowPrompt(task, defaultVisualRole(slot))
				if err != nil {
					t.Fatalf("场景 %s 槽位 %d 构造提示词失败: %v", option.Value, slot, err)
				}
				if previous, exists := seen[prompt]; exists {
					t.Fatalf("场景 %s 的槽位 %d 与槽位 %d 提示词完全相同，四张图会同构图", option.Value, slot, previous)
				}
				seen[prompt] = slot
				if !strings.Contains(prompt, option.Label) {
					t.Fatalf("场景 %s 槽位 %d 的提示词没带上场景标签", option.Value, slot)
				}
			}
		})
	}
}

func TestBuildDirectBuyerShowPromptRejectsUnknownScene(t *testing.T) {
	if _, err := buildDirectBuyerShowPrompt(model.Task{Scene: "mystery"}, defaultVisualRole(1)); err == nil {
		t.Fatal("buildDirectBuyerShowPrompt() 对未知场景应当报错")
	}
}

func TestBuildDirectBuyerShowPromptFallsBackWhenOptionalTextEmpty(t *testing.T) {
	prompt, err := buildDirectBuyerShowPrompt(model.Task{Scene: model.SceneUnboxing}, defaultVisualRole(1))
	if err != nil {
		t.Fatalf("buildDirectBuyerShowPrompt() unexpected error: %v", err)
	}
	if !strings.Contains(prompt, "仅依据商品图可见信息") {
		t.Fatalf("缺少商品信息兜底文案:\n%s", prompt)
	}
}
