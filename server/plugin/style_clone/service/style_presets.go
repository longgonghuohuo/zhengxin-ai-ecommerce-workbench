package service

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/style_clone/model/request"
)

//go:embed style_presets.json
var stylePresetCatalog []byte

type StylePresetService struct{}

// List 返回独立副本，不读取任何企业/个人风格，调用者无法改变进程内目录。
func (s *StylePresetService) List() ([]model.StylePreset, error) {
	return decodeStylePresets(stylePresetCatalog)
}

func decodeStylePresets(raw []byte) ([]model.StylePreset, error) {
	rows := make([]model.StylePreset, 0)
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("读取官方风格目录失败: %w", err)
	}
	if rows == nil {
		return nil, fmt.Errorf("官方风格目录不能为 null")
	}
	seen := make(map[string]bool, len(rows))
	for i := range rows {
		row := &rows[i]
		if row.Key == "" || row.Version == "" || row.Name == "" || seen[row.Key] {
			return nil, fmt.Errorf("官方风格标识无效或重复: %q", row.Key)
		}
		seen[row.Key] = true
		if len(row.ReferenceImageURLs) < 3 || len(row.ReferenceImageURLs) > 8 || len(row.Samples) != len(row.ReferenceImageURLs) || len(row.Rules) == 0 {
			return nil, fmt.Errorf("官方风格样本或规则不完整: %s", row.Key)
		}
		if len(row.Tags) == 0 || len(row.SuitableFor) == 0 || len(row.Avoid) == 0 || row.Provenance == "" || row.Category == "" {
			return nil, fmt.Errorf("官方风格说明不完整: %s", row.Key)
		}
		images := make(map[string]bool)
		for index, url := range row.ReferenceImageURLs {
			if !strings.HasPrefix(url, "/style-library/") || strings.Contains(url, "..") || images[url] || row.Samples[index].ImageURL != url || strings.TrimSpace(row.Samples[index].Observation) == "" {
				return nil, fmt.Errorf("官方风格样本路径或审阅记录无效: %s #%d", row.Key, index+1)
			}
			images[url] = true
		}
		parts := []string{fmt.Sprintf("【官方风格】%s（%s @ %s）", row.Name, row.Key, row.Version)}
		for _, rule := range row.Rules {
			if strings.TrimSpace(rule.Dimension) == "" || strings.TrimSpace(rule.Rule) == "" {
				return nil, fmt.Errorf("官方风格包含空规则: %s", row.Key)
			}
			parts = append(parts, rule.Dimension+"："+rule.Rule)
		}
		parts = append(parts, "只迁移以上摄影风格；示例中的服装、配色、人物身份与独特道具均不得复制。产品事实优先，风格色调仅作用于背景和整体摄影氛围，不改变商品本色。")
		row.StylePrompt = strings.Join(parts, "\n")
	}
	return rows, nil
}

// Resolve 仅解析显式选择的官方风格。版本失配不自动换版，防止预览与出图不一致。
func (s *StylePresetService) Resolve(req *request.BatchGenerateRequest) (*model.StylePreset, error) {
	key, version := strings.TrimSpace(req.StylePresetKey), strings.TrimSpace(req.StylePresetVersion)
	if key == "" {
		if version != "" {
			return nil, fmt.Errorf("风格版本缺少对应预设，请重新选择风格")
		}
		return nil, nil
	}
	if req.StyleTableID != 0 {
		return nil, fmt.Errorf("官方预设与自建风格不能同时选择")
	}
	rows, err := s.List()
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Key != key {
			continue
		}
		if version != row.Version {
			return nil, fmt.Errorf("官方风格版本已变化，请刷新风格库后重新选择")
		}
		return &row, nil
	}
	return nil, fmt.Errorf("官方风格不存在或已下架，请重新选择")
}
