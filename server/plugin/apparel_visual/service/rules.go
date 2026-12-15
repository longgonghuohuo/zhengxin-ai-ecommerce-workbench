package service

import (
	"fmt"
	"sort"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/apparel_visual/model/response"
	visualCore "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/visual_core/service"
)

// maxTaskInputs 是单个任务允许的输入图总数上限，与共享底座单次调用的上限保持一致。
// 「换装」的模特图 5 张 + 服装图 5 张会超过它，必须在创建任务时就拦下来，
// 而不是等 worker 里拼 multipart 才炸——那时额度已经排队、用户已经等了。
const maxTaskInputs = visualCore.MaxImageInputs

// slotRule 是一个上传槽的契约。
type slotRule struct {
	Role     string
	Title    string
	Hint     string
	MinCount int
	MaxCount int
	// PromptClause 只在该槽位真的有素材时追加进提示词。
	// 可选槽位必须有它：否则素材被送进模型却从没在提示词里被提及，等于白填。
	PromptClause string
	// SupplementClause 说明该角色第 2 张起的补充图是干什么用的，%s 由实际图号区间填充。
	// MaxCount > 1 的槽位必须有它，理由同上：送进模型却没被点名的图等于白填，
	// 而且模型很可能把第二张服装图当成「另一件衣服」直接叠穿。
	SupplementClause string
}

// operationRule 是一个原子操作的完整契约。
// 新增操作（换鞋、换袜、换装 Pro）= 在 operationRules 里加一条 + 写一段硬约束预设，
// 不改任何结构，前端也不用动。
type operationRule struct {
	Operation   string
	Title       string
	Description string
	Slots       []slotRule
	// DefaultOutputCount 是出图数量的默认值；上限由 SlotVariants 的条数决定，
	// 用户可在 1 ~ 上限之间自选，见 resolveOutputCount。
	DefaultOutputCount int
	OutputWidth        int
	OutputHeight       int
	// Constraint 是后端替用户预填的品类硬约束，用户的补充说明只能追加在其后，不能删除。
	Constraint string
	// PromptTemplate 中的 %s 由「硬约束 + 用户补充」填充。
	PromptTemplate string
	// SlotVariants 让同一任务的每个槽位拿到不同的取景/姿态指令。
	// 缺了它，N 个槽位会用完全相同的提示词，出 N 张几乎一样的图——
	// 对「模特换姿势」而言那等于功能失效。
	// 它的条数同时就是出图数量的上限：多于它只能取模复用指令，等于白烧额度。
	SlotVariants []string
}

// 服饰品类的硬约束：图生图模型改花色、改领口、改图案走向是常态，
// 这些句子是这个功能的生死线，不能交给用户「记得自己打」。
const (
	garmentIdentityConstraint = "严格保持服装的版型、廓形、花色、图案位置与走向、领口结构、袖型、门襟与扣位、面料质感完全不变；" +
		"不得增删任何印花、刺绣、拉链、口袋或装饰件；不得改变服装颜色的色相与明度。"
	personIdentityConstraint = "严格保持模特的面容、发型、发色与肤色完全不变；不得替换人物身份。"
	noTextConstraint         = "画面中不得生成任何文字、水印、logo 或品牌标识。"
)

var operationRules = map[string]operationRule{
	model.OperationGarmentExtract: {
		Operation:   model.OperationGarmentExtract,
		Title:       "服装提取",
		Description: "从买家秀或街拍中提取出干净的服装平铺图，可直接用于智能换装。",
		Slots: []slotRule{
			{
				Role: model.AssetRoleSource, Title: "源图",
				Hint: "含目标服装的买家秀、街拍或模特图；可再传几张其他角度补全被遮挡的细节", MinCount: 1, MaxCount: 5,
				SupplementClause: "%s 是同一件服装的其他角度补充参考，仅用于补全图1中被遮挡或不清晰的结构与细节；" +
					"输出对象仍以图1中的服装为准，不得当作第二件服装。",
			},
		},
		DefaultOutputCount: 1, OutputWidth: 1024, OutputHeight: 1024,
		SlotVariants: []string{"正面平铺，衣身完全展开。"},
		Constraint: garmentIdentityConstraint + noTextConstraint +
			"仅输出该件服装本身的正面平铺效果，移除人物、背景与所有无关物体，背景为纯白。",
		PromptTemplate: "将图1中的服装提取为独立的正面平铺商品图。%s",
	},
	model.OperationGarmentSwap: {
		Operation:   model.OperationGarmentSwap,
		Title:       "智能换装",
		Description: "把服装平铺图穿到指定模特身上，省掉真人拍摄。",
		Slots: []slotRule{
			{
				Role: model.AssetRoleModel, Title: "模特图",
				Hint: "希望穿上这件衣服的模特照片；可再传几张同一模特的其他角度", MinCount: 1, MaxCount: 5,
				SupplementClause: "%s 是同一位模特的其他角度补充参考，仅用于确认其面容、发型与体型；" +
					"上身效果的场景、机位与光照仍以图1为准，不得当作第二个人物。",
			},
			{
				Role: model.AssetRoleGarment, Title: "服装图",
				Hint: "服装平铺图，可来自「服装提取」的结果；可再传正反面与细节图", MinCount: 1, MaxCount: 5,
				SupplementClause: "%s 是同一件服装的其他角度补充参考，仅用于补全图2中看不到的版型、花色走向与工艺细节；" +
					"不得当作第二件服装叠穿或替换。",
			},
		},
		DefaultOutputCount: 4, OutputWidth: 1024, OutputHeight: 1536,
		SlotVariants: []string{
			"正面全身站姿，平视机位，服装完整可见。",
			"四分之三侧身站姿，展现服装的侧面轮廓与袖型。",
			"上半身近景，突出领口、面料质感与工艺细节。",
			"背面站姿，展现服装的后片结构与版型。",
		},
		Constraint: garmentIdentityConstraint + personIdentityConstraint + noTextConstraint +
			"服装必须自然贴合人体，褶皱与光照符合模特姿态，不得出现肢体缺失或多余肢体。",
		PromptTemplate: "让图1中的模特穿上图2中的服装，输出真实的模特上身效果。%s",
	},
	model.OperationPoseChange: {
		Operation:   model.OperationPoseChange,
		Title:       "模特换姿势",
		Description: "同一模特、同一服装换一组姿势，一件衣服出整套主图。",
		Slots: []slotRule{
			{
				Role: model.AssetRoleSource, Title: "源图",
				Hint: "已经穿好服装的模特图；可再传几张其他角度，补全被遮挡的服装结构", MinCount: 1, MaxCount: 5,
				SupplementClause: "%s 是同一模特、同一服装的其他角度补充参考，" +
					"仅用于补全图1中被遮挡的服装结构与人物特征；不得当作不同的人物或不同的服装。",
			},
			{
				Role: model.AssetRoleReference, Title: "姿势参考图",
				Hint: "可选。提供后将以其人物动作为主要参考", MinCount: 0, MaxCount: 5,
				PromptClause: "以图2中人物的肢体动作与取景方式为主要参考；" +
					"但人物身份、面容与服装一律以图1为准，不得取用图2中的人物或服装。",
				SupplementClause: "%s 是补充的姿势参考，同样只取其肢体动作与取景方式；" +
					"人物身份、面容与服装一律以图1为准，不得取用其中的人物或服装。",
			},
		},
		DefaultOutputCount: 5, OutputWidth: 1024, OutputHeight: 1536,
		SlotVariants: []string{
			"自然站立，双手自然垂放，正面平视机位。",
			"侧身回眸，重心落在一侧，展现服装的垂坠感。",
			"行走中的动态姿势，衣摆自然摆动。",
			"坐姿或倚靠姿势，展现服装在放松状态下的形态。",
			"背身回头，展现服装的背面与整体廓形。",
		},
		Constraint: garmentIdentityConstraint + personIdentityConstraint + noTextConstraint +
			"仅改变人物姿态与取景，拍摄场景与光照风格保持一致。",
		PromptTemplate: "保持图1中的模特与服装不变，生成一张不同姿态的商品展示图。%s",
	},
}

// operationOrder 固定操作在菜单与接口里的展示顺序，遵循实际使用链路：提取 → 换装 → 换姿势。
var operationOrder = []string{
	model.OperationGarmentExtract,
	model.OperationGarmentSwap,
	model.OperationPoseChange,
}

// lookupOperation 返回操作契约。
func lookupOperation(operation string) (operationRule, error) {
	rule, ok := operationRules[strings.TrimSpace(operation)]
	if !ok {
		return operationRule{}, fmt.Errorf("未知的服饰操作类型: %s", operation)
	}
	return rule, nil
}

// buildOperationSpecs 把契约表投影成前端可渲染的上传槽描述。
func buildOperationSpecs() []response.OperationSpec {
	specs := make([]response.OperationSpec, 0, len(operationOrder))
	for _, operation := range operationOrder {
		rule := operationRules[operation]
		slots := make([]response.SlotSpec, 0, len(rule.Slots))
		for _, slot := range rule.Slots {
			slots = append(slots, response.SlotSpec{
				Role: slot.Role, Title: slot.Title, Hint: slot.Hint,
				Required: slot.MinCount > 0, MinCount: slot.MinCount, MaxCount: slot.MaxCount,
			})
		}
		specs = append(specs, response.OperationSpec{
			Operation: rule.Operation, Title: rule.Title, Description: rule.Description,
			Slots:              slots,
			DefaultOutputCount: rule.DefaultOutputCount, MaxOutputCount: maxOutputCount(rule),
			MaxTotalInputs: maxTaskInputs,
			OutputWidth:    rule.OutputWidth, OutputHeight: rule.OutputHeight,
			ConstraintPreview: rule.Constraint,
		})
	}
	return specs
}

// normalizeAssetBindings 按契约校验并展平输入素材。
// 返回的切片已按「契约中槽位顺序 → 角色内 position」排好序，顺序即提示词里的图1/图2。
func normalizeAssetBindings(rule operationRule, bindings []request.AssetRoleBinding) ([]model.TaskAsset, error) {
	grouped := make(map[string][]uint, len(bindings))
	for _, binding := range bindings {
		role := strings.TrimSpace(binding.Role)
		if _, exists := grouped[role]; exists {
			return nil, fmt.Errorf("素材角色重复提交: role=%s", role)
		}
		grouped[role] = binding.AssetIDs
	}
	allowed := make(map[string]struct{}, len(rule.Slots))
	for _, slot := range rule.Slots {
		allowed[slot.Role] = struct{}{}
	}
	for role := range grouped {
		if _, ok := allowed[role]; !ok {
			return nil, fmt.Errorf("操作 %s 不接受素材角色: %s", rule.Operation, role)
		}
	}

	seen := make(map[uint]string)
	assets := make([]model.TaskAsset, 0, len(bindings))
	for _, slot := range rule.Slots {
		ids := grouped[slot.Role]
		if len(ids) < slot.MinCount {
			return nil, fmt.Errorf("「%s」至少需要 %d 张素材，当前 %d 张", slot.Title, slot.MinCount, len(ids))
		}
		if len(ids) > slot.MaxCount {
			return nil, fmt.Errorf("「%s」最多 %d 张素材，当前 %d 张", slot.Title, slot.MaxCount, len(ids))
		}
		for position, assetID := range ids {
			if assetID == 0 {
				return nil, fmt.Errorf("「%s」中存在无效的素材ID", slot.Title)
			}
			if previousRole, exists := seen[assetID]; exists {
				return nil, fmt.Errorf("同一素材不能重复使用: assetId=%d 已用于角色 %s", assetID, previousRole)
			}
			seen[assetID] = slot.Role
			assets = append(assets, model.TaskAsset{AssetID: assetID, Role: slot.Role, Position: position})
		}
	}
	if len(assets) == 0 {
		return nil, fmt.Errorf("操作 %s 至少需要一张输入素材", rule.Operation)
	}
	// 各槽位单独看都合法，合计仍可能超过底座单次调用的上限（如换装 5+5）。
	// 在这里拦下来，用户能立刻改；漏到 worker 里就是排队之后才失败。
	if len(assets) > maxTaskInputs {
		return nil, fmt.Errorf("单次「%s」最多合计 %d 张输入素材，当前 %d 张", rule.Title, maxTaskInputs, len(assets))
	}
	return assets, nil
}

// buildConstraintText 拼出实际下发的硬约束全文：预设在前，用户补充在后。
// 用户只能追加要求，不能删掉预设项——服装一致性不能由用户「忘记写」来决定。
func buildConstraintText(rule operationRule, userInstruction string) string {
	constraint := rule.Constraint
	instruction := TrimText(userInstruction, model.MaxUserInstructionRunes)
	if instruction != "" {
		constraint += "在满足以上全部约束的前提下，额外满足：" + instruction
	}
	return TrimText(constraint, model.MaxConstraintRunes)
}

// supplementRange 是某个角色的补充图占用的图号区间（1-based，闭区间）。
type supplementRange struct {
	Role string
	From int
	To   int
}

// inputLayout 是一次调用里图片的最终顺序。
type inputLayout struct {
	// Ordered 即送进模型的顺序，下标 i 对应提示词里的「图 i+1」。
	Ordered []model.TaskAsset
	// Supplements 记录各角色补充图的图号区间，供提示词逐一点名。
	Supplements []supplementRange
}

// buildInputLayout 决定图片送进模型的顺序：**先每个角色的主图，再全部补充图**。
//
// 这样「图1」永远是第一个槽位的第一张、「图2」永远是第二个槽位的第一张，
// 各操作模板与 PromptClause 里写死的图号在任意张数下都不会错位。
// 若改成按角色整段排列，源图传 5 张时姿势参考图就会变成「图6」，
// 而模板还在说「图2」——换姿势会直接换错对象。
//
// 提示词在创建任务时生成并落库，输入图在 worker 执行时组装，两条路径都必须走这里，
// 否则图号与实际图片会对不上。函数内部按「契约槽位顺序 → 角色内 position」确定性排序，
// 与数据库返回顺序无关。
func buildInputLayout(rule operationRule, assets []model.TaskAsset) inputLayout {
	grouped := make(map[string][]model.TaskAsset, len(rule.Slots))
	for _, asset := range assets {
		grouped[asset.Role] = append(grouped[asset.Role], asset)
	}
	for role, items := range grouped {
		sort.Slice(items, func(i, j int) bool { return items[i].Position < items[j].Position })
		grouped[role] = items
	}
	layout := inputLayout{Ordered: make([]model.TaskAsset, 0, len(assets))}
	for _, slot := range rule.Slots {
		if items := grouped[slot.Role]; len(items) > 0 {
			layout.Ordered = append(layout.Ordered, items[0])
		}
	}
	for _, slot := range rule.Slots {
		items := grouped[slot.Role]
		if len(items) <= 1 {
			continue
		}
		from := len(layout.Ordered) + 1
		layout.Ordered = append(layout.Ordered, items[1:]...)
		layout.Supplements = append(layout.Supplements,
			supplementRange{Role: slot.Role, From: from, To: len(layout.Ordered)})
	}
	return layout
}

// imageRangeLabel 把图号区间写成提示词里能读的形式：「图3」或「图3-图5」。
func imageRangeLabel(from, to int) string {
	if from >= to {
		return fmt.Sprintf("图%d", from)
	}
	return fmt.Sprintf("图%d-图%d", from, to)
}

// supplementClauseOf 返回该角色的补充图说明。
func supplementClauseOf(rule operationRule, role string) string {
	for _, slot := range rule.Slots {
		if slot.Role == role {
			return slot.SupplementClause
		}
	}
	return ""
}

// buildPrompt 组装某个槽位的最终提示词。slot 从 1 开始。
// assets 是本任务全部输入素材：既决定哪些可选槽位的说明要追加，
// 也决定补充图占哪些图号。
func buildPrompt(rule operationRule, constraintText string, slot int, assets []model.TaskAsset) string {
	presentRoles := presentRolesOf(assets)
	prompt := fmt.Sprintf(rule.PromptTemplate, constraintText)
	for _, slotSpec := range rule.Slots {
		if slotSpec.PromptClause == "" || !presentRoles[slotSpec.Role] {
			continue
		}
		prompt += slotSpec.PromptClause
	}
	// 补充图必须被点名：送进模型却从没在提示词里提过的图等于白填，
	// 更糟的是模型会自己猜用途，把第二张服装图当成「另一件衣服」。
	for _, supplement := range buildInputLayout(rule, assets).Supplements {
		clause := supplementClauseOf(rule, supplement.Role)
		if clause == "" {
			continue
		}
		prompt += fmt.Sprintf(clause, imageRangeLabel(supplement.From, supplement.To))
	}
	if variant := slotVariant(rule, slot); variant != "" {
		prompt += "本张画面要求：" + variant
	}
	return TrimText(prompt, model.MaxConstraintRunes+2000)
}

// presentRolesOf 汇总本任务真实提供了素材的角色。
func presentRolesOf(assets []model.TaskAsset) map[string]bool {
	roles := make(map[string]bool, len(assets))
	for _, asset := range assets {
		roles[asset.Role] = true
	}
	return roles
}

// maxOutputCount 返回该操作允许的最大出图数量 —— 就是差异化取景指令的条数。
// 多于它只能取模复用指令，出几张几乎一样的图，等于白烧用户的额度。
func maxOutputCount(rule operationRule) int {
	if len(rule.SlotVariants) == 0 {
		return rule.DefaultOutputCount
	}
	return len(rule.SlotVariants)
}

// resolveOutputCount 把用户请求的出图数量归一到契约允许的区间；0 表示沿用默认值。
func resolveOutputCount(rule operationRule, requested int) (int, error) {
	if requested == 0 {
		return rule.DefaultOutputCount, nil
	}
	limit := maxOutputCount(rule)
	if requested < 1 || requested > limit {
		return 0, fmt.Errorf("「%s」的出图数量必须在 1-%d 之间，当前 %d 张", rule.Title, limit, requested)
	}
	return requested, nil
}

// slotVariant 返回该槽位的差异化指令；越界时回落到取模，保证任何槽位都有指令。
func slotVariant(rule operationRule, slot int) string {
	if len(rule.SlotVariants) == 0 || slot < 1 {
		return ""
	}
	return rule.SlotVariants[(slot-1)%len(rule.SlotVariants)]
}

// aggregateResultStatuses 由全部槽位状态推出任务状态。
// 第二个返回值是成功数，第三个表示任务是否已经终结。
func aggregateResultStatuses(statuses []string) (string, int, bool, error) {
	if len(statuses) == 0 {
		return "", 0, false, fmt.Errorf("结果状态不能为空")
	}
	succeeded, failed, canceled := 0, 0, 0
	for _, status := range statuses {
		switch status {
		case model.ResultStatusQueued, model.ResultStatusProcessing:
		case model.ResultStatusSucceeded:
			succeeded++
		case model.ResultStatusFailed:
			failed++
		case model.ResultStatusCanceled:
			canceled++
		default:
			return "", 0, false, fmt.Errorf("未知结果状态: %s", status)
		}
	}
	settled := succeeded + failed + canceled
	if settled < len(statuses) {
		return model.TaskStatusGenerating, succeeded, false, nil
	}
	switch {
	case succeeded == len(statuses):
		return model.TaskStatusSucceeded, succeeded, true, nil
	case succeeded > 0:
		return model.TaskStatusPartialSucceeded, succeeded, true, nil
	case canceled > 0 && failed == 0:
		return model.TaskStatusCanceled, 0, true, nil
	default:
		return model.TaskStatusFailed, 0, true, nil
	}
}

// TrimText 按 rune 截断，避免超出数据库列宽或把上游长报文灌进日志。
func TrimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

// sortedAssetIDs 返回去重排序后的素材 ID，供归属批量校验使用。
func sortedAssetIDs(assets []model.TaskAsset) []uint {
	unique := make(map[uint]struct{}, len(assets))
	for _, asset := range assets {
		unique[asset.AssetID] = struct{}{}
	}
	ids := make([]uint, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
