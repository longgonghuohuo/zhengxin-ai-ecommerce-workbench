package service

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
)

const outputAspectRatioTolerance = 0.02

var standardOutputSizes = map[string][2]int{
	"1:1":  {1024, 1024},
	"4:5":  {1024, 1280},
	"5:4":  {1280, 1024},
	"3:4":  {1536, 2048},
	"4:3":  {2048, 1536},
	"2:3":  {1024, 1536},
	"3:2":  {1536, 1024},
	"9:16": {1152, 2048},
	"16:9": {2048, 1152},
	"21:9": {2016, 864},
	"9:21": {864, 2016},
}

func assignReferenceIDs(referenceIDs []uint, outputCount int) ([]uint, error) {
	if len(referenceIDs) == 0 {
		return nil, fmt.Errorf("至少需要一张参考图")
	}
	if outputCount <= 0 {
		return nil, fmt.Errorf("输出数量必须大于 0")
	}
	assigned := make([]uint, outputCount)
	for index := range assigned {
		assigned[index] = referenceIDs[index%len(referenceIDs)]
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
	if len(referenceIDs) == 0 || len(referenceIDs) > model.MaxReferenceImages {
		return fmt.Errorf("参考图数量必须为 1-%d 张", model.MaxReferenceImages)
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

func trimText(value string, max int) string {
	value = strings.TrimSpace(value)
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}

func defaultVisualRole(slot int) string {
	return fmt.Sprintf("待拆解参考逻辑 #%d", slot)
}

func outputSizeForReference(width, height int) (int, int, error) {
	if width <= 0 || height <= 0 {
		return 0, 0, fmt.Errorf("参考图宽高无效: %dx%d", width, height)
	}
	ratio := float64(width) / float64(height)
	if ratio < 1.0/3.0 || ratio > 3.0 {
		return 0, 0, fmt.Errorf("参考图比例 %.4f 超出图片模型支持范围 1:3-3:1", ratio)
	}
	label := aspectRatioLabel(width, height)
	if size, ok := standardOutputSizes[label]; ok {
		return size[0], size[1], nil
	}

	const targetLongEdge = 1536
	outputWidth, outputHeight := targetLongEdge, targetLongEdge
	if width > height {
		outputHeight = roundToMultiple(float64(targetLongEdge)/ratio, 16)
	} else {
		outputWidth = roundToMultiple(float64(targetLongEdge)*ratio, 16)
	}
	if outputWidth*outputHeight < 655360 {
		if width > height {
			outputWidth = 2048
			outputHeight = roundToMultiple(float64(outputWidth)/ratio, 16)
		} else {
			outputHeight = 2048
			outputWidth = roundToMultiple(float64(outputHeight)*ratio, 16)
		}
	}
	if err := validateImageDimensions(outputWidth, outputHeight, width, height); err != nil {
		return 0, 0, fmt.Errorf("无法为参考图计算等比例输出尺寸: %w", err)
	}
	return outputWidth, outputHeight, nil
}

func aspectRatioLabel(width, height int) string {
	if width <= 0 || height <= 0 {
		return "unknown"
	}
	divisor := greatestCommonDivisor(width, height)
	return strconv.Itoa(width/divisor) + ":" + strconv.Itoa(height/divisor)
}

func imageOrientation(width, height int) string {
	switch {
	case width > height:
		return "landscape"
	case width < height:
		return "portrait"
	default:
		return "square"
	}
}

func validateImageDimensions(actualWidth, actualHeight, expectedWidth, expectedHeight int) error {
	if actualWidth <= 0 || actualHeight <= 0 || expectedWidth <= 0 || expectedHeight <= 0 {
		return fmt.Errorf("图片宽高无效: actual=%dx%d expected=%dx%d", actualWidth, actualHeight, expectedWidth, expectedHeight)
	}
	actualRatio := float64(actualWidth) / float64(actualHeight)
	expectedRatio := float64(expectedWidth) / float64(expectedHeight)
	difference := relativeRatioDifference(actualRatio, expectedRatio)
	if difference > outputAspectRatioTolerance {
		return fmt.Errorf("生成图比例不符合参考图: actual=%dx%d expected=%dx%d deviation=%.2f%% tolerance=%.2f%%",
			actualWidth, actualHeight, expectedWidth, expectedHeight, difference*100, outputAspectRatioTolerance*100)
	}
	return nil
}

func relativeRatioDifference(actual, expected float64) float64 {
	if expected == 0 {
		return math.Inf(1)
	}
	return math.Abs(actual-expected) / math.Abs(expected)
}

func greatestCommonDivisor(left, right int) int {
	for right != 0 {
		left, right = right, left%right
	}
	if left < 0 {
		return -left
	}
	return left
}

func roundToMultiple(value float64, multiple int) int {
	return max(multiple, int(math.Round(value/float64(multiple)))*multiple)
}
