package service

import (
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/detail_page_generator/model/request"
)

const apparelIdentityConstraint = "服饰约束：严格保持同一件服装的版型、廓形、花色、图案位置、领口、袖型、门襟、扣位、面料纹理与原有真实标识；不得增删口袋、印花、拉链或装饰。不能从图片确认的纤维成分比例、尺码数值、认证、工艺过程与售后承诺必须省略；用户提供的真实规格可以使用，不得自行补全。"

func productSetCount(items []modelRequest.ProductSetItem) int {
	count := 0
	for _, item := range items {
		count += item.Count
	}
	return count
}

func validateProductSetInput(req modelRequest.CreateTaskRequest) error {
	if len(req.ReferenceAssetIDs) > 0 || len(req.ModuleCodes) > 0 {
		return fmt.Errorf("服饰套图模式不接受参考图或详情模块配置")
	}
	if len(req.ProductSetItems) == 0 || len(req.ProductSetItems) > len(model.ProductSetRoles()) {
		return fmt.Errorf("请选择 1-4 种套图角色")
	}
	seen := make(map[string]bool, len(req.ProductSetItems))
	for _, item := range req.ProductSetItems {
		if _, ok := model.FindProductSetRole(item.Code); !ok {
			return fmt.Errorf("未知套图角色: %s", item.Code)
		}
		if seen[item.Code] {
			return fmt.Errorf("套图角色重复: %s", item.Code)
		}
		seen[item.Code] = true
		if item.Count < 1 || item.Count > model.MaxProductSetPerRole {
			return fmt.Errorf("每种套图角色数量必须为 1-%d 张: %s", model.MaxProductSetPerRole, item.Code)
		}
	}
	if count := productSetCount(req.ProductSetItems); count < 1 || count > model.MaxProductSetImages {
		return fmt.Errorf("套图总数量必须为 1-%d 张", model.MaxProductSetImages)
	}
	if _, ok := model.FindPlatform(req.Platform); !ok {
		return fmt.Errorf("未知的目标平台: %s", req.Platform)
	}
	if _, ok := model.FindLanguage(req.Language); !ok {
		return fmt.Errorf("未知的输出语言: %s", req.Language)
	}
	return nil
}

func buildApparelModulePrompt(productCount int, definition model.DetailModule, platform model.Platform, language model.Language, sellingPoints, instruction string) string {
	prompt := buildModulePrompt(productCount, definition, platform, language, sellingPoints) + "\n" + apparelIdentityConstraint
	if value := strings.TrimSpace(instruction); value != "" {
		prompt += "\n在保持商品身份及事实约束的前提下，补充画面要求：" + trimText(value, 2000)
	}
	return prompt
}

func buildProductSetResults(taskID uint, req modelRequest.CreateTaskRequest) ([]model.Result, error) {
	if err := validateProductSetInput(req); err != nil {
		return nil, err
	}
	platform, _ := model.FindPlatform(req.Platform)
	language, _ := model.FindLanguage(req.Language)
	results := make([]model.Result, 0, productSetCount(req.ProductSetItems))
	for _, item := range req.ProductSetItems {
		definition, _ := model.FindProductSetRole(item.Code)
		for slot := 1; slot <= item.Count; slot++ {
			prompt := buildApparelModulePrompt(len(req.ProductAssetIDs), definition, platform, language, req.SellingPoints, req.Prompt)
			prompt += fmt.Sprintf("\n套图角色「%s」的第 %d/%d 张，单独输出一张图。变化要求：%s", definition.Name, slot, item.Count, productSetVariation(item.Code, slot))
			results = append(results, model.Result{TaskID: taskID, ModuleCode: item.Code, SlotIndex: slot, Status: model.StatusQueued, Prompt: prompt})
		}
	}
	return results, nil
}

func productSetVariation(code string, slot int) string {
	variations := map[string][]string{
		"white_background": {"完整正面展示，主体居中。", "保持已知角度，采用不同留白比例的完整服装构图。", "采用较近的完整服装构图，仍不得裁掉衣摆与袖口。"},
		"usage_scene":      {"展示日常穿搭环境，服装为明确主角。", "采用不同背景距离与侧向光线的生活场景，保持服装身份。", "采用简洁室内陈列场景与柔和自然光，突出服装整体。"},
		"detail_closeup":   {"优先展示产品图中真实可见的领口或上半身细节。", "优先展示真实可见的面料纹理或接缝细节。", "优先展示真实可见的袖口、衣摆或扣位细节。"},
		"selling_point":    {"围绕一个已提供或可见的核心卖点组织主体与留白。", "用局部放大构图说明另一项已提供或可见的卖点；没有新事实则换构图。", "用整体与局部组合呈现已确认卖点，禁止虚构对比效果。"},
	}
	if items := variations[code]; slot >= 1 && slot <= len(items) {
		return items[slot-1]
	}
	return "保持同一商品，使用不同构图；不补画不可见信息。"
}
