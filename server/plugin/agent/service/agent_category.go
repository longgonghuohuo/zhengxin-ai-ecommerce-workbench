package service

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	"gorm.io/gorm"
)

var agentCategoryKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)

var validAgentCategoryTones = map[string]struct{}{
	model.AgentCategoryToneBlue:  {},
	model.AgentCategoryToneCyan:  {},
	model.AgentCategoryToneGreen: {},
	model.AgentCategoryToneAmber: {},
	model.AgentCategoryToneRose:  {},
	model.AgentCategoryToneSlate: {},
}

type AgentCategoryService struct{}

func normalizeAgentCategoryInput(info request.CreateAgentCategory) (request.CreateAgentCategory, error) {
	info.Key = strings.ToLower(strings.TrimSpace(info.Key))
	info.Name = strings.TrimSpace(info.Name)
	info.Description = strings.TrimSpace(info.Description)
	info.Icon = strings.TrimSpace(info.Icon)
	info.Tone = strings.ToLower(strings.TrimSpace(info.Tone))
	if info.Tone == "" {
		info.Tone = model.AgentCategoryToneSlate
	}
	if !agentCategoryKeyPattern.MatchString(info.Key) {
		return info, errors.New("分类标识需以小写字母开头，且只能包含小写字母、数字和连字符")
	}
	if info.Name == "" {
		return info, errors.New("分类名称不能为空")
	}
	if len([]rune(info.Name)) > 64 {
		return info, errors.New("分类名称不能超过64个字符")
	}
	if len([]rune(info.Description)) > 240 {
		return info, errors.New("分类说明不能超过240个字符")
	}
	if _, ok := validAgentCategoryTones[info.Tone]; !ok {
		return info, errors.New("分类色调不受支持")
	}
	if info.Status != 0 && info.Status != 1 {
		return info, errors.New("分类状态只能是0或1")
	}
	return info, nil
}

func (s *AgentCategoryService) GetAgentCategoryList(includeDisabled bool) ([]model.AgentCategory, error) {
	list := make([]model.AgentCategory, 0)
	db := global.GVA_DB.Model(&model.AgentCategory{})
	if !includeDisabled {
		db = db.Where("status = ?", 1)
	}
	if err := db.Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("获取智能体分类失败: %w", err)
	}
	return list, nil
}

func (s *AgentCategoryService) CreateAgentCategory(info request.CreateAgentCategory, userID uint) (*model.AgentCategory, error) {
	normalized, err := normalizeAgentCategoryInput(info)
	if err != nil {
		return nil, err
	}
	category := &model.AgentCategory{
		Key:         normalized.Key,
		Name:        normalized.Name,
		Description: normalized.Description,
		Icon:        normalized.Icon,
		Tone:        normalized.Tone,
		SortOrder:   normalized.SortOrder,
		Status:      normalized.Status,
		CreatedBy:   userID,
		UpdatedBy:   userID,
	}
	if err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(category).Error; err != nil {
			return err
		}
		// GORM 对带 default 标签的零值会采用数据库默认值，显式补写才能创建停用分类。
		if normalized.Status == 0 {
			if err := tx.Model(category).Update("status", 0).Error; err != nil {
				return err
			}
			category.Status = 0
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("创建智能体分类失败: %w", err)
	}
	return category, nil
}

func (s *AgentCategoryService) UpdateAgentCategory(info request.UpdateAgentCategory, userID uint) error {
	normalized, err := normalizeAgentCategoryInput(info.CreateAgentCategory)
	if err != nil {
		return err
	}
	var existing model.AgentCategory
	if err := global.GVA_DB.Select("id", "key").First(&existing, info.ID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("智能体分类不存在")
		}
		return fmt.Errorf("读取智能体分类失败: %w", err)
	}
	if existing.Key != normalized.Key {
		return errors.New("分类稳定标识创建后不可修改")
	}
	updates := map[string]any{
		"name": normalized.Name, "description": normalized.Description,
		"icon": normalized.Icon, "tone": normalized.Tone, "sort_order": normalized.SortOrder,
		"status": normalized.Status, "updated_by": userID,
	}
	result := global.GVA_DB.Model(&model.AgentCategory{}).Where("id = ?", info.ID).Updates(updates)
	if result.Error != nil {
		return fmt.Errorf("更新智能体分类失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("智能体分类不存在")
	}
	return nil
}

func (s *AgentCategoryService) DeleteAgentCategory(id uint) error {
	var count int64
	if err := global.GVA_DB.Model(&model.Agent{}).Where("category_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("检查分类占用失败: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("该分类下仍有%d个智能体，请先调整分类", count)
	}
	result := global.GVA_DB.Delete(&model.AgentCategory{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除智能体分类失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.New("智能体分类不存在")
	}
	return nil
}

func (s *AgentCategoryService) ReorderAgentCategories(ids []uint, userID uint) error {
	if len(ids) == 0 {
		return errors.New("分类顺序不能为空")
	}
	seen := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id == 0 {
			return errors.New("分类ID无效")
		}
		if _, ok := seen[id]; ok {
			return errors.New("分类顺序中存在重复ID")
		}
		seen[id] = struct{}{}
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var total int64
		if err := tx.Model(&model.AgentCategory{}).Count(&total).Error; err != nil {
			return fmt.Errorf("检查分类总数失败: %w", err)
		}
		if total != int64(len(ids)) {
			return errors.New("分类顺序必须包含全部分类")
		}
		var count int64
		if err := tx.Model(&model.AgentCategory{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
			return fmt.Errorf("检查分类顺序失败: %w", err)
		}
		if count != int64(len(ids)) {
			return errors.New("分类顺序中存在无效ID")
		}
		for index, id := range ids {
			if err := tx.Model(&model.AgentCategory{}).Where("id = ?", id).Updates(map[string]any{
				"sort_order": (index + 1) * 10,
				"updated_by": userID,
			}).Error; err != nil {
				return fmt.Errorf("更新分类顺序失败: %w", err)
			}
		}
		return nil
	})
}

func (s *AgentCategoryService) ValidateCategoryID(tx *gorm.DB, categoryID *uint) error {
	if categoryID == nil || *categoryID == 0 {
		return nil
	}
	var count int64
	if err := tx.Model(&model.AgentCategory{}).Where("id = ?", *categoryID).Count(&count).Error; err != nil {
		return fmt.Errorf("检查智能体分类失败: %w", err)
	}
	if count == 0 {
		return errors.New("智能体分类不存在")
	}
	return nil
}

// AssignAgentCategory 将一组 Agent 原子移动到同一一级分类。
func (s *AgentCategoryService) AssignAgentCategory(info request.AssignAgentCategory, userID uint) (int64, error) {
	if len(info.AgentUUIDs) == 0 {
		return 0, errors.New("至少选择一个智能体")
	}
	if len(info.AgentUUIDs) > 200 {
		return 0, errors.New("单次最多归类200个智能体")
	}

	agentUUIDs := make([]uuid.UUID, 0, len(info.AgentUUIDs))
	seen := make(map[uuid.UUID]struct{}, len(info.AgentUUIDs))
	for index, rawUUID := range info.AgentUUIDs {
		parsedUUID, err := agentuuid.Parse(rawUUID, fmt.Sprintf("agentUUIDs[%d]", index))
		if err != nil {
			return 0, err
		}
		if _, exists := seen[parsedUUID]; exists {
			continue
		}
		seen[parsedUUID] = struct{}{}
		agentUUIDs = append(agentUUIDs, parsedUUID)
	}

	var updated int64
	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if info.CategoryID > 0 {
			var categoryCount int64
			if err := tx.Model(&model.AgentCategory{}).
				Where("id = ? AND status = ?", info.CategoryID, 1).
				Count(&categoryCount).Error; err != nil {
				return fmt.Errorf("检查目标分类失败: %w", err)
			}
			if categoryCount == 0 {
				return errors.New("目标分类不存在或已停用")
			}
		}

		var existingCount int64
		if err := tx.Model(&model.Agent{}).Where("uuid IN ?", agentUUIDs).Count(&existingCount).Error; err != nil {
			return fmt.Errorf("检查智能体失败: %w", err)
		}
		if existingCount != int64(len(agentUUIDs)) {
			return fmt.Errorf("所选智能体中有%d个不存在", int64(len(agentUUIDs))-existingCount)
		}

		var categoryValue any
		if info.CategoryID > 0 {
			categoryValue = info.CategoryID
		}
		result := tx.Model(&model.Agent{}).
			Where("uuid IN ?", agentUUIDs).
			Updates(map[string]any{
				"category_id": categoryValue,
				"updated_by":  userID,
			})
		if result.Error != nil {
			return fmt.Errorf("更新智能体分类失败: %w", result.Error)
		}
		if result.RowsAffected != int64(len(agentUUIDs)) {
			return fmt.Errorf("更新智能体分类数量异常: 实际%d，期望%d", result.RowsAffected, len(agentUUIDs))
		}
		updated = result.RowsAffected
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("批量归类失败: %w", err)
	}
	return updated, nil
}
