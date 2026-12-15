package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"unicode"
)

type copyOptionsPayload struct {
	Title           string   `json:"title"`
	BenefitCodes    []string `json:"benefitCodes"`
	Prices          []string `json:"prices"`
	Layout          string   `json:"layout"`
	BackgroundColor string   `json:"backgroundColor"`
}

func normalizeCopyOptions(pack RulePack, raw []byte) ([]byte, error) {
	if len(raw) == 0 || string(raw) == "null" || string(raw) == "{}" {
		return []byte(`{}`), nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var value copyOptionsPayload
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("文案选项格式无效: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return nil, fmt.Errorf("文案选项包含多个 JSON 值")
	}
	value.Title = strings.TrimSpace(value.Title)
	value.Layout = strings.TrimSpace(value.Layout)
	value.BackgroundColor = strings.TrimSpace(value.BackgroundColor)
	if len(value.BenefitCodes) > 7 || len(value.Prices) > 6 {
		return nil, fmt.Errorf("文案选项数量超过规则包上限")
	}
	if pack.ID == "generic" && (value.Title != "" || len(value.BenefitCodes) > 0 || len(value.Prices) > 0 || value.Layout != "" || value.BackgroundColor != "") {
		return nil, fmt.Errorf("通用规则包不接受预设文案、价格或版式")
	}
	if value.Title != "" && !containsString(pack.OptionMenus.Titles, value.Title) {
		return nil, fmt.Errorf("主标题不在当前规则包允许列表")
	}
	benefits := make([]string, 0, len(pack.OptionMenus.Benefits))
	for _, item := range pack.OptionMenus.Benefits {
		benefits = append(benefits, item.Code)
	}
	for _, code := range value.BenefitCodes {
		if !containsString(benefits, code) {
			return nil, fmt.Errorf("利益点 %s 不在当前规则包允许列表", code)
		}
	}
	for _, price := range value.Prices {
		if !containsString(pack.OptionMenus.Prices, price) {
			return nil, fmt.Errorf("价格或促销不在当前规则包允许列表")
		}
	}
	if value.Layout != "" && !containsString(pack.OptionMenus.Layouts, value.Layout) {
		return nil, fmt.Errorf("版式不在当前规则包允许列表")
	}
	if len([]rune(value.BackgroundColor)) > 30 || strings.ContainsAny(value.BackgroundColor, "【】\r\n") || strings.IndexFunc(value.BackgroundColor, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("背景颜色格式无效")
	}
	normalized, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("序列化文案选项失败: %w", err)
	}
	return normalized, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
