package aimedia

import "strings"

const noVisibleAIMarkConstraint = "【输出约束】不得新增“AI生成”、AI generated、平台标识、模型水印或类似角标；保留输入素材中已有的合法商品品牌 Logo、商标和必要文字。"

// WithoutVisibleAIMark adds the narrowest shared constraint that prevents
// providers from rendering an AI badge without stripping legitimate branding.
func WithoutVisibleAIMark(prompt string) string {
	trimmed := strings.TrimSpace(prompt)
	if strings.Contains(trimmed, noVisibleAIMarkConstraint) {
		return trimmed
	}
	if trimmed == "" {
		return noVisibleAIMarkConstraint
	}
	return trimmed + "\n\n" + noVisibleAIMarkConstraint
}
