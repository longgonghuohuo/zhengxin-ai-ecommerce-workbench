package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	response "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_fission/model/response"
	mm "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Main-image fission may select a model without changing other image tools.
const fissionImageDefaultKey = "main_image_fission_image"
const fissionAnalysisDefaultKey = "main_image_fission_analysis"

func resolveImageModel(ctx context.Context) (mm.Model, error) {
	if global.GVA_DB == nil {
		return mm.Model{}, fmt.Errorf("数据库未初始化")
	}
	key := fissionImageDefaultKey
	var selected mm.ModelDefault
	err := global.GVA_DB.WithContext(ctx).Where("\"key\" = ?", key).First(&selected).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		key = mm.DefaultKeyImage
	} else if err != nil {
		return mm.Model{}, fmt.Errorf("读取主图裂变图片模型配置失败: %w", err)
	}
	m, err := mmService.Service.DefaultService.GetDefault(ctx, key)
	if err != nil {
		return m, fmt.Errorf("主图裂变图片模型不可用: %w", err)
	}
	return m, validateImageEditModel(m)
}

func isAnalysisModelName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(name, "claude-") || (strings.HasPrefix(name, "gpt-") && !strings.HasPrefix(name, "gpt-image"))
}

func validateAnalysisModel(m mm.Model) error {
	if m.ModelType != "llm" || !isAnalysisModelName(m.Name) || m.Vision == nil || !*m.Vision {
		return fmt.Errorf("主图分析必须使用具备视觉能力的 Claude 或 GPT 模型")
	}
	if m.Status == nil || !*m.Status || m.Provider.Status == nil || !*m.Provider.Status || m.Provider.DeletedAt.Valid {
		return fmt.Errorf("所选分析模型或服务商已停用，请新建任务选择可用模型")
	}
	if strings.TrimSpace(m.Provider.BaseUrl) == "" || strings.TrimSpace(m.Provider.ApiKey) == "" {
		return fmt.Errorf("分析模型服务商地址或密钥未配置")
	}
	return nil
}

func listAnalysisModels(ctx context.Context) ([]response.AnalysisModelOption, error) {
	result := make([]response.AnalysisModelOption, 0)
	if global.GVA_DB == nil {
		return result, fmt.Errorf("数据库未初始化")
	}
	candidates, err := mmService.Service.ModelService.GetAllModels(ctx, mmRequest.AllModelSearch{ModelType: "llm"})
	if err != nil {
		return result, fmt.Errorf("读取分析模型列表失败: %w", err)
	}
	for _, candidate := range candidates {
		if !isAnalysisModelName(candidate.Name) || candidate.Vision == nil || !*candidate.Vision {
			continue
		}
		m, err := mmService.Service.ModelService.GetModel(ctx, candidate.ID)
		if err != nil {
			return result, fmt.Errorf("读取分析模型失败: %w", err)
		}
		if validateAnalysisModel(m) != nil {
			continue
		}
		result = append(result, response.AnalysisModelOption{ID: m.ID, Name: m.Name, DisplayName: modelDisplayName(m)})
	}
	return result, nil
}

// A saved selection never silently falls back, including after configuration changes.
func resolveAnalysisModel(ctx context.Context, id uint) (mm.Model, error) {
	if global.GVA_DB == nil {
		return mm.Model{}, fmt.Errorf("数据库未初始化")
	}
	if id != 0 {
		m, err := mmService.Service.ModelService.GetModel(ctx, id)
		if err != nil {
			return m, fmt.Errorf("所选分析模型不可用，请新建任务重新选择: %w", err)
		}
		return m, validateAnalysisModel(m)
	}
	var selected mm.ModelDefault
	err := global.GVA_DB.WithContext(ctx).Where("\"key\" = ?", fissionAnalysisDefaultKey).First(&selected).Error
	if err == nil {
		m, err := mmService.Service.DefaultService.GetDefault(ctx, fissionAnalysisDefaultKey)
		if err != nil {
			return m, fmt.Errorf("主图裂变默认分析模型不可用: %w", err)
		}
		return m, validateAnalysisModel(m)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return mm.Model{}, fmt.Errorf("读取主图裂变分析模型配置失败: %w", err)
	}
	candidates, err := listAnalysisModels(ctx)
	if err != nil {
		return mm.Model{}, err
	}
	if len(candidates) == 0 {
		return mm.Model{}, fmt.Errorf("请在模型管理中启用具备视觉能力的 Claude 或 GPT 模型并配置服务商")
	}
	configured, defaultErr := mmService.Service.DefaultService.GetDefaultVision(ctx)
	if defaultErr == nil {
		for _, candidate := range candidates {
			if candidate.ID == configured.ID {
				return configured, nil
			}
		}
	} else if global.GVA_LOG != nil {
		global.GVA_LOG.Warn("主图裂变无法采用全站默认视觉模型，使用已验证的候选模型", zap.Error(defaultErr), zap.Uint("recommendedModelId", candidates[0].ID))
	}
	return resolveAnalysisModel(ctx, candidates[0].ID)
}

func analysisModelID(id *uint) uint {
	if id == nil {
		return 0
	}
	return *id
}
