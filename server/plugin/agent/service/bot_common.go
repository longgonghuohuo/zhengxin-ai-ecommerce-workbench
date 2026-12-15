package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
)

// validateBotTarget 校验机器人绑定的目标（agent/project）存在，通道共用。
func validateBotTarget(targetType, targetUUID string) error {
	switch targetType {
	case model.FeishuBotTargetAgent:
		var cnt int64
		if err := global.GVA_DB.Table("agents").Where("uuid::text = ?", targetUUID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			return errors.New("绑定的智能体不存在")
		}
	case model.FeishuBotTargetProject:
		var cnt int64
		if err := global.GVA_DB.Table("agent_projects").Where("uuid = ?", targetUUID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			return errors.New("绑定的项目不存在")
		}
	default:
		return errors.New("无效的对接目标类型(仅支持 agent/project)")
	}
	return nil
}

// resolveAgentSession 机器人通道共用的「续聊」逻辑：按 endUserID 复用/新建匿名会话。
// endUserID 形如 "feishu:<chatID>" / "wecom:<userID>"，由各通道拼好传入。
// agent 绑定填 AgentUUID；project 绑定填 ProjectID(host=组长)。
func resolveAgentSession(ctx context.Context, targetType, targetUUID, endUserID string) (string, error) {
	if targetType == model.FeishuBotTargetProject {
		var proj struct{ ID uint }
		if err := global.GVA_DB.WithContext(ctx).Table("agent_projects").
			Select("id").Where("uuid = ?", targetUUID).Scan(&proj).Error; err != nil || proj.ID == 0 {
			return "", errors.New("项目不存在")
		}
		tenantID, orgID, err := resolveProjectEnterpriseScope(proj.ID)
		if err != nil {
			return "", err
		}
		var sess model.AgentSession
		if err := global.GVA_DB.WithContext(ctx).
			Where("end_user_id = ? AND project_id = ? AND tenant_id = ? AND is_anonymous = ?", endUserID, proj.ID, tenantID, true).
			Order("created_at DESC").First(&sess).Error; err == nil && sess.SessionID != nil {
			return sess.SessionID.String(), nil
		}
		sid := uuid.New()
		ns := &model.AgentSession{
			SessionID: &sid, ProjectID: &proj.ID, EndUserID: &endUserID, IsAnonymous: true,
			TenantID: &tenantID, OrgID: &orgID,
		}
		if err := global.GVA_DB.WithContext(ctx).Create(ns).Error; err != nil {
			return "", err
		}
		return sid.String(), nil
	}

	agentUUID, err := uuid.Parse(targetUUID)
	if err != nil {
		return "", fmt.Errorf("无效的 agent UUID: %v", err)
	}
	tenantID, orgID, err := resolveAgentEnterpriseScope(&agentUUID)
	if err != nil {
		return "", err
	}
	var sess model.AgentSession
	if err := global.GVA_DB.WithContext(ctx).
		Where("end_user_id = ? AND agent_uuid = ? AND tenant_id = ? AND is_anonymous = ?", endUserID, agentUUID, tenantID, true).
		Order("created_at DESC").First(&sess).Error; err == nil && sess.SessionID != nil {
		return sess.SessionID.String(), nil
	}
	sid := uuid.New()
	ns := &model.AgentSession{
		SessionID: &sid, AgentUUID: &agentUUID, EndUserID: &endUserID, IsAnonymous: true,
		TenantID: &tenantID, OrgID: &orgID,
	}
	if err := global.GVA_DB.WithContext(ctx).Create(ns).Error; err != nil {
		return "", err
	}
	return sid.String(), nil
}
