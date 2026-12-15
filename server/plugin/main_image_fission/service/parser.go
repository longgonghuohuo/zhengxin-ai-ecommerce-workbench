package service

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type TriItem struct {
	FormCode     string `json:"form_code"`
	FormName     string `json:"form_name"`
	FormDetail   string `json:"form_detail"`
	MethodCode   string `json:"method_code"`
	MethodName   string `json:"method_name"`
	MethodDetail string `json:"method_detail"`
	Evidence     string `json:"evidence"`
	WhyWorks     string `json:"why_works"`
}

type AnalysisPayload struct {
	Template          *referenceLayout `json:"template,omitempty"`
	Overall           string           `json:"overall"`
	FrameworkType     string           `json:"framework_type"`
	Layout            string           `json:"layout"`
	Audience          string           `json:"audience"`
	PainPoint         string           `json:"pain_point"`
	TextBlocks        []TextBlock      `json:"text_blocks"`
	SellingPointStyle string           `json:"selling_point_style"`
	Scene             TriItem          `json:"scene"`
	People            TriItem          `json:"people"`
	Need              TriItem          `json:"need"`
	Formula           string           `json:"formula"`
	KeySuccess        string           `json:"key_success"`
	WeakPoint         string           `json:"weak_point"`
	CategoryGuess     string           `json:"category_guess"`
	Transferable      []string         `json:"transferable"`
	NonTransferable   []string         `json:"non_transferable"`
}

type TextBlock struct {
	Position string `json:"position"`
	Content  string `json:"content"`
	Role     string `json:"role"`
	Style    string `json:"style"`
}

type PlanPayload struct {
	Index           int             `json:"index"`
	NewFormula      string          `json:"new_formula"`
	Title           string          `json:"title"`
	Inherited       string          `json:"inherited"`
	Changed         string          `json:"changed"`
	TargetsWeakness string          `json:"targets_weakness"`
	SceneDesc       string          `json:"scene_desc"`
	SubjectDesc     string          `json:"subject_desc"`
	Atmosphere      string          `json:"atmosphere"`
	Composition     string          `json:"composition"`
	TextBlocks      []PlanTextBlock `json:"text_blocks"`
	TextOverlay     string          `json:"-"`
	ImagePrompt     string          `json:"-"`
}

type PlanTextBlock struct {
	Role    string `json:"role"`
	Content string `json:"content"`
	Zone    string `json:"zone"`
}

var planTextBlockRoles = map[string]string{
	"brand":    "品牌",
	"title":    "标题",
	"subtitle": "辅助",
	"benefit":  "卖点",
	"footer":   "底栏",
	"badge":    "标签",
}

func parseAnalysisPayload(content string) (AnalysisPayload, error) {
	var payload AnalysisPayload
	if err := decodeStrictJSON(content, '{', '}', &payload); err != nil {
		return payload, fmt.Errorf("解析主图分析结果失败: %w", err)
	}
	if strings.TrimSpace(payload.Overall) == "" || strings.TrimSpace(payload.Formula) == "" ||
		strings.TrimSpace(payload.FrameworkType) == "" || strings.TrimSpace(payload.Audience) == "" ||
		strings.TrimSpace(payload.PainPoint) == "" || len(payload.TextBlocks) == 0 ||
		strings.TrimSpace(payload.Scene.FormName) == "" || strings.TrimSpace(payload.People.FormName) == "" ||
		strings.TrimSpace(payload.Need.FormName) == "" || len(payload.Transferable) == 0 || len(payload.NonTransferable) == 0 {
		return payload, fmt.Errorf("解析主图分析结果失败: 必填字段不完整")
	}
	return payload, nil
}

func parsePlansPayload(content string, expected int) ([]PlanPayload, error) {
	plans := make([]PlanPayload, 0)
	if err := decodeStrictJSON(content, '[', ']', &plans); err != nil {
		return plans, fmt.Errorf("解析方案扩展结果失败: %w", err)
	}
	if len(plans) != expected {
		return plans, fmt.Errorf("解析方案扩展结果失败: 方案数量为 %d，期望 %d", len(plans), expected)
	}
	seen := make(map[int]struct{}, len(plans))
	for index := range plans {
		plan := &plans[index]
		if plan.Index < 1 || plan.Index > expected {
			return plans, fmt.Errorf("解析方案扩展结果失败: index=%d 越界", plan.Index)
		}
		if _, exists := seen[plan.Index]; exists {
			return plans, fmt.Errorf("解析方案扩展结果失败: index=%d 重复", plan.Index)
		}
		seen[plan.Index] = struct{}{}
		if strings.TrimSpace(plan.Title) == "" || strings.TrimSpace(plan.NewFormula) == "" ||
			strings.TrimSpace(plan.SceneDesc) == "" || strings.TrimSpace(plan.SubjectDesc) == "" ||
			strings.TrimSpace(plan.Atmosphere) == "" || strings.TrimSpace(plan.Composition) == "" {
			return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案必填字段不完整", plan.Index)
		}
		if len([]rune(plan.Title)) > 500 || len([]rune(plan.NewFormula)) > 500 {
			return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案字段超过长度限制", plan.Index)
		}
		if len(plan.TextBlocks) < 1 || len(plan.TextBlocks) > 8 {
			return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案文字块数量必须为 1-8", plan.Index)
		}
		hasTitle := false
		for blockIndex := range plan.TextBlocks {
			block := &plan.TextBlocks[blockIndex]
			block.Role = strings.TrimSpace(block.Role)
			block.Content = strings.TrimSpace(block.Content)
			block.Zone = strings.TrimSpace(block.Zone)
			if _, ok := planTextBlockRoles[block.Role]; !ok {
				return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案第 %d 个文字块角色非法", plan.Index, blockIndex+1)
			}
			if block.Content == "" || strings.ContainsAny(block.Content, "\r\n\"“”「」『』") {
				return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案第 %d 个文字块文案非法", plan.Index, blockIndex+1)
			}
			if block.Zone == "" {
				return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案第 %d 个文字块区域为空", plan.Index, blockIndex+1)
			}
			if block.Role == "title" {
				hasTitle = true
			}
		}
		if !hasTitle {
			return plans, fmt.Errorf("解析方案扩展结果失败: 第 %d 个方案缺少 title 文字块", plan.Index)
		}
		plan.TextOverlay = textOverlayFromBlocks(plan.TextBlocks)
	}
	return plans, nil
}

func textOverlayFromBlocks(blocks []PlanTextBlock) string {
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		label, ok := planTextBlockRoles[block.Role]
		if !ok || strings.TrimSpace(block.Content) == "" {
			continue
		}
		parts = append(parts, label+"："+strings.TrimSpace(block.Content))
	}
	return strings.Join(parts, " | ")
}

func normalizeEndorsementZones(blocks []PlanTextBlock, layout *endorsementLayout) {
	if layout == nil {
		return
	}
	product := "右"
	if layout.Side == "right" {
		product = "左"
	}
	allowed := func(zone string, values ...string) bool {
		for _, value := range values {
			if zone == value {
				return true
			}
		}
		return false
	}
	for index := range blocks {
		block := &blocks[index]
		switch block.Role {
		case "title", "subtitle":
			allowedTitleZone := block.Zone == "顶部" || (layout.Side == "left" && block.Zone == product+"上")
			if !allowedTitleZone {
				block.Zone = "顶部"
			}
		case "brand", "badge":
			if !allowed(block.Zone, "左上", "右上", "顶部") {
				block.Zone = "顶部"
			}
		case "benefit":
			if !allowed(block.Zone, "底部"+product, product+"上") {
				block.Zone = "底部" + product
			}
		case "footer":
			block.Zone = "底部" + product
		}
	}
}

func validatePlanTextBlocks(blocks []PlanTextBlock) error {
	if len(blocks) < 1 || len(blocks) > 8 {
		return fmt.Errorf("文字块数量必须为 1-8")
	}
	hasTitle := false
	for index, block := range blocks {
		if _, ok := planTextBlockRoles[strings.TrimSpace(block.Role)]; !ok {
			return fmt.Errorf("第 %d 个文字块角色非法", index+1)
		}
		content := strings.TrimSpace(block.Content)
		if content == "" || strings.ContainsAny(content, "\r\n\"“”「」『』") {
			return fmt.Errorf("第 %d 个文字块文案非法", index+1)
		}
		if strings.TrimSpace(block.Zone) == "" {
			return fmt.Errorf("第 %d 个文字块区域为空", index+1)
		}
		if block.Role == "title" {
			hasTitle = true
		}
	}
	if !hasTitle {
		return fmt.Errorf("文字块缺少 title 角色")
	}
	return nil
}

func decodeStrictJSON(content string, open, close byte, target any) error {
	trimmed := trimJSONFence(content)
	candidate, remainder, err := extractJSONValue(trimmed, open, close)
	if err != nil {
		return err
	}
	if strings.TrimSpace(remainder) != "" {
		return fmt.Errorf("JSON 末尾存在额外内容")
	}
	decoder := json.NewDecoder(strings.NewReader(candidate))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("JSON 包含多个值")
	}
	return nil
}

func trimJSONFence(content string) string {
	trimmed := strings.TrimSpace(content)
	if strings.HasPrefix(trimmed, "```json") {
		trimmed = strings.TrimPrefix(trimmed, "```json")
	} else if strings.HasPrefix(trimmed, "```") {
		trimmed = strings.TrimPrefix(trimmed, "```")
	}
	trimmed = strings.TrimSpace(trimmed)
	trimmed = strings.TrimSuffix(trimmed, "```")
	return strings.TrimSpace(trimmed)
}

func extractJSONValue(content string, open, close byte) (string, string, error) {
	start := strings.IndexByte(content, open)
	if start < 0 {
		return "", "", fmt.Errorf("未找到 JSON 起始符")
	}
	stack := make([]byte, 0, 8)
	inString := false
	escaped := false
	for index := start; index < len(content); index++ {
		char := content[index]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		switch char {
		case '"':
			inString = true
		case '{', '[':
			stack = append(stack, char)
		case '}', ']':
			if len(stack) == 0 || !matchingDelimiter(stack[len(stack)-1], char) {
				return "", "", fmt.Errorf("JSON 括号不匹配")
			}
			stack = stack[:len(stack)-1]
			if len(stack) == 0 {
				if char != close || content[start] != open {
					return "", "", fmt.Errorf("JSON 根类型错误")
				}
				return content[start : index+1], content[index+1:], nil
			}
		}
	}
	return "", "", fmt.Errorf("JSON 不完整")
}

func matchingDelimiter(open, close byte) bool {
	return open == '{' && close == '}' || open == '[' && close == ']'
}
