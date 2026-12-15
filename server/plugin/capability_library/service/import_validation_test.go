package service

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
)

func TestValidateImportAssetsRejectsInvalidData(t *testing.T) {
	duplicateID := uuid.New()
	zeroID := uuid.Nil
	tests := []struct {
		name    string
		request request.ImportCapabilityAssetsRequest
		wantErr string
	}{
		{
			name: "invalid schema",
			request: request.ImportCapabilityAssetsRequest{Schema: "other/v1", Assets: []request.CapabilityAssetInput{{
				Name: "测试", AssetType: model.AssetTypeAgent, MasterContent: "prompt",
			}}},
			wantErr: "schema",
		},
		{
			name: "invalid type",
			request: request.ImportCapabilityAssetsRequest{Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{{
				Name: "测试", AssetType: "plugin", MasterContent: "prompt",
			}}},
			wantErr: "assetType",
		},
		{
			name: "unsafe skill file path",
			request: request.ImportCapabilityAssetsRequest{Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{{
				Name: "测试 Skill", AssetType: model.AssetTypeSkill, MasterContent: "skill", Files: []model.CapabilityFile{{Path: "../secret", Content: "x"}},
			}}},
			wantErr: "文件路径",
		},
		{
			name: "zero uuid",
			request: request.ImportCapabilityAssetsRequest{Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{{
				AssetUUID: &zeroID, Name: "测试", AssetType: model.AssetTypeAgent, MasterContent: "prompt",
			}}},
			wantErr: "UUID",
		},
		{
			name: "duplicate uuid",
			request: request.ImportCapabilityAssetsRequest{Schema: "nuwa-capability-library/v1", Assets: []request.CapabilityAssetInput{
				{AssetUUID: &duplicateID, Name: "A", AssetType: model.AssetTypeAgent, MasterContent: "a"},
				{AssetUUID: &duplicateID, Name: "B", AssetType: model.AssetTypeSkill, MasterContent: "b"},
			}},
			wantErr: "重复",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateImportAssets(tt.request)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("validateImportAssets() err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestValidateImportAssetsNormalizesLists(t *testing.T) {
	req := request.ImportCapabilityAssetsRequest{
		Schema: "nuwa-capability-library/v1",
		Assets: []request.CapabilityAssetInput{{
			Name: "  内容助手  ", AssetType: model.AssetTypeAgent, MasterContent: "  prompt  ",
			Tags: []string{" 内容 ", "内容", ""}, Platforms: []string{" 小红书 ", "小红书"},
			PrimaryCategory: " 服饰鞋包 ", SecondaryCategory: " 女装 ",
		}},
	}
	got, err := validateImportAssets(req)
	if err != nil {
		t.Fatalf("validateImportAssets() error = %v", err)
	}
	if got[0].Name != "内容助手" || got[0].MasterContent != "prompt" {
		t.Fatalf("strings not normalized: %#v", got[0])
	}
	if len(got[0].Tags) != 1 || got[0].Tags[0] != "内容" {
		t.Fatalf("tags = %#v, want [内容]", got[0].Tags)
	}
	if len(got[0].Platforms) != 1 || got[0].Platforms[0] != "小红书" {
		t.Fatalf("platforms = %#v, want [小红书]", got[0].Platforms)
	}
	if got[0].PrimaryCategory != "服饰鞋包" || got[0].SecondaryCategory != "女装" {
		t.Fatalf("category = %q/%q, want 服饰鞋包/女装", got[0].PrimaryCategory, got[0].SecondaryCategory)
	}
}

func TestValidateImportAssetsRejectsSecondaryCategoryWithoutPrimary(t *testing.T) {
	req := request.ImportCapabilityAssetsRequest{
		Schema: "nuwa-capability-library/v1",
		Assets: []request.CapabilityAssetInput{{
			Name: "女装能力", AssetType: model.AssetTypeSkill, MasterContent: "skill", SecondaryCategory: "女装",
		}},
	}
	_, err := validateImportAssets(req)
	if err == nil || !strings.Contains(err.Error(), "一级品类") {
		t.Fatalf("validateImportAssets() err = %v, want primary category error", err)
	}
}
