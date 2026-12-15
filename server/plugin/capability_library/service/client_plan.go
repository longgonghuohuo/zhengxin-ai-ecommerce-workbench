package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/capability_library/model/request"
	"gorm.io/gorm"
)

type ClientPlanService struct{}

func (s *ClientPlanService) CreateClientPlan(req request.CreateClientPlanRequest, userID uint) (*model.ClientPlan, error) {
	matchContext, err := normalizePlanMatchContext(req.MatchContext)
	if err != nil {
		return nil, err
	}
	plan := &model.ClientPlan{
		PlanUUID: uuid.New(), CreatedBy: userID, UpdatedBy: userID,
		CustomerName: strings.TrimSpace(req.CustomerName), CustomerContext: strings.TrimSpace(req.CustomerContext),
		Diagnosis: strings.TrimSpace(req.Diagnosis), MatchContext: matchContext, Status: normalizePlanStatus(req.Status),
	}
	if plan.CustomerName == "" {
		return nil, fmt.Errorf("客户或项目名称不能为空")
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(plan).Error; err != nil {
			return fmt.Errorf("创建客户方案失败: %w", err)
		}
		items, err := buildPlanItems(tx, plan.ID, req.Items, nil)
		if err != nil {
			return err
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("保存客户方案项失败: %w", err)
			}
		}
		plan.Items = items
		return nil
	}); err != nil {
		return nil, err
	}
	ensurePlanSlices(plan)
	return plan, nil
}

func (s *ClientPlanService) UpdateClientPlan(req request.UpdateClientPlanRequest, userID uint) (*model.ClientPlan, error) {
	matchContext, err := normalizePlanMatchContext(req.MatchContext)
	if err != nil {
		return nil, err
	}
	var plan model.ClientPlan
	if err := global.GVA_DB.First(&plan, req.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("客户方案不存在")
		}
		return nil, fmt.Errorf("查询客户方案失败: %w", err)
	}
	name := strings.TrimSpace(req.CustomerName)
	if name == "" {
		return nil, fmt.Errorf("客户或项目名称不能为空")
	}
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		existingItems := make([]model.ClientPlanItem, 0)
		if err := tx.Where("plan_id = ?", plan.ID).Find(&existingItems).Error; err != nil {
			return fmt.Errorf("查询原客户方案项失败: %w", err)
		}
		existingByAssetID := make(map[uint]model.ClientPlanItem, len(existingItems))
		for _, item := range existingItems {
			if item.AssetID != nil {
				existingByAssetID[*item.AssetID] = item
			}
		}
		encodedMatchContext, err := json.Marshal(matchContext)
		if err != nil {
			return fmt.Errorf("编码客户方案诊断快照失败: %w", err)
		}
		updates := map[string]any{
			"customer_name": name, "customer_context": strings.TrimSpace(req.CustomerContext),
			"diagnosis": strings.TrimSpace(req.Diagnosis), "match_context": string(encodedMatchContext),
			"status": normalizePlanStatus(req.Status), "updated_by": userID,
		}
		if err := tx.Model(&plan).Updates(updates).Error; err != nil {
			return fmt.Errorf("更新客户方案失败: %w", err)
		}
		if err := tx.Where("plan_id = ?", plan.ID).Delete(&model.ClientPlanItem{}).Error; err != nil {
			return fmt.Errorf("清理旧客户方案项失败: %w", err)
		}
		items, err := buildPlanItems(tx, plan.ID, req.Items, existingByAssetID)
		if err != nil {
			return err
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return fmt.Errorf("保存客户方案项失败: %w", err)
			}
		}
		plan.CustomerName = name
		plan.CustomerContext = strings.TrimSpace(req.CustomerContext)
		plan.Diagnosis = strings.TrimSpace(req.Diagnosis)
		plan.MatchContext = matchContext
		plan.Status = normalizePlanStatus(req.Status)
		plan.UpdatedBy = userID
		plan.Items = items
		return nil
	})
	if err != nil {
		return nil, err
	}
	ensurePlanSlices(&plan)
	return &plan, nil
}

func (s *ClientPlanService) DeleteClientPlan(id uint) error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var plan model.ClientPlan
		if err := tx.First(&plan, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("客户方案不存在")
			}
			return fmt.Errorf("查询客户方案失败: %w", err)
		}
		if err := tx.Where("plan_id = ?", id).Delete(&model.ClientPlanItem{}).Error; err != nil {
			return fmt.Errorf("删除客户方案项失败: %w", err)
		}
		if err := tx.Delete(&plan).Error; err != nil {
			return fmt.Errorf("删除客户方案失败: %w", err)
		}
		return nil
	})
}

func (s *ClientPlanService) FindClientPlan(id uint) (*model.ClientPlan, error) {
	var plan model.ClientPlan
	if err := global.GVA_DB.Preload("Items", func(db *gorm.DB) *gorm.DB { return db.Order("sort_order ASC, id ASC") }).First(&plan, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("客户方案不存在")
		}
		return nil, fmt.Errorf("查询客户方案失败: %w", err)
	}
	ensurePlanSlices(&plan)
	return &plan, nil
}

func (s *ClientPlanService) GetClientPlanList(search request.ClientPlanSearch) ([]model.ClientPlan, int64, error) {
	db := global.GVA_DB.Model(&model.ClientPlan{})
	if keyword := strings.TrimSpace(search.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		db = db.Where("customer_name ILIKE ? OR customer_context ILIKE ? OR diagnosis ILIKE ?", pattern, pattern, pattern)
	}
	if status := strings.TrimSpace(search.Status); status != "" {
		db = db.Where("status = ?", status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计客户方案失败: %w", err)
	}
	list := make([]model.ClientPlan, 0)
	if err := db.Preload("Items", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order ASC, id ASC") }).Order("updated_at DESC").Scopes(search.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询客户方案列表失败: %w", err)
	}
	for index := range list {
		ensurePlanSlices(&list[index])
	}
	return list, total, nil
}

func buildPlanItems(tx *gorm.DB, planID uint, inputs []request.ClientPlanItemInput, existingByAssetID map[uint]model.ClientPlanItem) ([]model.ClientPlanItem, error) {
	if len(inputs) == 0 {
		return make([]model.ClientPlanItem, 0), nil
	}
	ids := make([]uint, 0, len(inputs))
	seen := make(map[uint]struct{}, len(inputs))
	for index, input := range inputs {
		if input.AssetID == 0 {
			return nil, fmt.Errorf("第 %d 个方案项缺少能力资产", index+1)
		}
		if _, exists := seen[input.AssetID]; exists {
			return nil, fmt.Errorf("第 %d 个方案项能力资产重复", index+1)
		}
		seen[input.AssetID] = struct{}{}
		ids = append(ids, input.AssetID)
	}
	assets := make([]model.CapabilityAsset, 0, len(ids))
	if err := tx.Where("id IN ? AND status = ?", ids, 1).Find(&assets).Error; err != nil {
		return nil, fmt.Errorf("查询方案能力资产失败: %w", err)
	}
	assetByID := make(map[uint]model.CapabilityAsset, len(assets))
	for _, asset := range assets {
		assetByID[asset.ID] = asset
	}
	items := make([]model.ClientPlanItem, 0, len(inputs))
	for index, input := range inputs {
		asset, exists := assetByID[input.AssetID]
		if !exists {
			snapshot, snapshotExists := existingByAssetID[input.AssetID]
			if !snapshotExists {
				return nil, fmt.Errorf("第 %d 个方案项对应的能力资产不存在或已停用", index+1)
			}
			item := buildPlanItemFromSnapshot(snapshot, input)
			item.PlanID = planID
			items = append(items, item)
			continue
		}
		item := buildPlanItem(asset, input)
		item.PlanID = planID
		items = append(items, item)
	}
	return items, nil
}

func normalizePlanStatus(value string) string {
	if strings.TrimSpace(value) == model.ClientPlanStatusReady {
		return model.ClientPlanStatusReady
	}
	return model.ClientPlanStatusDraft
}

func normalizePlanMatchContext(value model.ClientPlanMatchContext) (model.ClientPlanMatchContext, error) {
	value.CustomerProfiles = normalizeStringList(value.CustomerProfiles)
	value.Platforms = normalizeStringList(value.Platforms)
	value.BusinessModules = normalizeStringList(value.BusinessModules)
	value.Scenes = normalizeStringList(value.Scenes)
	value.PrimaryCategories = normalizeStringList(value.PrimaryCategories)
	value.SecondaryCategories = normalizeStringList(value.SecondaryCategories)
	value.Products = normalizeStringList(value.Products)
	value.PrimaryScene = strings.TrimSpace(value.PrimaryScene)
	value.Owner = strings.TrimSpace(value.Owner)
	value.SuccessMetric = strings.TrimSpace(value.SuccessMetric)
	value.AvailableMaterials = strings.TrimSpace(value.AvailableMaterials)
	value.CurrentStage = strings.TrimSpace(value.CurrentStage)
	if value.CurrentStage == "" {
		value.CurrentStage = "pilot"
	}
	if value.CurrentStage != "diagnosis" && value.CurrentStage != "pilot" && value.CurrentStage != "iteration" {
		return model.ClientPlanMatchContext{}, fmt.Errorf("当前阶段必须是 diagnosis、pilot 或 iteration")
	}
	if value.PrimaryScene == "" && len(value.Scenes) > 0 {
		value.PrimaryScene = value.Scenes[0]
	}
	if value.PrimaryScene != "" && !containsExactString(value.Scenes, value.PrimaryScene) {
		return model.ClientPlanMatchContext{}, fmt.Errorf("S级首战场景必须来自已选细分场景")
	}
	return value, nil
}

func containsExactString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func ensurePlanSlices(plan *model.ClientPlan) {
	plan.MatchContext.CustomerProfiles = normalizeStringList(plan.MatchContext.CustomerProfiles)
	plan.MatchContext.Platforms = normalizeStringList(plan.MatchContext.Platforms)
	plan.MatchContext.BusinessModules = normalizeStringList(plan.MatchContext.BusinessModules)
	plan.MatchContext.Scenes = normalizeStringList(plan.MatchContext.Scenes)
	plan.MatchContext.PrimaryCategories = normalizeStringList(plan.MatchContext.PrimaryCategories)
	plan.MatchContext.SecondaryCategories = normalizeStringList(plan.MatchContext.SecondaryCategories)
	plan.MatchContext.Products = normalizeStringList(plan.MatchContext.Products)
	if plan.Items == nil {
		plan.Items = make([]model.ClientPlanItem, 0)
	}
	for index := range plan.Items {
		if plan.Items[index].Tags == nil {
			plan.Items[index].Tags = make([]string, 0)
		}
		if plan.Items[index].Files == nil {
			plan.Items[index].Files = make([]model.CapabilityFile, 0)
		}
	}
}
