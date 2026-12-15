package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model/request"
	"gorm.io/gorm"
)

// WorkspaceRoleTaskService 岗位工作模板 CRUD（仅管理员）。
type WorkspaceRoleTaskService struct{}

// GetWorkspaceRoleTaskList 按角色列模板；authorityID 为 0 时返回全部。
func (s *WorkspaceRoleTaskService) GetWorkspaceRoleTaskList(search request.WorkspaceRoleTaskSearch) ([]model.WorkspaceRoleTask, error) {
	list := make([]model.WorkspaceRoleTask, 0)
	db := global.GVA_DB.Model(&model.WorkspaceRoleTask{})
	if search.AuthorityID > 0 {
		db = db.Where("authority_id = ?", search.AuthorityID)
	}
	if err := db.Order("authority_id ASC, sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询岗位工作模板失败: %w", err)
	}
	return list, nil
}

// CreateWorkspaceRoleTask 新建模板。
func (s *WorkspaceRoleTaskService) CreateWorkspaceRoleTask(input request.WorkspaceRoleTaskInput, userID uint) (*model.WorkspaceRoleTask, error) {
	task, err := buildRoleTask(input)
	if err != nil {
		return nil, err
	}
	task.CreatedBy = userID
	task.UpdatedBy = userID
	if err := global.GVA_DB.Create(task).Error; err != nil {
		return nil, fmt.Errorf("创建岗位工作模板失败: %w", err)
	}
	return task, nil
}

// UpdateWorkspaceRoleTask 更新模板。
func (s *WorkspaceRoleTaskService) UpdateWorkspaceRoleTask(id uint, input request.WorkspaceRoleTaskInput, userID uint) (*model.WorkspaceRoleTask, error) {
	var existing model.WorkspaceRoleTask
	if err := global.GVA_DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("岗位工作模板不存在: id=%d", id)
		}
		return nil, fmt.Errorf("查询岗位工作模板失败: %w", err)
	}
	next, err := buildRoleTask(input)
	if err != nil {
		return nil, err
	}
	next.ID = existing.ID
	next.CreatedAt = existing.CreatedAt
	next.CreatedBy = existing.CreatedBy
	next.UpdatedBy = userID
	// Select 全字段保存，保证 Enabled=false / 指针置空能写进去
	if err := global.GVA_DB.Model(&existing).Select("*").Omit("created_at", "created_by", "deleted_at").Updates(next).Error; err != nil {
		return nil, fmt.Errorf("更新岗位工作模板失败: %w", err)
	}
	return next, nil
}

// DeleteWorkspaceRoleTask 删除模板（软删除）。
func (s *WorkspaceRoleTaskService) DeleteWorkspaceRoleTask(id uint) error {
	result := global.GVA_DB.Delete(&model.WorkspaceRoleTask{}, id)
	if result.Error != nil {
		return fmt.Errorf("删除岗位工作模板失败: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("岗位工作模板不存在: id=%d", id)
	}
	return nil
}

// buildRoleTask 把输入转成模型，并校验「载体类型 ↔ 引用」成对出现。
func buildRoleTask(input request.WorkspaceRoleTaskInput) (*model.WorkspaceRoleTask, error) {
	task := &model.WorkspaceRoleTask{
		AuthorityID:    input.AuthorityID,
		Title:          strings.TrimSpace(input.Title),
		Description:    strings.TrimSpace(input.Description),
		CapabilityType: input.CapabilityType,
		SortOrder:      input.SortOrder,
		Enabled:        true,
	}
	if input.Enabled != nil {
		task.Enabled = *input.Enabled
	}
	if task.Title == "" {
		return nil, errors.New("事项标题不能为空")
	}

	switch input.CapabilityType {
	case model.CapabilityTypeAgent:
		raw := strings.TrimSpace(input.AgentUUID)
		if raw == "" {
			return nil, errors.New("智能体类事项必须绑定智能体")
		}
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("智能体 UUID 格式不正确: %w", err)
		}
		task.AgentUUID = &parsed
	case model.CapabilityTypeSkill:
		if input.SkillID == nil || *input.SkillID == 0 {
			return nil, errors.New("Skill 类事项必须绑定 Skill")
		}
		task.SkillID = input.SkillID
	case model.CapabilityTypeTool:
		task.MenuName = strings.TrimSpace(input.MenuName)
		if task.MenuName == "" {
			return nil, errors.New("页面工具类事项必须指定菜单名")
		}
	case model.CapabilityTypeScheduled:
		task.TaskKeyword = strings.TrimSpace(input.TaskKeyword)
		if task.TaskKeyword == "" {
			return nil, errors.New("定时任务类事项必须填写任务名称关键词")
		}
	default:
		return nil, fmt.Errorf("不支持的载体类型: %s", input.CapabilityType)
	}
	return task, nil
}
