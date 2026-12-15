package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	"gorm.io/gorm"
)

type ManagedProjectService struct{}
type ManagedProjectSnapshot struct {
	ID          uint      `json:"ID"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      int       `json:"status"`
	IsDefault   bool      `json:"isDefault"`
	CreatedAt   time.Time `json:"createdAt"`
}
type ManagedConversation struct {
	SessionID string `json:"sessionID"`
	Title     string `json:"title"`
}

func projectSnapshot(p model.Project) ManagedProjectSnapshot {
	d := ""
	if p.Description != nil {
		d = *p.Description
	}
	status := 1
	if p.Status != nil {
		status = *p.Status
	}
	return ManagedProjectSnapshot{ID: p.ID, Name: p.Name, Description: d, Status: status, CreatedAt: p.CreatedAt}
}
func (s *ManagedProjectService) Get(ctx context.Context, db *gorm.DB, orgID, projectID uint) (ManagedProjectSnapshot, error) {
	var p model.Project
	if orgID == 0 || projectID == 0 {
		return ManagedProjectSnapshot{}, errors.New("请选择有效项目")
	}
	err := db.WithContext(ctx).Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").First(&p).Error
	if err != nil {
		return ManagedProjectSnapshot{}, fmt.Errorf("项目不存在或无权访问: %w", err)
	}
	return projectSnapshot(p), nil
}
func (s *ManagedProjectService) List(ctx context.Context, orgID uint) ([]ManagedProjectSnapshot, error) {
	result := make([]ManagedProjectSnapshot, 0)
	if orgID == 0 {
		return result, errors.New("请选择组织")
	}
	rows := make([]model.Project, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("org_id = ? AND managed_by = ?", orgID, "operations_analysis").Order("created_at DESC").Find(&rows).Error; err != nil {
		return result, err
	}
	for _, p := range rows {
		result = append(result, projectSnapshot(p))
	}
	return result, nil
}
func (s *ManagedProjectService) Create(ctx context.Context, tx *gorm.DB, orgID, userID uint, name, description string) (ManagedProjectSnapshot, error) {
	name = strings.TrimSpace(name)
	if orgID == 0 || userID == 0 || name == "" || len([]rune(name)) > 100 || len([]rune(description)) > 2000 {
		return ManagedProjectSnapshot{}, errors.New("项目名称不能为空且最多100字，说明最多2000字")
	}
	status := 1
	blank := ""
	p := model.Project{UUID: uuid.NewString(), Name: name, Description: &description, OrgID: &orgID, CreatedBy: userID, Status: &status, VisibilityScope: "organization", ManagedBy: "operations_analysis", LeaderSystemPrompt: &blank, MemberAgentUUIDs: make([]string, 0)}
	if err := tx.WithContext(ctx).Create(&p).Error; err != nil {
		return ManagedProjectSnapshot{}, err
	}
	return projectSnapshot(p), nil
}
func (s *ManagedProjectService) Update(ctx context.Context, orgID, userID, projectID uint, name, description string, status int) error {
	if userID == 0 || strings.TrimSpace(name) == "" || len([]rune(name)) > 100 || len([]rune(description)) > 2000 || (status != 1 && status != 2) {
		return errors.New("项目参数无效")
	}
	if _, err := s.Get(ctx, global.GVA_DB, orgID, projectID); err != nil {
		return err
	}
	r := global.GVA_DB.WithContext(ctx).Model(&model.Project{}).Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").Updates(map[string]any{"name": strings.TrimSpace(name), "description": description, "status": status, "updated_by": userID})
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return errors.New("项目不存在")
	}
	return nil
}
func (s *ManagedProjectService) BindAgent(ctx context.Context, tx *gorm.DB, orgID, projectID, agentID uint, role string) error {
	r := tx.WithContext(ctx).Model(&model.Agent{}).Where("id = ? AND org_id = ? AND managed_by = ?", agentID, orgID, "operations_analysis").Updates(map[string]any{"managed_project_id": projectID, "managed_role": role})
	if r.Error != nil {
		return r.Error
	}
	if r.RowsAffected != 1 {
		return errors.New("成员关联失败")
	}
	var a model.Agent
	if err := tx.WithContext(ctx).Select("uuid").First(&a, agentID).Error; err != nil {
		return err
	}
	mode := "member"
	if role == "leader" {
		mode = "leader"
	}
	// Adopt existing private histories without changing their tenant or owner.
	if err := tx.WithContext(ctx).Model(&model.AgentSession{}).Where("agent_uuid = ? AND org_id = ? AND project_id IS NULL", a.UUID, orgID).Updates(map[string]any{"project_id": projectID, "project_chat_mode": mode}).Error; err != nil {
		return err
	}
	return nil
}
func (s *ManagedProjectService) SetTeam(ctx context.Context, tx *gorm.DB, orgID, projectID uint, members []string, leaderModelID *uint) error {
	p := model.Project{MemberAgentUUIDs: members, LeaderLLMID: leaderModelID}
	return tx.WithContext(ctx).Model(&model.Project{}).Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").Select("MemberAgentUUIDs", "LeaderLLMID").Updates(&p).Error
}
func (s *ManagedProjectService) SetTeamVersion(ctx context.Context, tx *gorm.DB, orgID, projectID uint, version int) error {
	result := tx.WithContext(ctx).Model(&model.Project{}).
		Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").
		Update("managed_team_version", version)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 1 {
		return errors.New("项目不存在或无权更新成员版本")
	}
	return nil
}
func (s *ManagedProjectService) SetLeader(ctx context.Context, tx *gorm.DB, orgID, projectID uint, prompt string, modelID *uint) error {
	return tx.WithContext(ctx).Model(&model.Project{}).Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").Updates(map[string]any{"leader_system_prompt": prompt, "leader_llm_id": modelID}).Error
}
func (s *ManagedProjectService) CreateConversation(ctx context.Context, orgID, tenantID, userID, projectID uint, agentUUID string) (string, error) {
	p, err := s.Get(ctx, global.GVA_DB, orgID, projectID)
	if err != nil {
		return "", err
	}
	if p.Status != 1 {
		return "", errors.New("项目已归档，请先恢复")
	}
	if userID == 0 || tenantID == 0 {
		return "", errors.New("请先登录")
	}
	var a model.Agent
	if err := global.GVA_DB.WithContext(ctx).Where("uuid = ? AND org_id = ? AND managed_project_id = ? AND managed_by = ?", agentUUID, orgID, projectID, "operations_analysis").First(&a).Error; err != nil {
		return "", errors.New("该成员不属于当前项目")
	}
	// A draft conversation is allowed; sending still enforces model and instruction readiness.
	mode := "member"
	title := "成员对话"
	if a.ManagedRole == "leader" {
		mode = "leader"
		title = "组长主对话"
	} else if a.Name != nil {
		title = *a.Name
	}
	sid := uuid.New()
	session := model.AgentSession{SessionID: &sid, AgentUUID: &a.UUID, CreatedBy: &userID, TenantID: &tenantID, OrgID: &orgID, ProjectID: &projectID, ProjectChatMode: mode, Title: &title}
	if err := global.GVA_DB.WithContext(ctx).Create(&session).Error; err != nil {
		return "", err
	}
	return sid.String(), nil
}
func (s *ManagedProjectService) Conversations(ctx context.Context, orgID, tenantID, userID, projectID uint, agentUUID string) ([]ManagedConversation, error) {
	result := make([]ManagedConversation, 0)
	if _, err := s.Get(ctx, global.GVA_DB, orgID, projectID); err != nil {
		return result, err
	}
	rows := make([]model.AgentSession, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("project_id = ? AND org_id = ? AND tenant_id = ? AND created_by = ? AND agent_uuid = ?", projectID, orgID, tenantID, userID, agentUUID).Order("updated_at DESC").Find(&rows).Error; err != nil {
		return result, err
	}
	for _, row := range rows {
		if row.SessionID == nil {
			continue
		}
		title := "未命名对话"
		if row.Title != nil {
			title = *row.Title
		}
		result = append(result, ManagedConversation{row.SessionID.String(), title})
	}
	return result, nil
}

// ValidateSession prevents native chat entry points from removing project scope or impersonating a different member.
func (s *ManagedProjectService) ValidateSession(ctx context.Context, orgID uint, agentUUID, sessionID string) error {
	var a model.Agent
	if err := global.GVA_DB.WithContext(ctx).Where("uuid = ?", agentUUID).First(&a).Error; err != nil {
		return err
	}
	if a.ManagedBy != "operations_analysis" || a.ManagedProjectID == nil {
		return nil
	}
	p, err := s.Get(ctx, global.GVA_DB, orgID, *a.ManagedProjectID)
	if err != nil {
		return err
	}
	if p.Status != 1 {
		return errors.New("项目已归档，请先恢复")
	}
	var session model.AgentSession
	if sessionID == "" {
		return errors.New("请从运营分析项目中开始对话")
	}
	if err := global.GVA_DB.WithContext(ctx).Where("session_id = ? AND org_id = ? AND project_id = ? AND agent_uuid = ?", sessionID, orgID, *a.ManagedProjectID, a.UUID).First(&session).Error; err != nil {
		return errors.New("会话与项目成员不匹配")
	}
	mode := "member"
	if a.ManagedRole == "leader" {
		mode = "leader"
	}
	if session.ProjectChatMode != mode {
		return errors.New("会话角色不匹配")
	}
	return nil
}

// ReadyExperts filters unconfigured specialists, reporting exact availability in the leader prompt.
func (s *ManagedProjectService) ReadyExperts(ctx context.Context, projectID uint) ([]string, string, error) {
	result := make([]string, 0)
	var p model.Project
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND managed_by = ?", projectID, "operations_analysis").First(&p).Error; err != nil {
		return result, "", err
	}
	var notes []string
	for _, id := range p.MemberAgentUUIDs {
		var a model.Agent
		if err := global.GVA_DB.WithContext(ctx).Where("uuid = ? AND managed_project_id = ? AND org_id = ?", id, projectID, p.OrgID).First(&a).Error; err != nil {
			return result, "", err
		}
		name := id
		if a.Name != nil {
			name = *a.Name
		}
		mid := uint(0)
		if a.LlmID != nil {
			mid = *a.LlmID
		}
		if err := agent_builder.ValidateManagedRuntime(ctx, id, mid, *p.OrgID); err != nil {
			notes = append(notes, name+"：不可调用，"+err.Error())
		} else {
			result = append(result, id)
			notes = append(notes, name+"：可调用")
		}
	}
	return result, strings.Join(notes, "\n"), nil
}
