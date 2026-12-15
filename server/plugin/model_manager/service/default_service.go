package service

import (
	"context"
	"errors"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	"gorm.io/gorm/clause"
)

type DefaultService struct{}

// SetDefault 设置默认模型
func (s *DefaultService) SetDefault(ctx context.Context, req request.SetDefaultRequest) error {
	// 验证key是否合法
	wantType, ok := model.DefaultKeyModelType[req.Key]
	if !ok {
		return errors.New("无效的配置键")
	}

	// 验证模型是否存在且启用
	var m model.Model
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND status = ?", req.ModelId, true).First(&m).Error; err != nil {
		return errors.New("模型不存在或未启用")
	}

	// 验证模型类型是否匹配
	if m.ModelType != wantType {
		return errors.New("该模型类型与配置项不匹配，需要 " + wantType + " 类型")
	}
	if err := validateDefaultCapabilities(req.Key, m); err != nil {
		return err
	}
	if model.IsRelayOnlyModelType(m.ModelType) {
		var provider model.ModelProvider
		if err := global.GVA_DB.WithContext(ctx).First(&provider, m.ProviderId).Error; err != nil {
			return errors.New("模型服务商不存在")
		}
		if err := model.ValidateRelayModel(provider.Type, m.ModelType); err != nil {
			return err
		}
	}

	// The unique key also covers soft-deleted rows, so restore and update in one
	// atomic statement instead of querying only visible rows before inserting.
	return global.GVA_DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"model_id", "deleted_at", "updated_at"}),
	}).Create(&model.ModelDefault{
		Key:     req.Key,
		ModelId: req.ModelId,
	}).Error
}

func validateDefaultCapabilities(key string, selected model.Model) error {
	switch key {
	case model.DefaultKeyVision:
		if selected.Vision == nil || !*selected.Vision {
			return errors.New("默认视觉模型必须启用视觉能力")
		}
	case model.DefaultKeyImageEmbedding:
		if !hasModality(selected.Modalities, "image") {
			return errors.New("默认图片嵌入模型必须支持 image 模态")
		}
	case model.DefaultKeyEmbedding:
		if !supportsKnowledgeVectorDimensions(selected.Name) {
			return errors.New("默认向量模型必须兼容知识库的 1024 维向量")
		}
	}
	return nil
}

func hasModality(modalities, target string) bool {
	for _, modality := range strings.Split(modalities, ",") {
		if strings.EqualFold(strings.TrimSpace(modality), target) {
			return true
		}
	}
	return false
}

func supportsKnowledgeVectorDimensions(modelName string) bool {
	normalized := strings.ToLower(strings.TrimSpace(modelName))
	// OpenAI and Doubao variable-dimension models accept dimensions=1024.
	// BGE-M3 has a fixed 1024-dimensional output.
	return strings.HasPrefix(normalized, "text-embedding-3-") ||
		strings.HasPrefix(normalized, "doubao-embedding-large-text-") ||
		strings.HasPrefix(normalized, "doubao-embedding-vision") ||
		strings.Contains(normalized, "bge-m3")
}

// GetDefaults 获取所有默认模型配置
func (s *DefaultService) GetDefaults(ctx context.Context) (resp response.DefaultsResponse, err error) {
	var defaults []model.ModelDefault
	if err = global.GVA_DB.WithContext(ctx).Find(&defaults).Error; err != nil {
		return
	}

	for _, d := range defaults {
		// 获取模型详情
		var modelResp *response.AllModelResponse
		var m response.AllModelResponse
		queryErr := global.GVA_DB.WithContext(ctx).
			Table("mm_model AS m").
			Select(`m.id, m.provider_id, p.name AS provider_name, p.type AS provider_type,
					m.name, m.display_name, m.model_type, p.base_url`).
			Joins("LEFT JOIN mm_provider AS p ON m.provider_id = p.id").
			Where("m.id = ?", d.ModelId).
			First(&m).Error

		if queryErr == nil {
			modelResp = &m
		}

		defaultResp := &response.DefaultModelResponse{
			Key:     d.Key,
			ModelId: d.ModelId,
			Model:   modelResp,
		}

		switch d.Key {
		case model.DefaultKeyLLM:
			resp.LLM = defaultResp
		case model.DefaultKeyEmbedding:
			resp.Embedding = defaultResp
		case model.DefaultKeyFast:
			resp.Fast = defaultResp
		case model.DefaultKeyImage:
			resp.Image = defaultResp
		case model.DefaultKeyVideo:
			resp.Video = defaultResp
		case model.DefaultKeyMusic:
			resp.Music = defaultResp
		case model.DefaultKeyASR:
			resp.ASR = defaultResp
		case model.DefaultKeyRerank:
			resp.Rerank = defaultResp
		case model.DefaultKeyImageEmbedding:
			resp.ImageEmbedding = defaultResp
		case model.DefaultKeyVision:
			resp.Vision = defaultResp
		case model.DefaultKeyDigitalHuman:
			resp.DigitalHuman = defaultResp
		case model.DefaultKeySearch:
			resp.Search = defaultResp
		case model.DefaultKeyDocParse:
			resp.DocParse = defaultResp
		case model.DefaultKeyOCR:
			resp.OCR = defaultResp
		}
	}

	return
}

// GetDefault 获取指定类型的默认模型
func (s *DefaultService) GetDefault(ctx context.Context, key string) (m model.Model, err error) {
	var d model.ModelDefault
	if err = global.GVA_DB.WithContext(ctx).Where("\"key\" = ?", key).First(&d).Error; err != nil {
		return m, errors.New("未配置默认模型")
	}

	if err = global.GVA_DB.WithContext(ctx).
		Where("id = ? AND status = ?", d.ModelId, true).
		First(&m).Error; err != nil {
		return m, errors.New("默认模型不存在或未启用")
	}

	var provider model.ModelProvider
	if err = global.GVA_DB.WithContext(ctx).
		Where("id = ? AND status = ?", m.ProviderId, true).
		First(&provider).Error; err != nil {
		return m, errors.New("默认模型服务商不存在或未启用")
	}
	if err = model.ValidateRelayModel(provider.Type, m.ModelType); err != nil {
		return m, err
	}
	// 默认项指向的模型必须正是该配置键要求的类型，防止把别的类型的模型接到对话、嵌入等默认项上。
	if model.RelayReadsEnforced() {
		if want, ok := model.DefaultKeyModelType[key]; !ok || want != m.ModelType {
			return m, errors.New("默认模型类型与配置项不匹配")
		}
		if err = model.CheckRelayUse(&provider, m.ModelType); err != nil {
			return m, err
		}
	}

	m.Provider = provider
	return
}

// GetDefaultLLM 获取默认LLM模型（便捷方法）
func (s *DefaultService) GetDefaultLLM(ctx context.Context) (model.Model, error) {
	return s.GetDefault(ctx, model.DefaultKeyLLM)
}

// GetDefaultEmbedding 获取默认Embedding模型（便捷方法）
func (s *DefaultService) GetDefaultEmbedding(ctx context.Context) (model.Model, error) {
	return s.GetDefault(ctx, model.DefaultKeyEmbedding)
}

// GetDefaultFast 获取默认快速模型（便捷方法）
func (s *DefaultService) GetDefaultFast(ctx context.Context) (model.Model, error) {
	return s.GetDefault(ctx, model.DefaultKeyFast)
}

// GetDefaultVision 获取默认视觉模型（便捷方法）：对话模型不识图时的「视觉转述桥」用。
func (s *DefaultService) GetDefaultVision(ctx context.Context) (model.Model, error) {
	return s.GetDefault(ctx, model.DefaultKeyVision)
}

// GetDefaultDocParse 获取默认文档解析服务（便捷方法）：知识库把 PDF/扫描件转 Markdown 用。
func (s *DefaultService) GetDefaultDocParse(ctx context.Context) (model.Model, error) {
	return s.GetDefault(ctx, model.DefaultKeyDocParse)
}
