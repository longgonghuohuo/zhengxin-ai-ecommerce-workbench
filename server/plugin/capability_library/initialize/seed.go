package initialize

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"go.uber.org/zap"
	"gorm.io/gorm/clause"
)

// Seed imports built-in capability masters after the tables exist.
func Seed(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	assets, err := buildSeedAssets()
	if err != nil {
		global.GVA_LOG.Error("解析 capability_library 种子数据失败", zap.Error(err))
		return
	}
	result := global.GVA_DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "seed_key"}},
		DoNothing: true,
	}).CreateInBatches(&assets, 50)
	if result.Error != nil {
		global.GVA_LOG.Error("导入 capability_library 种子数据失败", zap.Error(result.Error))
		return
	}
	if result.RowsAffected > 0 {
		global.GVA_LOG.Info("已补充 capability_library 种子资产", zap.Int64("created", result.RowsAffected))
	}
}

var capabilitySeedNamespace = uuid.MustParse("692b4ab6-79fc-45f6-87c4-7ca62f61f27e")

var platformTags = map[string]struct{}{
	"亚马逊": {}, "天猫": {}, "淘宝": {}, "抖音": {}, "小红书": {}, "Shopee": {},
	"Facebook": {}, "独立站": {}, "猫超": {}, "直播": {}, "跨境": {}, "电商": {},
}

func seedAssets() []model.CapabilityAsset {
	assets, err := buildSeedAssets()
	if err != nil {
		panic(err)
	}
	return assets
}

func buildSeedAssets() ([]model.CapabilityAsset, error) {
	lines := strings.Split(strings.TrimSpace(strings.Join([]string{
		seedAssetSource,
		xiaohongshuSeedAssetSource,
		bossSeedAssetSource,
	}, "\n")), "\n")
	assets := make([]model.CapabilityAsset, 0, len(lines))
	for index, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, "~")
		if len(parts) != 8 {
			return nil, fmt.Errorf("第 %d 条种子字段数为 %d，期望 8", index+1, len(parts))
		}
		module, scene, name, assetType := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2]), strings.TrimSpace(parts[3])
		problem, input, output := strings.TrimSpace(parts[4]), strings.TrimSpace(parts[5]), strings.TrimSpace(parts[6])
		if assetType != model.AssetTypeAgent && assetType != model.AssetTypeSkill {
			return nil, fmt.Errorf("第 %d 条种子类型非法: %s", index+1, assetType)
		}
		tags := splitSeedList(parts[7])
		platforms := make([]string, 0)
		for _, tag := range tags {
			if _, exists := platformTags[tag]; exists {
				platforms = append(platforms, tag)
			}
		}
		seedKey := strings.Join([]string{"v1", assetType, module, scene, name}, "|")
		masterContent := generateSeedMasterContent(name, assetType, problem, input, output)
		if override, exists := seedMasterContentOverride(name); exists {
			masterContent = override
		}
		extension := seedExtension(name)
		assets = append(assets, model.CapabilityAsset{
			AssetUUID: uuid.NewSHA1(capabilitySeedNamespace, []byte(seedKey)), Name: name, AssetType: assetType,
			BusinessModule: module, Scene: scene, PrimaryCategory: extension.PrimaryCategory, SecondaryCategory: extension.SecondaryCategory,
			Description: problem, Problem: problem, Input: input, Output: output,
			Platforms: platforms, Tags: tags, MasterContent: masterContent, Files: append([]model.CapabilityFile(nil), extension.Files...),
			InternalNote: extension.InternalNote,
			SeedKey:      &seedKey, Status: 1,
		})
	}
	return assets, nil
}

func seedMasterContentOverride(name string) (string, bool) {
	if override, exists := seedPromptOverrides[name]; exists {
		return strings.TrimSpace(override), true
	}
	if override, exists := xiaohongshuPromptOverrides[name]; exists {
		return strings.TrimSpace(override), true
	}
	if override, exists := bossPromptOverrides[name]; exists {
		return strings.TrimSpace(override), true
	}
	return "", false
}

func seedExtension(name string) xiaohongshuSeedExtension {
	if extension, exists := xiaohongshuSeedExtensions[name]; exists {
		return extension
	}
	if extension, exists := bossSeedExtensions[name]; exists {
		return extension
	}
	return xiaohongshuSeedExtension{}
}

func splitSeedList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, exists := seen[part]; exists {
			continue
		}
		seen[part] = struct{}{}
		result = append(result, part)
	}
	return result
}

func generateSeedMasterContent(name, assetType, problem, input, output string) string {
	if assetType == model.AssetTypeSkill {
		return fmt.Sprintf(`# Skill: %s

## 目标
%s

## 输入
%s

## 执行流程
1. 检查输入是否完整，缺失关键信息时一次只追问一个问题。
2. 先提取事实、约束和判断标准，再按场景组织执行步骤。
3. 输出中区分事实、推断和建议，不编造无法验证的数据。
4. 对关键结果进行完整性检查，并给出下一步可执行动作。

## 输出
%s

## 约束
- 保留原始信息，不擅自修改业务事实。
- 输出使用清晰的中文结构，便于内部人员继续调整。
- 如输入不足，明确列出待补充项。`, name, problem, input, output)
	}
	return fmt.Sprintf(`# 角色
你是「%s」，一名熟悉真实业务流程的 AI 顾问。

# 目标
%s

# 用户输入
%s

# 工作流程
1. 先复述任务目标、业务背景和限制条件，确认理解一致。
2. 提取输入中的事实、假设和缺口，缺少关键信息时一次只追问一个问题。
3. 按业务场景完成分析，说明判断依据，不编造数据或客户事实。
4. 输出可直接执行的结果，并列出优先级、风险和下一步动作。

# 输出
%s

# 约束
- 使用清晰、具体、可执行的中文。
- 事实、推断和建议必须分开表达。
- 不能确定的内容明确标注待确认。`, name, problem, input, output)
}
