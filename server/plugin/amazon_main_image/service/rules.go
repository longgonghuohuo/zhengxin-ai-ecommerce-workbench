package service

import (
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/amazon_main_image/model"
)

func assignReferenceIDs(referenceIDs []uint, outputCount int) ([]*uint, error) {
	if outputCount <= 0 {
		return nil, fmt.Errorf("输出数量必须大于 0")
	}
	assigned := make([]*uint, outputCount)
	if len(referenceIDs) == 0 {
		return assigned, nil
	}
	for index := range assigned {
		assetID := referenceIDs[index%len(referenceIDs)]
		assigned[index] = &assetID
	}
	return assigned, nil
}

func aggregateResultStatuses(statuses []string) (string, int, bool, error) {
	if len(statuses) == 0 {
		return "", 0, false, fmt.Errorf("结果状态不能为空")
	}
	succeeded := 0
	failed := 0
	for _, status := range statuses {
		switch status {
		case model.ResultStatusQueued, model.ResultStatusProcessing:
		case model.ResultStatusSucceeded:
			succeeded++
		case model.ResultStatusFailed:
			failed++
		default:
			return "", 0, false, fmt.Errorf("未知结果状态: %s", status)
		}
	}
	if succeeded == len(statuses) {
		return model.TaskStatusSucceeded, succeeded, true, nil
	}
	if failed == len(statuses) {
		return model.TaskStatusFailed, 0, true, nil
	}
	if succeeded+failed == len(statuses) {
		return model.TaskStatusPartialSucceeded, succeeded, true, nil
	}
	return model.TaskStatusGenerating, succeeded, false, nil
}

func validateTaskInput(productIDs, referenceIDs []uint) error {
	if len(productIDs) == 0 || len(productIDs) > model.MaxProductImages {
		return fmt.Errorf("产品图数量必须为 1-%d 张", model.MaxProductImages)
	}
	if len(referenceIDs) > model.MaxReferenceImages {
		return fmt.Errorf("参考图数量必须为 0-%d 张", model.MaxReferenceImages)
	}
	seen := make(map[uint]string, len(productIDs)+len(referenceIDs))
	for _, id := range productIDs {
		if id == 0 {
			return fmt.Errorf("产品图素材ID无效")
		}
		if _, exists := seen[id]; exists {
			return fmt.Errorf("产品图包含重复素材: assetId=%d", id)
		}
		seen[id] = model.AssetRoleProduct
	}
	for _, id := range referenceIDs {
		if id == 0 {
			return fmt.Errorf("参考图素材ID无效")
		}
		if role, exists := seen[id]; exists {
			return fmt.Errorf("素材不能重复或同时用于两个分组: assetId=%d role=%s", id, role)
		}
		seen[id] = model.AssetRoleReference
	}
	return nil
}

func validateProductMetadata(productName, amazonCategory string) error {
	if strings.TrimSpace(productName) == "" {
		return fmt.Errorf("产品名称不能为空")
	}
	if strings.TrimSpace(amazonCategory) == "" {
		return fmt.Errorf("亚马逊类目不能为空")
	}
	return nil
}

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func defaultVisualRole(slot int) string {
	roles := []string{"Amazon 白底主图", "核心利益点", "材质与细节", "结构与尺度", "使用场景", "使用方式", "包装与多角度"}
	if slot < 1 || slot > len(roles) {
		return fmt.Sprintf("Listing 图片 %d", slot)
	}
	return roles[slot-1]
}
