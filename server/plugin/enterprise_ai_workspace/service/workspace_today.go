package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/enterprise_ai_workspace/model/response"
	"gorm.io/gorm"
)

// WorkspaceTodayService 把角色模板与当前用户的真实数据合成「今日工作」。
// 依赖方向：enterprise_ai_workspace → agent（只读其会话 / 定时任务 / 智能体表）。
type WorkspaceTodayService struct{}

// GetWorkspaceToday 取当前用户角色的启用模板，并逐条推导状态。
func (s *WorkspaceTodayService) GetWorkspaceToday(userID, authorityID uint) (*response.WorkspaceToday, error) {
	result := &response.WorkspaceToday{
		AuthorityID: authorityID,
		Items:       make([]response.WorkspaceTodayItem, 0),
	}

	var authority systemModel.SysAuthority
	if err := global.GVA_DB.Select("authority_id", "authority_name").
		Where("authority_id = ?", authorityID).First(&authority).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("查询角色 %d 失败: %w", authorityID, err)
	}
	result.AuthorityName = authority.AuthorityName

	tasks := make([]model.WorkspaceRoleTask, 0)
	if err := global.GVA_DB.Where("authority_id = ? AND enabled = ?", authorityID, true).
		Order("sort_order ASC, id ASC").Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("查询角色 %d 的工作模板失败: %w", authorityID, err)
	}
	if len(tasks) == 0 {
		return result, nil
	}

	agentNames, err := s.agentNames(tasks)
	if err != nil {
		return nil, err
	}
	startOfDay := startOfToday()

	for i := range tasks {
		task := &tasks[i]
		item := response.WorkspaceTodayItem{
			ID:             task.ID,
			Title:          task.Title,
			Description:    task.Description,
			CapabilityType: task.CapabilityType,
			AgentUUID:      task.AgentUUID,
			SkillID:        task.SkillID,
			MenuName:       task.MenuName,
			TaskKeyword:    task.TaskKeyword,
			SortOrder:      task.SortOrder,
			Status:         response.TodayStatusOpen,
		}
		if task.AgentUUID != nil {
			item.AgentName = agentNames[*task.AgentUUID]
		}

		switch task.CapabilityType {
		case model.CapabilityTypeAgent:
			sessionID, err := s.todaySession(userID, task.AgentUUID, startOfDay)
			if err != nil {
				return nil, err
			}
			if sessionID != "" {
				item.Status = response.TodayStatusDone
				item.SessionID = sessionID
			}
		case model.CapabilityTypeScheduled:
			status, scheduled, err := s.scheduledStatus(userID, task.TaskKeyword, startOfDay)
			if err != nil {
				return nil, err
			}
			item.Status = status
			if scheduled != nil {
				item.ScheduledTaskID = scheduled.ID
				if scheduled.SessionID != nil {
					item.SessionID = scheduled.SessionID.String()
				}
				if scheduled.LastRunAt != nil {
					item.LastRunAt = scheduled.LastRunAt.Format(time.RFC3339)
				}
			}
		}

		if item.Status == response.TodayStatusDone {
			result.DoneCount++
		}
		result.Items = append(result.Items, item)
	}
	return result, nil
}

// agentNames 一次性把模板引用到的智能体名称查出来，避免逐条查询。
func (s *WorkspaceTodayService) agentNames(tasks []model.WorkspaceRoleTask) (map[uuid.UUID]string, error) {
	ids := make([]uuid.UUID, 0, len(tasks))
	for i := range tasks {
		if tasks[i].AgentUUID != nil {
			ids = append(ids, *tasks[i].AgentUUID)
		}
	}
	names := make(map[uuid.UUID]string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}
	var agents []agentModel.Agent
	if err := global.GVA_DB.Select("uuid", "name").Where("uuid IN ?", ids).Find(&agents).Error; err != nil {
		return nil, fmt.Errorf("查询模板引用的智能体失败: %w", err)
	}
	for i := range agents {
		if agents[i].Name != nil {
			names[agents[i].UUID] = *agents[i].Name
		}
	}
	return names, nil
}

// todaySession 当前用户今天是否有该智能体的会话；有则返回最近一条 sessionID。
func (s *WorkspaceTodayService) todaySession(userID uint, agentUUID *uuid.UUID, since time.Time) (string, error) {
	if agentUUID == nil {
		return "", nil
	}
	var session agentModel.AgentSession
	err := global.GVA_DB.Select("session_id").
		Where("created_by = ? AND agent_uuid = ? AND updated_at >= ?", userID, *agentUUID, since).
		Order("updated_at DESC").First(&session).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("查询用户 %d 智能体 %s 的今日会话失败: %w", userID, agentUUID.String(), err)
	}
	if session.SessionID == nil {
		return "", nil
	}
	return session.SessionID.String(), nil
}

// scheduledStatus 按名称关键词匹配当前用户的定时任务：今日已运行 → done，存在未运行 → pending，不存在 → unset。
func (s *WorkspaceTodayService) scheduledStatus(userID uint, keyword string, since time.Time) (string, *agentModel.AgentScheduledTask, error) {
	if keyword == "" {
		return response.TodayStatusUnset, nil, nil
	}
	var task agentModel.AgentScheduledTask
	err := global.GVA_DB.
		Where("created_by = ? AND enabled = ? AND name ILIKE ?", userID, true, "%"+keyword+"%").
		Order("last_run_at DESC NULLS LAST").First(&task).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return response.TodayStatusUnset, nil, nil
	}
	if err != nil {
		return "", nil, fmt.Errorf("查询用户 %d 关键词 %q 的定时任务失败: %w", userID, keyword, err)
	}
	if task.LastRunAt != nil && !task.LastRunAt.Before(since) {
		return response.TodayStatusDone, &task, nil
	}
	return response.TodayStatusPending, &task, nil
}

func startOfToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}
