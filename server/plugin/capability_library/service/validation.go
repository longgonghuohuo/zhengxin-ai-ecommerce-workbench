package service

import (
	"fmt"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
)

func validateImportAssets(req request.ImportCapabilityAssetsRequest) ([]request.CapabilityAssetInput, error) {
	if req.Schema != "nuwa-capability-library/v1" {
		return nil, fmt.Errorf("不支持的导入 schema: %s", req.Schema)
	}
	if len(req.Assets) == 0 || len(req.Assets) > 500 {
		return nil, fmt.Errorf("导入资产数量必须在 1 到 500 之间")
	}

	seenUUIDs := make(map[string]struct{}, len(req.Assets))
	normalized := make([]request.CapabilityAssetInput, 0, len(req.Assets))
	for index, input := range req.Assets {
		input.Name = strings.TrimSpace(input.Name)
		input.AssetType = strings.ToLower(strings.TrimSpace(input.AssetType))
		input.BusinessModule = strings.TrimSpace(input.BusinessModule)
		input.Scene = strings.TrimSpace(input.Scene)
		input.PrimaryCategory = strings.TrimSpace(input.PrimaryCategory)
		input.SecondaryCategory = strings.TrimSpace(input.SecondaryCategory)
		input.Description = strings.TrimSpace(input.Description)
		input.Problem = strings.TrimSpace(input.Problem)
		input.Input = strings.TrimSpace(input.Input)
		input.Output = strings.TrimSpace(input.Output)
		input.MasterContent = strings.TrimSpace(input.MasterContent)
		input.InternalNote = strings.TrimSpace(input.InternalNote)
		input.Tags = normalizeStringList(input.Tags)
		input.Platforms = normalizeStringList(input.Platforms)

		if input.Name == "" {
			return nil, fmt.Errorf("第 %d 条资产名称不能为空", index+1)
		}
		if input.AssetType != model.AssetTypeAgent && input.AssetType != model.AssetTypeSkill {
			return nil, fmt.Errorf("第 %d 条资产 assetType 必须是 agent 或 skill", index+1)
		}
		if input.MasterContent == "" {
			return nil, fmt.Errorf("第 %d 条资产公共母版不能为空", index+1)
		}
		if input.PrimaryCategory == "" && input.SecondaryCategory != "" {
			return nil, fmt.Errorf("第 %d 条资产填写二级品类前必须先填写一级品类", index+1)
		}
		if input.AssetUUID != nil {
			if *input.AssetUUID == uuid.Nil {
				return nil, fmt.Errorf("第 %d 条资产 UUID 不能为零值", index+1)
			}
			key := input.AssetUUID.String()
			if _, exists := seenUUIDs[key]; exists {
				return nil, fmt.Errorf("第 %d 条资产 UUID 与本批次重复", index+1)
			}
			seenUUIDs[key] = struct{}{}
		}
		if input.Status == nil {
			status := 1
			input.Status = &status
		} else if *input.Status != 0 && *input.Status != 1 {
			return nil, fmt.Errorf("第 %d 条资产 status 必须是 0 或 1", index+1)
		}

		files := make([]model.CapabilityFile, 0, len(input.Files))
		seenPaths := make(map[string]struct{}, len(input.Files))
		for fileIndex, file := range input.Files {
			cleanedPath, err := cleanCapabilityFilePath(file.Path)
			if err != nil {
				return nil, fmt.Errorf("第 %d 条资产第 %d 个文件路径非法: %w", index+1, fileIndex+1, err)
			}
			if _, exists := seenPaths[cleanedPath]; exists {
				return nil, fmt.Errorf("第 %d 条资产文件路径重复: %s", index+1, cleanedPath)
			}
			seenPaths[cleanedPath] = struct{}{}
			files = append(files, model.CapabilityFile{Path: cleanedPath, Content: file.Content})
		}
		input.Files = files
		normalized = append(normalized, input)
	}
	return normalized, nil
}

func buildPlanItem(asset model.CapabilityAsset, input request.ClientPlanItemInput) model.ClientPlanItem {
	assetID := asset.ID
	adaptedContent := input.AdaptedContent
	if strings.TrimSpace(adaptedContent) == "" {
		adaptedContent = asset.MasterContent
	}
	return model.ClientPlanItem{
		AssetID:           &assetID,
		AssetUUID:         asset.AssetUUID,
		AssetName:         asset.Name,
		AssetType:         asset.AssetType,
		BusinessModule:    asset.BusinessModule,
		Scene:             asset.Scene,
		PrimaryCategory:   asset.PrimaryCategory,
		SecondaryCategory: asset.SecondaryCategory,
		Problem:           asset.Problem,
		Input:             asset.Input,
		Output:            asset.Output,
		Tags:              append([]string(nil), asset.Tags...),
		Files:             append([]model.CapabilityFile(nil), asset.Files...),
		Priority:          strings.TrimSpace(input.Priority),
		Reason:            strings.TrimSpace(input.Reason),
		AdaptedContent:    adaptedContent,
		Note:              strings.TrimSpace(input.Note),
		SortOrder:         input.SortOrder,
	}
}

func buildPlanItemFromSnapshot(snapshot model.ClientPlanItem, input request.ClientPlanItemInput) model.ClientPlanItem {
	adaptedContent := input.AdaptedContent
	if strings.TrimSpace(adaptedContent) == "" {
		adaptedContent = snapshot.AdaptedContent
	}
	return model.ClientPlanItem{
		AssetID:           snapshot.AssetID,
		AssetUUID:         snapshot.AssetUUID,
		AssetName:         snapshot.AssetName,
		AssetType:         snapshot.AssetType,
		BusinessModule:    snapshot.BusinessModule,
		Scene:             snapshot.Scene,
		PrimaryCategory:   snapshot.PrimaryCategory,
		SecondaryCategory: snapshot.SecondaryCategory,
		Problem:           snapshot.Problem,
		Input:             snapshot.Input,
		Output:            snapshot.Output,
		Tags:              append([]string(nil), snapshot.Tags...),
		Files:             append([]model.CapabilityFile(nil), snapshot.Files...),
		Priority:          strings.TrimSpace(input.Priority),
		Reason:            strings.TrimSpace(input.Reason),
		AdaptedContent:    adaptedContent,
		Note:              strings.TrimSpace(input.Note),
		SortOrder:         input.SortOrder,
	}
}

func normalizeStringList(values []string) []string {
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func cleanCapabilityFilePath(value string) (string, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" || strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("必须是非空相对路径")
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fmt.Errorf("不能包含上级目录")
	}
	return cleaned, nil
}
