package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
)

func TestOperationRulesCoverEveryOrderedOperation(t *testing.T) {
	if len(operationOrder) != len(operationRules) {
		t.Fatalf("operationOrder 与 operationRules 数量不一致: %d vs %d", len(operationOrder), len(operationRules))
	}
	for _, operation := range operationOrder {
		rule, ok := operationRules[operation]
		if !ok {
			t.Fatalf("operationRules 缺少 %s", operation)
		}
		if rule.DefaultOutputCount <= 0 || len(rule.Slots) == 0 || strings.TrimSpace(rule.Constraint) == "" {
			t.Fatalf("操作 %s 契约不完整: %#v", operation, rule)
		}
		if !strings.Contains(rule.PromptTemplate, "%s") {
			t.Fatalf("操作 %s 的提示词模板缺少约束占位符", operation)
		}
	}
}

// 每个服饰操作都必须带服装一致性约束——这是该功能的生死线，不允许某个操作漏掉。
func TestEveryOperationCarriesGarmentIdentityConstraint(t *testing.T) {
	for operation, rule := range operationRules {
		if !strings.Contains(rule.Constraint, "花色") || !strings.Contains(rule.Constraint, "版型") {
			t.Fatalf("操作 %s 缺少服装一致性硬约束", operation)
		}
	}
}

// 换装与换姿势涉及真人，必须锁住模特身份；服装提取不涉及人物，不强制。
func TestPersonBearingOperationsLockIdentity(t *testing.T) {
	for _, operation := range []string{model.OperationGarmentSwap, model.OperationPoseChange} {
		if !strings.Contains(operationRules[operation].Constraint, "面容") {
			t.Fatalf("操作 %s 未锁定模特面容", operation)
		}
	}
}

func TestNormalizeAssetBindingsOrdersBySlotContract(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	// 故意把 garment 放在 model 前面提交，正确实现应按契约顺序重排。
	assets, err := normalizeAssetBindings(rule, []request.AssetRoleBinding{
		{Role: model.AssetRoleGarment, AssetIDs: []uint{22}},
		{Role: model.AssetRoleModel, AssetIDs: []uint{11}},
	})
	if err != nil {
		t.Fatalf("合法输入不应报错: %v", err)
	}
	if len(assets) != 2 {
		t.Fatalf("期望 2 张素材，实际 %d", len(assets))
	}
	if assets[0].Role != model.AssetRoleModel || assets[0].AssetID != 11 {
		t.Fatalf("图1 必须是模特图，否则提示词里的图1/图2会错位: %#v", assets[0])
	}
	if assets[1].Role != model.AssetRoleGarment || assets[1].AssetID != 22 {
		t.Fatalf("图2 必须是服装图: %#v", assets[1])
	}
}

func TestNormalizeAssetBindingsAllowsOptionalSlotOmitted(t *testing.T) {
	rule := operationRules[model.OperationPoseChange]
	assets, err := normalizeAssetBindings(rule, []request.AssetRoleBinding{
		{Role: model.AssetRoleSource, AssetIDs: []uint{7}},
	})
	if err != nil {
		t.Fatalf("姿势参考图是可选的，不给也应通过: %v", err)
	}
	if len(assets) != 1 {
		t.Fatalf("期望 1 张素材，实际 %d", len(assets))
	}
}

func TestNormalizeAssetBindingsRejectsBadInput(t *testing.T) {
	swap := operationRules[model.OperationGarmentSwap]
	extract := operationRules[model.OperationGarmentExtract]
	cases := []struct {
		name     string
		rule     operationRule
		bindings []request.AssetRoleBinding
	}{
		{"缺必填角色", swap, []request.AssetRoleBinding{{Role: model.AssetRoleModel, AssetIDs: []uint{1}}}},
		{"角色不属于该操作", extract, []request.AssetRoleBinding{
			{Role: model.AssetRoleSource, AssetIDs: []uint{1}},
			{Role: model.AssetRoleGarment, AssetIDs: []uint{2}},
		}},
		{"同角色重复提交", swap, []request.AssetRoleBinding{
			{Role: model.AssetRoleModel, AssetIDs: []uint{1}},
			{Role: model.AssetRoleModel, AssetIDs: []uint{2}},
			{Role: model.AssetRoleGarment, AssetIDs: []uint{3}},
		}},
		{"同素材跨角色复用", swap, []request.AssetRoleBinding{
			{Role: model.AssetRoleModel, AssetIDs: []uint{5}},
			{Role: model.AssetRoleGarment, AssetIDs: []uint{5}},
		}},
		{"超过槽位上限", extract, []request.AssetRoleBinding{
			{Role: model.AssetRoleSource, AssetIDs: []uint{1, 2, 3, 4, 5, 6}},
		}},
		{"合计超过底座单次调用上限", swap, []request.AssetRoleBinding{
			{Role: model.AssetRoleModel, AssetIDs: []uint{1, 2, 3, 4, 5}},
			{Role: model.AssetRoleGarment, AssetIDs: []uint{6, 7, 8, 9, 10}},
		}},
		{"素材ID为零", extract, []request.AssetRoleBinding{
			{Role: model.AssetRoleSource, AssetIDs: []uint{0}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := normalizeAssetBindings(tc.rule, tc.bindings); err == nil {
				t.Fatalf("期望校验失败，但通过了")
			}
		})
	}
}

// 用户补充只能追加，不能顶掉预设硬约束。
func TestBuildConstraintTextKeepsPresetAndAppendsUserInstruction(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	text := buildConstraintText(rule, "把背景换成米色影棚")
	if !strings.HasPrefix(text, rule.Constraint) {
		t.Fatalf("预设硬约束必须原样保留在最前")
	}
	if !strings.Contains(text, "把背景换成米色影棚") {
		t.Fatalf("用户补充说明丢失")
	}
	if !strings.Contains(text, "在满足以上全部约束的前提下") {
		t.Fatalf("缺少「用户补充不得推翻预设」的连接语")
	}
}

func TestBuildConstraintTextWithoutUserInstruction(t *testing.T) {
	rule := operationRules[model.OperationGarmentExtract]
	if got := buildConstraintText(rule, "   "); got != rule.Constraint {
		t.Fatalf("空补充说明时应等于预设本身")
	}
}

func TestBuildPromptEmbedsConstraint(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	prompt := buildPrompt(rule, buildConstraintText(rule, ""), 1, assetsOf(
		roleAssets(model.AssetRoleModel, 11), roleAssets(model.AssetRoleGarment, 22)))
	if !strings.Contains(prompt, "图1") || !strings.Contains(prompt, "图2") {
		t.Fatalf("换装提示词必须区分图1图2: %s", prompt)
	}
	if !strings.Contains(prompt, "花色") {
		t.Fatalf("提示词必须带上服装一致性约束: %s", prompt)
	}
}

// 取景指令的条数就是出图数量的上限：用户选到上限时每张都必须拿到不同的指令，
// 否则会出几张几乎一样的图，等于白烧额度。默认值也不得越过这个上限。
func TestSlotVariantsBoundOutputCount(t *testing.T) {
	for operation, rule := range operationRules {
		if len(rule.SlotVariants) == 0 {
			t.Fatalf("操作 %s 没有任何取景指令，多张输出会完全重复", operation)
		}
		if maxOutputCount(rule) != len(rule.SlotVariants) {
			t.Fatalf("操作 %s 的出图上限 %d 应等于取景指令条数 %d",
				operation, maxOutputCount(rule), len(rule.SlotVariants))
		}
		if rule.DefaultOutputCount < 1 || rule.DefaultOutputCount > maxOutputCount(rule) {
			t.Fatalf("操作 %s 的默认出图数量 %d 超出 1-%d",
				operation, rule.DefaultOutputCount, maxOutputCount(rule))
		}
	}
}

// 同一任务的每个槽位必须拿到不同的提示词，否则 N 张结果会重复。
func TestBuildPromptDiffersPerSlot(t *testing.T) {
	for operation, rule := range operationRules {
		limit := maxOutputCount(rule)
		if limit < 2 {
			continue
		}
		constraint := buildConstraintText(rule, "")
		seen := make(map[string]int, limit)
		// 跑到上限而不是默认值：用户能选到上限，重复图必须在上限处也不出现。
		for slot := 1; slot <= limit; slot++ {
			prompt := buildPrompt(rule, constraint, slot, nil)
			if previous, exists := seen[prompt]; exists {
				t.Fatalf("操作 %s 的第 %d 槽与第 %d 槽提示词相同，会出重复图", operation, slot, previous)
			}
			seen[prompt] = slot
		}
	}
}

// 每个可选槽位都必须有 PromptClause，否则用户填了素材却从没被提示词提及。
func TestOptionalSlotsDeclarePromptClause(t *testing.T) {
	for operation, rule := range operationRules {
		for _, slot := range rule.Slots {
			if slot.MinCount == 0 && strings.TrimSpace(slot.PromptClause) == "" {
				t.Fatalf("操作 %s 的可选槽位 %s 缺少 PromptClause，素材会被静默忽略", operation, slot.Role)
			}
		}
	}
}

// 提供了姿势参考图时，提示词必须真的引用图2；不提供时不得出现悬空的图2。
func TestPoseChangePromptReferencesOptionalImageOnlyWhenPresent(t *testing.T) {
	rule := operationRules[model.OperationPoseChange]
	constraint := buildConstraintText(rule, "")
	withRef := buildPrompt(rule, constraint, 1, assetsOf(
		roleAssets(model.AssetRoleSource, 1), roleAssets(model.AssetRoleReference, 2)))
	if !strings.Contains(withRef, "图2") {
		t.Fatalf("提供了姿势参考图，提示词却没引用图2，素材白填: %s", withRef)
	}
	withoutRef := buildPrompt(rule, constraint, 1, assetsOf(roleAssets(model.AssetRoleSource, 1)))
	if strings.Contains(withoutRef, "图2") {
		t.Fatalf("没有姿势参考图时不应出现悬空的图2: %s", withoutRef)
	}
}

func TestSlotVariantFallsBackWithinRange(t *testing.T) {
	rule := operationRules[model.OperationPoseChange]
	// 越界槽位取模回落，任何槽位都必须拿到非空指令。
	if got := slotVariant(rule, len(rule.SlotVariants)+1); got != rule.SlotVariants[0] {
		t.Fatalf("越界槽位应取模回落到第一条: %q", got)
	}
	if got := slotVariant(rule, 0); got != "" {
		t.Fatalf("非法槽位应返回空串: %q", got)
	}
}

func TestAggregateResultStatuses(t *testing.T) {
	cases := []struct {
		name      string
		statuses  []string
		want      string
		succeeded int
		settled   bool
	}{
		{"全部成功", []string{"succeeded", "succeeded"}, model.TaskStatusSucceeded, 2, true},
		{"全部失败", []string{"failed", "failed"}, model.TaskStatusFailed, 0, true},
		{"部分成功", []string{"succeeded", "failed"}, model.TaskStatusPartialSucceeded, 1, true},
		{"仍在生成", []string{"succeeded", "processing"}, model.TaskStatusGenerating, 1, false},
		{"排队中", []string{"queued", "queued"}, model.TaskStatusGenerating, 0, false},
		{"全部取消", []string{"canceled", "canceled"}, model.TaskStatusCanceled, 0, true},
		{"取消混失败按失败", []string{"canceled", "failed"}, model.TaskStatusFailed, 0, true},
		{"取消混成功按部分成功", []string{"canceled", "succeeded"}, model.TaskStatusPartialSucceeded, 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, succeeded, settled, err := aggregateResultStatuses(tc.statuses)
			if err != nil {
				t.Fatalf("不应报错: %v", err)
			}
			if status != tc.want || succeeded != tc.succeeded || settled != tc.settled {
				t.Fatalf("聚合结果不符: got=(%s,%d,%v) want=(%s,%d,%v)",
					status, succeeded, settled, tc.want, tc.succeeded, tc.settled)
			}
		})
	}
	if _, _, _, err := aggregateResultStatuses(nil); err == nil {
		t.Fatalf("空状态列表必须报错")
	}
	if _, _, _, err := aggregateResultStatuses([]string{"weird"}); err == nil {
		t.Fatalf("未知状态必须报错")
	}
}

func TestBuildOperationSpecsExposesRequiredFlag(t *testing.T) {
	specs := buildOperationSpecs()
	if len(specs) != len(operationOrder) {
		t.Fatalf("期望 %d 个操作契约，实际 %d", len(operationOrder), len(specs))
	}
	for _, spec := range specs {
		if spec.ConstraintPreview == "" {
			t.Fatalf("操作 %s 未下发硬约束预览，用户会以为没加约束", spec.Operation)
		}
		if spec.Operation == model.OperationPoseChange {
			for _, slot := range spec.Slots {
				if slot.Role == model.AssetRoleReference && slot.Required {
					t.Fatalf("姿势参考图应为可选")
				}
				if slot.Role == model.AssetRoleSource && !slot.Required {
					t.Fatalf("源图应为必填")
				}
			}
		}
	}
}

func TestSortedAssetIDsDedupes(t *testing.T) {
	ids := sortedAssetIDs([]model.TaskAsset{{AssetID: 5}, {AssetID: 2}, {AssetID: 5}})
	if len(ids) != 2 || ids[0] != 2 || ids[1] != 5 {
		t.Fatalf("应去重并升序: %#v", ids)
	}
}
