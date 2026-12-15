package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
)

// roleAssets 构造某个角色的一组素材，position 从 0 开始，与创建任务时的落库形态一致。
func roleAssets(role string, ids ...uint) []model.TaskAsset {
	assets := make([]model.TaskAsset, 0, len(ids))
	for position, id := range ids {
		assets = append(assets, model.TaskAsset{AssetID: id, Role: role, Position: position})
	}
	return assets
}

func assetsOf(groups ...[]model.TaskAsset) []model.TaskAsset {
	all := make([]model.TaskAsset, 0)
	for _, group := range groups {
		all = append(all, group...)
	}
	return all
}

// MaxCount > 1 的槽位必须说明补充图的用途，否则素材被送进模型却从没被提示词提及，
// 模型只能自己猜——最典型的就是把第二张服装图当成「另一件衣服」叠穿上去。
func TestMultiImageSlotsDeclareSupplementClause(t *testing.T) {
	for operation, rule := range operationRules {
		for _, slot := range rule.Slots {
			if slot.MaxCount <= 1 {
				continue
			}
			clause := strings.TrimSpace(slot.SupplementClause)
			if clause == "" {
				t.Fatalf("操作 %s 的多图槽位 %s 缺少 SupplementClause，补充图会被静默忽略", operation, slot.Role)
			}
			if strings.Count(clause, "%s") != 1 {
				t.Fatalf("操作 %s 的槽位 %s 的 SupplementClause 必须且只能有一个图号占位符", operation, slot.Role)
			}
		}
	}
}

// 图序契约：每个角色的主图永远排在最前，因此模板里写死的「图1 / 图2」在任意张数下都不会错位。
func TestBuildInputLayoutPutsPrimaryImagesFirst(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	layout := buildInputLayout(rule, assetsOf(
		roleAssets(model.AssetRoleModel, 11, 12, 13),
		roleAssets(model.AssetRoleGarment, 21, 22),
	))
	gotIDs := make([]uint, 0, len(layout.Ordered))
	for _, asset := range layout.Ordered {
		gotIDs = append(gotIDs, asset.AssetID)
	}
	// 图1=模特主图，图2=服装主图，补充图顺延排在其后。
	want := []uint{11, 21, 12, 13, 22}
	if len(gotIDs) != len(want) {
		t.Fatalf("图序长度不符: got=%v want=%v", gotIDs, want)
	}
	for index := range want {
		if gotIDs[index] != want[index] {
			t.Fatalf("图序不符: got=%v want=%v", gotIDs, want)
		}
	}
	if len(layout.Supplements) != 2 {
		t.Fatalf("期望两个角色各有一段补充图区间: %#v", layout.Supplements)
	}
	if layout.Supplements[0].Role != model.AssetRoleModel ||
		layout.Supplements[0].From != 3 || layout.Supplements[0].To != 4 {
		t.Fatalf("模特补充图应占图3-图4: %#v", layout.Supplements[0])
	}
	if layout.Supplements[1].Role != model.AssetRoleGarment ||
		layout.Supplements[1].From != 5 || layout.Supplements[1].To != 5 {
		t.Fatalf("服装补充图应占图5: %#v", layout.Supplements[1])
	}
}

// 数据库返回顺序不受控，图序必须只由契约槽位顺序与角色内 position 决定。
// 这条一旦破了，提示词说的「图1」和实际送进去的第一张就不是同一张。
func TestBuildInputLayoutIgnoresInputOrder(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	shuffled := []model.TaskAsset{
		{AssetID: 22, Role: model.AssetRoleGarment, Position: 1},
		{AssetID: 12, Role: model.AssetRoleModel, Position: 1},
		{AssetID: 21, Role: model.AssetRoleGarment, Position: 0},
		{AssetID: 11, Role: model.AssetRoleModel, Position: 0},
	}
	layout := buildInputLayout(rule, shuffled)
	want := []uint{11, 21, 12, 22}
	if len(layout.Ordered) != len(want) {
		t.Fatalf("图序长度不符: got=%#v want=%v", layout.Ordered, want)
	}
	for index, asset := range layout.Ordered {
		if asset.AssetID != want[index] {
			t.Fatalf("图序必须与数据库返回顺序无关: got=%#v want=%v", layout.Ordered, want)
		}
	}
}

// 可选槽位缺席时，图序不能留空洞：换姿势只传源图时，源图的补充图必须从图2开始。
func TestBuildInputLayoutSkipsAbsentOptionalSlot(t *testing.T) {
	rule := operationRules[model.OperationPoseChange]
	layout := buildInputLayout(rule, roleAssets(model.AssetRoleSource, 11, 12, 13))
	if len(layout.Supplements) != 1 {
		t.Fatalf("期望仅源图一段补充区间: %#v", layout.Supplements)
	}
	if layout.Supplements[0].From != 2 || layout.Supplements[0].To != 3 {
		t.Fatalf("没有参考图时补充图应占图2-图3: %#v", layout.Supplements[0])
	}
}

// 补充图必须在提示词里被点名，且图号要与实际位置一致。
func TestBuildPromptNamesSupplementImages(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	prompt := buildPrompt(rule, buildConstraintText(rule, ""), 1, assetsOf(
		roleAssets(model.AssetRoleModel, 11, 12, 13),
		roleAssets(model.AssetRoleGarment, 21, 22),
	))
	if !strings.Contains(prompt, "图3-图4") {
		t.Fatalf("模特补充图（图3-图4）未被点名: %s", prompt)
	}
	if !strings.Contains(prompt, "图5") {
		t.Fatalf("服装补充图（图5）未被点名: %s", prompt)
	}
	if !strings.Contains(prompt, "不得当作第二件服装") {
		t.Fatalf("补充服装图必须明确禁止被当成另一件衣服: %s", prompt)
	}
}

// 单图时不应凭空出现补充图说明，否则模型会去找一张并不存在的图。
func TestBuildPromptOmitsSupplementClauseForSingleImage(t *testing.T) {
	rule := operationRules[model.OperationGarmentSwap]
	prompt := buildPrompt(rule, buildConstraintText(rule, ""), 1, assetsOf(
		roleAssets(model.AssetRoleModel, 11), roleAssets(model.AssetRoleGarment, 21)))
	if strings.Contains(prompt, "图3") || strings.Contains(prompt, "补充参考") {
		t.Fatalf("只有两张输入却提到了补充图: %s", prompt)
	}
}

func TestResolveOutputCount(t *testing.T) {
	pose := operationRules[model.OperationPoseChange]
	extract := operationRules[model.OperationGarmentExtract]

	if got, err := resolveOutputCount(pose, 0); err != nil || got != pose.DefaultOutputCount {
		t.Fatalf("0 应回落到默认值: got=%d err=%v", got, err)
	}
	if got, err := resolveOutputCount(pose, 3); err != nil || got != 3 {
		t.Fatalf("区间内的请求应原样采纳: got=%d err=%v", got, err)
	}
	if got, err := resolveOutputCount(pose, maxOutputCount(pose)); err != nil || got != maxOutputCount(pose) {
		t.Fatalf("上限本身必须可选: got=%d err=%v", got, err)
	}
	if _, err := resolveOutputCount(pose, maxOutputCount(pose)+1); err == nil {
		t.Fatalf("超过上限必须报错，否则取模复用取景指令会出重复图")
	}
	if _, err := resolveOutputCount(pose, -1); err == nil {
		t.Fatalf("负数必须报错")
	}
	// 服装提取只有一条取景指令，只能出 1 张。
	if _, err := resolveOutputCount(extract, 2); err == nil {
		t.Fatalf("服装提取不应允许多张")
	}
}

func TestNormalizeAssetBindingsAcceptsMultipleImagesPerRole(t *testing.T) {
	rule := operationRules[model.OperationPoseChange]
	assets, err := normalizeAssetBindings(rule, []request.AssetRoleBinding{
		{Role: model.AssetRoleReference, AssetIDs: []uint{21, 22}},
		{Role: model.AssetRoleSource, AssetIDs: []uint{11, 12, 13}},
	})
	if err != nil {
		t.Fatalf("多图输入应被接受: %v", err)
	}
	if len(assets) != 5 {
		t.Fatalf("期望 5 张素材，实际 %d", len(assets))
	}
	// 角色内 position 必须从 0 连续递增，buildInputLayout 依赖它定序。
	for index, asset := range assets[:3] {
		if asset.Role != model.AssetRoleSource || asset.Position != index {
			t.Fatalf("源图应按提交顺序占据 position 0..2: %#v", assets[:3])
		}
	}
	for index, asset := range assets[3:] {
		if asset.Role != model.AssetRoleReference || asset.Position != index {
			t.Fatalf("参考图 position 应在角色内重新从 0 开始: %#v", assets[3:])
		}
	}
}

func TestBuildOperationSpecsExposesOutputRangeAndInputCap(t *testing.T) {
	for _, spec := range buildOperationSpecs() {
		rule := operationRules[spec.Operation]
		if spec.DefaultOutputCount != rule.DefaultOutputCount {
			t.Fatalf("操作 %s 的默认出图数量下发错误", spec.Operation)
		}
		if spec.MaxOutputCount != maxOutputCount(rule) {
			t.Fatalf("操作 %s 的出图上限下发错误", spec.Operation)
		}
		// 换装的槽位上限之和是 10，超过底座单次调用上限；
		// 不下发总上限的话前端无法提前拦截，用户要等到提交才被拒。
		if spec.MaxTotalInputs != maxTaskInputs {
			t.Fatalf("操作 %s 未下发输入总张数上限", spec.Operation)
		}
	}
}
