package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var requiredPromptSections = []string{"【素材说明】", "【画面】", "【光线质感】", "【文字】", "【要求】", "【避免】"}

type Violation struct {
	Level  string `json:"level"`
	Rule   string `json:"rule"`
	Detail string `json:"detail"`
}

func validatePlan(pack RulePack, overlay, prompt string) []Violation {
	out := make([]Violation, 0)
	promptOverlay := strings.TrimSpace(extractPromptSection(prompt, "【文字】"))
	allOverlay := normalizePolicyText(strings.TrimSpace(overlay + "\n" + promptOverlay))
	promptBody := regexp.MustCompile(`【避免】[\s\S]*$`).ReplaceAllString(prompt, "")
	for _, term := range pack.BannedTerms {
		term = normalizePolicyText(term)
		if strings.Contains(allOverlay, term) {
			out = append(out, Violation{Level: "error", Rule: "违禁词", Detail: fmt.Sprintf("图上文字命中「%s」", term)})
		} else if hasPositiveMention(promptBody, term) {
			out = append(out, Violation{Level: "error", Rule: "违禁词", Detail: fmt.Sprintf("提示词正文命中「%s」", term)})
		}
	}
	blocks := parseOverlayBlocks(allOverlay)
	if promptOverlay == "" || len(blocks) == 0 || regexp.MustCompile(`不新增文字|无文字|不添加文字`).MatchString(allOverlay) {
		out = append(out, Violation{Level: "error", Rule: "缺卖点文字", Detail: "成品主图必须有卖点文字"})
	} else {
		tooLong := make([]string, 0)
		for _, block := range blocks {
			if countCopyChars(block.Text) > pack.MaxBlockChars {
				tooLong = append(tooLong, fmt.Sprintf("%s「%s」%d字", emptyFallback(block.Label, "某处"), block.Text, countCopyChars(block.Text)))
			}
		}
		if len(tooLong) > 0 {
			out = append(out, Violation{Level: "warn", Rule: "单块文字偏长", Detail: strings.Join(tooLong, "；")})
		}
	}
	if pack.ID == "buv-xiaolvni" && hasEmptyInformationArea(allOverlay) {
		out = append(out, Violation{Level: "error", Rule: "空白信息区", Detail: "保留的信息块不能只删文字留空；请填入已确认卖点，或合并色块并完整排版。"})
	}
	missing := make([]string, 0)
	for _, section := range requiredPromptSections {
		if !strings.Contains(prompt, section) {
			missing = append(missing, section)
		}
	}
	if len(missing) > 0 {
		out = append(out, Violation{Level: "error", Rule: "提示词结构不完整", Detail: "缺少小节：" + strings.Join(missing, "、")})
	}
	scene := extractPromptSection(prompt, "【画面】")
	hits := make([]string, 0)
	for _, term := range pack.BannedBackgroundTerms {
		if hasPositiveMention(scene, term) {
			hits = append(hits, term)
		}
	}
	if len(hits) > 0 {
		out = append(out, Violation{Level: "warn", Rule: "背景可能越界", Detail: "场景包含禁用元素：" + strings.Join(hits, "、")})
	}
	return out
}

func validatePlanBrief(pack RulePack, plan PlanPayload, prompt string, allowFooter bool) []Violation {
	overlay := textOverlayFromBlocks(plan.TextBlocks)
	out := validatePlan(pack, overlay, prompt)
	for _, block := range plan.TextBlocks {
		length := countCopyChars(block.Content)
		if block.Role == "title" && length > 10 {
			out = append(out, Violation{Level: "warn", Rule: "标题偏长", Detail: fmt.Sprintf("标题「%s」%d字，建议不超过10字", block.Content, length)})
		}
		if block.Role == "footer" && !allowFooter {
			out = append(out, Violation{Level: "warn", Rule: "底栏越界", Detail: "参考图未识别到底栏，新增 footer 文字块可能改变参考版式"})
		}
	}
	return deduplicateViolations(out)
}

func deduplicateViolations(items []Violation) []Violation {
	out := make([]Violation, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		key := item.Level + "\x00" + item.Rule + "\x00" + item.Detail
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

func analysisHasFooter(analysis AnalysisPayload) bool {
	for _, block := range analysis.TextBlocks {
		value := block.Position + " " + block.Role
		if strings.Contains(value, "底栏") || strings.Contains(value, "底部信息") || strings.Contains(value, "footer") {
			return true
		}
	}
	return strings.Contains(analysis.Layout, "底栏") || strings.Contains(analysis.Layout, "底部信息条")
}

type overlayBlock struct{ Label, Text string }

func hasEmptyInformationArea(value string) bool {
	for _, clause := range regexp.MustCompile(`[。；;\n]+`).Split(value, -1) {
		if !regexp.MustCompile(`底部左侧|促销区|标签|胶囊`).MatchString(clause) {
			continue
		}
		filled := regexp.MustCompile(`[「『“"]([^」』”"\n]+)[」』”"]`).MatchString(clause) && regexp.MustCompile(`写|用|替换|填入|改为`).MatchString(clause)
		merged := regexp.MustCompile(`合并|移除|删除`).MatchString(clause)
		for _, instruction := range regexp.MustCompile(`[，,]+`).Split(clause, -1) {
			instruction = strings.TrimSpace(instruction)
			if regexp.MustCompile(`^(?:禁止|不得|不能|不要|避免)`).MatchString(instruction) {
				continue
			}
			if regexp.MustCompile(`(?:内部|内容|文字区)(?:保持|为|是|留作|留成)?(?:干净)?(?:空白|留白|为空)`).MatchString(instruction) {
				return true
			}
			padding := regexp.MustCompile(`四周|内边距|外边距|安全边距|周围`).MatchString(instruction)
			if !filled && !merged && !padding && regexp.MustCompile(`(?:保持|保留|留出)(?:干净)?(?:空白|留白)|不添加促销|不放促销|无促销文字`).MatchString(instruction) {
				return true
			}
		}
	}
	return false
}

func parseOverlayBlocks(value string) []overlayBlock {
	// Planner overlays include positions/fonts alongside quoted final copy.
	// Count the printed strings rather than treating all design instructions as one line.
	quoted := regexp.MustCompile(`[「『“"]([^」』”"\n]+)[」』”"]`).FindAllStringSubmatch(value, -1)
	if len(quoted) > 0 {
		out := make([]overlayBlock, 0, len(quoted))
		for _, m := range quoted {
			out = append(out, overlayBlock{Text: m[1]})
		}
		return out
	}
	parts := regexp.MustCompile(`[|｜\n]+`).Split(value, -1)
	out := make([]overlayBlock, 0, len(parts))
	for _, raw := range parts {
		part := strings.TrimSpace(raw)
		if part == "" {
			continue
		}
		label, text := "", part
		if index := strings.IndexAny(part, ":："); index > 0 && index <= 10 {
			label, text = strings.TrimSpace(part[:index]), strings.TrimSpace(part[index+1:])
		}
		if countCopyChars(text) > 0 {
			out = append(out, overlayBlock{Label: label, Text: text})
		}
	}
	return out
}

func countCopyChars(value string) int {
	count := 0
	for _, r := range value {
		if !unicode.IsSpace(r) && !unicode.IsPunct(r) && !unicode.IsSymbol(r) {
			count++
		}
	}
	return count
}

var explicitNegation = regexp.MustCompile(`(?:禁止|严禁|避免|不得|不许|不可|不能|勿|杜绝|不出现|不生成|不包含|不使用|排除|去除|剔除)(?:出现|生成|使用|包含|添加)?(?:任何|所有|相关|这类|此类)?\s*`)
var positiveInstruction = regexp.MustCompile(`主标题|副标题|写入|写成|写上|强调|必须|要求|保留|使用|添加|突出`)

func hasPositiveMention(value, term string) bool {
	value = normalizePolicyText(value)
	term = normalizePolicyText(term)
	if term == "" {
		return false
	}
	for _, clause := range regexp.MustCompile(`[。；;\n！!？?]+|，(?:但|但是|同时|并且|不过|然而)`).Split(value, -1) {
		remaining := clause
		for {
			index := strings.Index(remaining, term)
			if index < 0 {
				break
			}
			prefix := remaining[:index]
			// Commas and adversative transitions reset the scope of an earlier
			// negation, so every occurrence is evaluated against its local phrase.
			if reset := strings.LastIndexAny(prefix, "，,"); reset >= 0 {
				prefix = prefix[reset+1:]
			}
			if !isExplicitlyNegated(prefix) {
				return true
			}
			remaining = remaining[index+len(term):]
		}
	}
	return false
}

func isExplicitlyNegated(prefix string) bool {
	matches := explicitNegation.FindAllStringIndex(prefix, -1)
	if len(matches) == 0 {
		return false
	}
	last := matches[len(matches)-1]
	// An explicit negative introducer also governs a coordinated Chinese list,
	// e.g.「不生成真实场景、浴室、水花」. Any later positive instruction
	// verb ends that scope, so「禁止祛痘，主标题写祛痘」still blocks.
	return !positiveInstruction.MatchString(prefix[last[1]:])
}

func normalizePolicyText(value string) string {
	value = norm.NFKC.String(value)
	return strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cf) {
			return -1
		}
		return r
	}, value)
}

func removePromptSection(prompt, section string) string {
	for {
		start := strings.Index(prompt, section)
		if start < 0 {
			return prompt
		}
		end := len(prompt)
		if next := strings.Index(prompt[start+len(section):], "【"); next >= 0 {
			end = start + len(section) + next
		}
		prompt = prompt[:start] + prompt[end:]
	}
}

func extractPromptSection(prompt, section string) string {
	start := strings.Index(prompt, section)
	if start < 0 {
		return ""
	}
	value := prompt[start+len(section):]
	if end := strings.Index(value, "【"); end >= 0 {
		value = value[:end]
	}
	return value
}

func hasBlockingViolation(items []Violation) bool {
	for _, item := range items {
		if item.Level == "error" {
			return true
		}
	}
	return false
}

func emptyFallback(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
