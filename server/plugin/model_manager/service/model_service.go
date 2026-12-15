package service

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ModelService struct{}

// CreateModel 创建模型
func (s *ModelService) CreateModel(ctx context.Context, m *model.Model) error {
	// 检查服务商是否存在
	var provider model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).First(&provider, m.ProviderId).Error; err != nil {
		return errors.New("服务商不存在")
	}
	if err := validateModelWrite(provider.Type, m.ModelType); err != nil {
		return err
	}

	// 检查同一服务商下模型名称是否重复
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Model{}).
		Where("provider_id = ? AND name = ?", m.ProviderId, m.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该服务商下已存在同名模型")
	}

	// 如果没有设置展示名称，使用模型名称
	if m.DisplayName == "" {
		m.DisplayName = m.Name
	}

	return saveWithChatDefaults(ctx, &provider, func(tx *gorm.DB) error {
		return tx.Create(m).Error
	})
}

// UpdateModel 更新模型
func (s *ModelService) UpdateModel(ctx context.Context, m *model.Model) error {
	// 检查服务商是否存在
	var provider model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).First(&provider, m.ProviderId).Error; err != nil {
		return errors.New("服务商不存在")
	}
	// 停用既有模型不受限制，其余保存都要符合中转站规则。
	if m.Status == nil || *m.Status {
		if err := validateModelWrite(provider.Type, m.ModelType); err != nil {
			return err
		}
	}

	// 检查同一服务商下模型名称是否与其他记录重复
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Model{}).
		Where("provider_id = ? AND name = ? AND id != ?", m.ProviderId, m.Name, m.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该服务商下已存在同名模型")
	}

	// 如果没有设置展示名称，使用模型名称
	if m.DisplayName == "" {
		m.DisplayName = m.Name
	}

	return saveWithChatDefaults(ctx, &provider, func(tx *gorm.DB) error {
		return tx.Model(&model.Model{}).
			Where("id = ?", m.ID).
			Updates(map[string]interface{}{
				"provider_id":   m.ProviderId,
				"name":          m.Name,
				"display_name":  m.DisplayName,
				"model_type":    m.ModelType,
				"status":        m.Status,
				"group_name":    m.GroupName,
				"vision":        m.Vision,
				"web_search":    m.WebSearch,
				"function_call": m.FunctionCall,
				"reasoning":     m.Reasoning,
				"modalities":    m.Modalities,
				"input_price":   m.InputPrice,
				"output_price":  m.OutputPrice,
				"hour_price":    m.HourPrice,
				"image_price":   m.ImagePrice,
				"second_price":  m.SecondPrice,
				"page_price":    m.PagePrice,
			}).Error
	})
}

// SetTypeStatus 按服务商+模型类型批量启停该服务商在该模态下的所有模型。
// 模态相互独立：关闭「图片」不会动到该服务商的「文本/视频」等其它模态模型。
// 启用时顺带把服务商本身设为启用，避免全局 p.status 门挡住刚开启的模型。
func (s *ModelService) SetTypeStatus(ctx context.Context, providerId uint, modelType string, status bool) error {
	if providerId == 0 || modelType == "" {
		return errors.New("参数缺失")
	}
	if status {
		var providerType string
		if err := global.GVA_DB.WithContext(ctx).Model(&model.ModelProvider{}).
			Where("id = ?", providerId).Pluck("type", &providerType).Error; err != nil {
			return errors.New("服务商不存在")
		}
		if err := validateModelWrite(providerType, modelType); err != nil {
			return err
		}
	}
	tx := global.GVA_DB.WithContext(ctx).Begin()
	if err := tx.Model(&model.Model{}).
		Where("provider_id = ? AND model_type = ?", providerId, modelType).
		Update("status", status).Error; err != nil {
		tx.Rollback()
		return err
	}
	// 启用某模态时，确保服务商整体为启用态（否则 GetAllModels 的 p.status 门会把它过滤掉）
	if status {
		if err := tx.Model(&model.ModelProvider{}).
			Where("id = ?", providerId).
			Update("status", true).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	if status && modelType == model.DefaultKeyLLM {
		if err := setInitialChatDefaults(tx, providerId); err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

// 单独通过 API 保存模型或服务商时，两者可能按任一顺序启用。
// 将预置网关的配置写入与默认项补齐放在同一事务中，其他服务商沿用原有写入路径。
func saveWithChatDefaults(ctx context.Context, provider *model.ModelProvider, save func(*gorm.DB) error) error {
	db := global.GVA_DB.WithContext(ctx)
	if provider.Type != model.ProviderTypeMuskLoveAI.String() || provider.Status == nil || !*provider.Status {
		return save(db)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := save(tx); err != nil {
			return err
		}
		return setInitialChatDefaults(tx, provider.ID)
	})
}

// 只补齐已启用且已配置密钥的预置服务商的空缺项，保留管理员保存的选择。
func setInitialChatDefaults(tx *gorm.DB, providerID uint) error {
	var selected model.Model
	res := tx.Model(&model.Model{}).Select("mm_model.id").
		Joins("JOIN mm_provider p ON p.id = mm_model.provider_id").
		Where("p.id = ? AND p.type = ? AND p.is_system = ? AND p.deleted_at IS NULL", providerID, model.ProviderTypeMuskLoveAI.String(), true).
		Where("p.status = ? AND p.api_key <> ''", true).
		Where("mm_model.model_type = ? AND mm_model.status = ?", model.DefaultKeyLLM, true).
		Order("mm_model.id").Limit(1).Find(&selected)
	if res.Error != nil || res.RowsAffected == 0 {
		return res.Error
	}
	return tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoNothing: true}).
		Create(&[]model.ModelDefault{
			{Key: model.DefaultKeyLLM, ModelId: selected.ID},
			{Key: model.DefaultKeyFast, ModelId: selected.ID},
		}).Error
}

// DeleteModel 删除模型。被默认模型配置/智能体等引用时拒绝删除（见 checkModelsDeletable）。
func (s *ModelService) DeleteModel(ctx context.Context, id uint) error {
	if err := checkModelsDeletable(ctx, []uint{id}); err != nil {
		return err
	}

	return global.GVA_DB.WithContext(ctx).Delete(&model.Model{}, id).Error
}

// DeleteModelByIds 批量删除模型。任一模型被引用即整批拒绝，避免删一半。
func (s *ModelService) DeleteModelByIds(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}

	if err := checkModelsDeletable(ctx, ids); err != nil {
		return err
	}

	return global.GVA_DB.WithContext(ctx).Delete(&model.Model{}, ids).Error
}

// GetModel 根据ID获取模型详情
func (s *ModelService) GetModel(ctx context.Context, id uint) (m model.Model, err error) {
	err = global.GVA_DB.WithContext(ctx).
		Preload("Provider").
		Where("id = ?", id).
		First(&m).Error
	return
}

// GetModelList 获取某个服务商下的模型列表
func (s *ModelService) GetModelList(ctx context.Context, info request.ModelSearch) (list []response.ModelResponse, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.WithContext(ctx).Model(&model.Model{})

	// 条件筛选
	if info.ProviderId != 0 {
		db = db.Where("provider_id = ?", info.ProviderId)
	}
	if info.Name != "" {
		db = db.Where("name LIKE ? OR display_name LIKE ?", "%"+info.Name+"%", "%"+info.Name+"%")
	}
	if info.ModelType != "" {
		db = db.Where("model_type = ?", info.ModelType)
	}
	if info.Status != nil {
		db = db.Where("status = ?", *info.Status)
	}
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}

	// 计算总数
	if err = db.Count(&total).Error; err != nil {
		return
	}

	// 分页查询
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	var models []model.Model
	err = db.Preload("Provider").Order("created_at DESC").Find(&models).Error
	if err != nil {
		return
	}

	list = make([]response.ModelResponse, 0, len(models))
	for _, item := range models {
		list = append(list, BuildModelResponse(item, true))
	}

	return
}

// GetAllModels 获取所有启用的模型（用于前台选择）
func (s *ModelService) GetAllModels(ctx context.Context, info request.AllModelSearch) (list []response.AllModelResponse, err error) {
	db := global.GVA_DB.WithContext(ctx).
		Table("mm_model AS m").
		Select(`m.id, m.provider_id, p.name AS provider_name, p.type AS provider_type,
				m.name, m.display_name, m.model_type, p.base_url, m.modalities, m.vision, m.reasoning`).
		Joins("LEFT JOIN mm_provider AS p ON m.provider_id = p.id").
		// 仅返回可调用的模型：模型与服务商均启用，且服务商已配置网关地址(base_url)。
		// 否则会出现"已启用但无法调用"的模型(如未配 base_url 的服务商回退到 openai.com 超时)。
		// 注意：用 .Table() 原生查询时 GORM 不会自动加软删过滤，必须手动排除 deleted_at，
		// 否则已删除但 status 仍为 true 的模型/服务商会泄漏(如软删的 dall-e-3)。
		Where("m.status = ? AND p.status = ? AND p.base_url <> '' AND m.deleted_at IS NULL AND p.deleted_at IS NULL", true, true)

	// 对话、嵌入、图片和图片识别模型只列出经中转站接入的。
	db = db.Where("(m.model_type NOT IN ? OR p.type = ?)", model.RelayOnlyModelTypes(), model.ProviderTypeMuskLoveAI.String())

	if info.ModelType != "" {
		db = db.Where("m.model_type = ?", info.ModelType)
	}

	err = db.Order("p.name ASC, m.name ASC").Find(&list).Error
	if err != nil {
		return
	}

	for index := range list {
		reasoningEffortSupported := model.SupportsReasoningEffort(list[index].Name, list[index].Reasoning)
		thinkingTypeSupported := model.SupportsThinkingType(list[index].Name, list[index].Reasoning)
		claudeEffortSupported := model.SupportsClaudeEffort(list[index].Name, list[index].Reasoning)
		list[index].ReasoningEffortSupported = &reasoningEffortSupported
		list[index].ThinkingTypeSupported = &thinkingTypeSupported
		list[index].ClaudeEffortSupported = &claudeEffortSupported
	}

	return
}

// GetModelsByProviderId 根据服务商ID获取所有模型
func (s *ModelService) GetModelsByProviderId(ctx context.Context, providerId uint) (list []model.Model, err error) {
	err = global.GVA_DB.WithContext(ctx).
		Where("provider_id = ?", providerId).
		Order("created_at DESC").
		Find(&list).Error
	return
}

// validateModelWrite 保存或启用模型时的规则。测试二进制里只保留中转站类型校验，
// 正式运行时使用完整规则（封闭的模型类型集合 + 专用服务商各自的类型）。
func validateModelWrite(providerType, modelType string) error {
	if model.RelayReadsEnforced() {
		return model.ValidateModelPair(providerType, modelType)
	}
	return model.ValidateRelayModel(providerType, modelType)
}
