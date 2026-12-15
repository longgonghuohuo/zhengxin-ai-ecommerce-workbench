package service

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const originalAssetProtection = "【原始素材保护】输出1:1正方形完整主图。禁止生成任何人物、肖像、手、签名、姓名或虚构背书；仅在指定的代言组合区域保留与周围连续一致的场景背景供程序叠加，不改变其它产品、文字、场景和底栏关系。"

func compileImagePrompt(pack RulePack, plan PlanPayload, layout *endorsementLayout) string {
	requirement := "【要求】1:1 正方形 1024x1024，商品数量与摆位按【画面】；无人物、无手、无签名；无水印、无边框、无 AI 标识；不新增未列出的文字。"
	if layout != nil {
		requirement = layout.promptRequirement()
		// Plans stored before the zone rules changed keep their text; only the
		// zone words are corrected so bottom copy never lands under the portrait.
		blocks := make([]PlanTextBlock, len(plan.TextBlocks))
		copy(blocks, plan.TextBlocks)
		normalizeEndorsementZones(blocks, layout)
		plan.TextBlocks = blocks
	}
	sections := []string{
		"【素材说明】第1张是用户产品，包装、Logo、颜色、比例保持一致，不重绘包装文字。第2张是参考图，学习它的构图、场景材质、光线和文字层级；不复制它的品牌、产品和人物。",
		fmt.Sprintf("【画面】%s %s %s", strings.TrimSpace(plan.SceneDesc), strings.TrimSpace(plan.SubjectDesc), strings.TrimSpace(plan.Composition)),
		"【光线质感】" + strings.TrimSpace(plan.Atmosphere),
		"【文字】按层级依次排布：" + compileTextBlocks(plan.TextBlocks) + "。文字全部放在商品以外的留白区域，不压商品、不贴边、字形清晰。",
		requirement,
	}
	if layout != nil {
		sections = append(sections, originalAssetProtection)
	}
	sections = append(sections, "【避免】"+compressNegative(pack))
	return strings.Join(sections, "\n")
}

func compileTextBlocks(blocks []PlanTextBlock) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		label := planTextBlockRoles[block.Role]
		if label == "" {
			continue
		}
		detail := strings.TrimSpace(block.Zone)
		switch block.Role {
		case "title":
			detail += "，大字两行以内"
		case "subtitle", "benefit", "brand", "badge":
			detail += "，小字"
		}
		parts = append(parts, fmt.Sprintf("%s「%s」（%s）", label, strings.TrimSpace(block.Content), detail))
	}
	return strings.Join(parts, "；")
}

// The image model gets a short, generic avoid-list. Copy compliance (banned
// terms, facts) is enforced on the brief before generation, not in the prompt.
func compressNegative(pack RulePack) string {
	base := "错字乱码、空白文字框、英文占位字、拼图九宫格、模糊畸变、水印边框、参考图的原品牌原文案、改变产品包装与比例"
	if utf8.RuneCountInString(base) <= 80 {
		return base
	}
	return string([]rune(base)[:80])
}
