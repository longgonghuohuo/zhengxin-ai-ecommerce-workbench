package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"gorm.io/gorm"
)

type ManagedAgentService struct{}

// ManagedAgentSnapshot contains no provider credentials or unrelated agent tools.
type ManagedAgentSnapshot struct {
	ID             uint
	UUID           string
	Name           string
	Description    string
	SystemPrompt   string
	ModelID        *uint
	RequiresVision bool
}

func managedSnapshot(a model.Agent) ManagedAgentSnapshot {
	name, description := "", ""
	if a.Name != nil {
		name = *a.Name
	}
	if a.Description != nil {
		description = *a.Description
	}
	prompt := ""
	if a.SystemPrompt != nil {
		prompt = *a.SystemPrompt
	}
	return ManagedAgentSnapshot{ID: a.ID, UUID: a.UUID.String(), Name: name, Description: description, SystemPrompt: prompt, ModelID: a.LlmID, RequiresVision: a.RequiresVision}
}
func (s *ManagedAgentService) Create(ctx context.Context, tx *gorm.DB, orgID, userID uint, name, description string, vision bool, modelID *uint) (ManagedAgentSnapshot, error) {
	if orgID == 0 || userID == 0 {
		return ManagedAgentSnapshot{}, errors.New("请先选择有效组织并登录")
	}
	blank, avatar, status := "", "bot", 1
	disabled := false
	a := model.Agent{UUID: uuid.New(), Name: &name, Description: &description, SystemPrompt: &blank,
		Avatar: &avatar, OpeningRemark: &description, InputGuide: &description, OrgID: &orgID, CreatedBy: userID,
		ManagedBy: "operations_analysis", RequiresVision: vision, LlmID: modelID, Status: &status,
		VisibilityScope: "organization", ShowInWorkbench: false, EnableSandbox: &disabled, EnableBrowser: &disabled}
	if err := tx.WithContext(ctx).Omit("ShowInWorkbench").Create(&a).Error; err != nil {
		return ManagedAgentSnapshot{}, fmt.Errorf("创建分析员失败: %w", err)
	}
	if err := tx.Model(&a).Update("show_in_workbench", false).Error; err != nil {
		return ManagedAgentSnapshot{}, err
	}
	return managedSnapshot(a), nil
}
func (s *ManagedAgentService) Get(ctx context.Context, db *gorm.DB, orgID, id uint) (ManagedAgentSnapshot, error) {
	var a model.Agent
	err := db.WithContext(ctx).Where("id = ? AND org_id = ? AND managed_by = ?", id, orgID, "operations_analysis").First(&a).Error
	if err != nil {
		return ManagedAgentSnapshot{}, fmt.Errorf("读取分析员失败: %w", err)
	}
	return managedSnapshot(a), nil
}
func (s *ManagedAgentService) Update(ctx context.Context, tx *gorm.DB, orgID, userID, id uint, prompt string, modelID *uint) error {
	result := tx.WithContext(ctx).Model(&model.Agent{}).Where("id = ? AND org_id = ? AND managed_by = ?", id, orgID, "operations_analysis").Updates(map[string]any{"system_prompt": prompt, "llm_id": modelID, "updated_by": userID})
	if result.Error != nil {
		return fmt.Errorf("保存分析员指令失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return errors.New("分析员不存在或无操作权限")
	}
	return nil
}

// Detach removes a managed agent from its active project while preserving the
// agent and all historical sessions for audit and possible administrative recovery.
func (s *ManagedAgentService) Detach(ctx context.Context, tx *gorm.DB, orgID, userID, projectID, id uint) error {
	result := tx.WithContext(ctx).Model(&model.Agent{}).
		Where("id = ? AND org_id = ? AND managed_by = ? AND managed_project_id = ?", id, orgID, "operations_analysis", projectID).
		Updates(map[string]any{"managed_project_id": nil, "managed_role": "removed", "updated_by": userID})
	if result.Error != nil {
		return fmt.Errorf("移除分析员项目绑定失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return errors.New("分析员不属于当前项目")
	}
	return nil
}

// ValidateChat rejects incomplete managed agents before SSE/session creation.
// Ordinary agents retain their existing behavior; the effective model is checked
// again after runtime overrides inside the shared chat pipeline.
func (s *ManagedAgentService) ValidateChat(ctx context.Context, orgID uint, agentUUID string, overrideID *uint) error {
	var a model.Agent
	if err := global.GVA_DB.WithContext(ctx).Where("uuid = ?", agentUUID).First(&a).Error; err != nil {
		return fmt.Errorf("读取分析员失败: %w", err)
	}
	if a.ManagedBy != "operations_analysis" {
		return nil
	}
	if a.ManagedRole == "removed" {
		return errors.New("该成员已从项目移除")
	}
	id := uint(0)
	if a.LlmID != nil {
		id = *a.LlmID
	}
	if overrideID != nil && *overrideID > 0 {
		id = *overrideID
	}
	return agent_builder.ValidateManagedRuntime(ctx, agentUUID, id, orgID)
}

// RejectExternalUse keeps project-managed personas out of standalone/public API channels.
func (s *ManagedAgentService) RejectExternalUse(ctx context.Context, agentUUID string) error {
	var a model.Agent
	if err := global.GVA_DB.WithContext(ctx).Select("managed_by").Where("uuid = ?", agentUUID).First(&a).Error; err != nil {
		return err
	}
	if a.ManagedBy == "operations_analysis" {
		return errors.New("运营分析成员仅支持所属项目内对话")
	}
	return nil
}
