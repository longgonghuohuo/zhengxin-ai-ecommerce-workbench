package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	mcpService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

var AgentSession = new(as)

type as struct{}

// CreateAgentSession 创建会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) CreateAgentSession(c *gin.Context, info request.AgentSessionCreate) (sessionID string, err error) {
	uuidStr := uuid.New()
	uuidStrStr := uuidStr.String()

	// 不选 agent（空）时兜底使用「通用助手」，让新对话上来即可打字（类 Claude 默认模型）
	if info.AgentUUID == nil || strings.TrimSpace(*info.AgentUUID) == "" {
		def, derr := Service.Agent.GetOrCreateDefaultAgent(c)
		if derr != nil {
			return "", derr
		}
		defStr := def.UUID.String()
		info.AgentUUID = &defStr
	}

	agentUUID, err := agentuuid.ParseOptional(info.AgentUUID, "agentUUID")
	if err != nil {
		return "", err
	}

	var requestedAgent model.Agent
	if err := global.GVA_DB.Where("uuid = ?", agentUUID).First(&requestedAgent).Error; err != nil {
		return "", err
	}
	if requestedAgent.ManagedProjectID != nil {
		return "", errors.New("请从运营分析项目中开始对话")
	}
	if info.ProjectID != nil {
		var p model.Project
		if err := global.GVA_DB.First(&p, *info.ProjectID).Error; err != nil {
			return "", err
		}
		if p.ManagedBy == "operations_analysis" {
			return "", errors.New("请从运营分析项目中开始对话")
		}
	}
	// 获取用户ID并记录日志
	userID := sys_utils.GetUserID(c)
	tenantID := sys_utils.GetTenantId(c)
	orgID := sys_utils.GetOrgId(c)
	if tenantID == 0 || orgID == 0 {
		return "", fmt.Errorf("企业租户上下文缺失")
	}

	// 检查claims
	if claims, exists := c.Get("claims"); exists {
		global.GVA_LOG.Info(fmt.Sprintf("Claims exist in context: %v", claims))
	} else {
		global.GVA_LOG.Warn("No claims in context during session creation")
	}

	as := &model.AgentSession{
		SessionID: &uuidStr,
		CreatedBy: &userID,
		TenantID:  &tenantID,
		OrgID:     &orgID,
		AgentUUID: agentUUID,
		ProjectID: info.ProjectID,
	}
	err = global.GVA_DB.Create(as).Error
	return uuidStrStr, err
}

// MarkSessionUnread 给会话打上「有未读结果」标记（后台长任务跑完时调）。
// 供业务插件跨插件调用，所以是导出方法；失败只吞掉——提示丢了不该影响主流程。
func (s *as) MarkSessionUnread(sessionID string) {
	sid, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return
	}
	_ = global.GVA_DB.Model(&model.AgentSession{}).
		Where("session_id = ?", sid).Update("has_unread", true).Error
}

// MarkSessionRead 清除未读标记（用户打开该会话时调）。
func (s *as) MarkSessionRead(c *gin.Context, sessionID string) error {
	sid, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}
	// 只能清自己的会话：对话是私人空间，别人的未读状态轮不到你动
	uid := sys_utils.GetUserID(c)
	return global.GVA_DB.Model(&model.AgentSession{}).
		Where("session_id = ? AND created_by = ? AND tenant_id = ?", sid, uid, sys_utils.GetTenantId(c)).
		Update("has_unread", false).Error
}

// DeleteAgentSession 删除会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) DeleteAgentSession(c *gin.Context, info request.AgentSessionDelete) (err error) {
	if info.SessionID == nil {
		return fmt.Errorf("sessionID不能为空")
	}
	sessionUUID, err := agentuuid.Parse(*info.SessionID, "sessionID")
	if err != nil {
		return err
	}

	// 删除传播：删前快照 owner（不依赖软删/硬删），真正删掉了会话再打 stale 标记
	memOwners := UserMemory.CollectMemoryOwnersForSessions(c.Request.Context(), []uuid.UUID{sessionUUID})
	// 对话是私人空间：任何人（含超管/ALL级）只能删除自己的会话，治理走「会话审计」只读通路
	tx := global.GVA_DB.Delete(&model.AgentSession{}, "session_id = ? AND created_by = ? AND tenant_id = ?", sessionUUID, sys_utils.GetUserID(c), sys_utils.GetTenantId(c))
	if tx.Error == nil && tx.RowsAffected > 0 {
		UserMemory.MarkOwnersStale(c.Request.Context(), memOwners)
	}
	return tx.Error
}

// DeleteAgentSessionByIds 批量删除会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) DeleteAgentSessionByIds(c *gin.Context, sessionIDs []string) (err error) {
	parsedSessionIDs, err := agentuuid.ParseSlice(sessionIDs, "sessionID")
	if err != nil {
		return err
	}

	// 删除传播：删前快照 owner（内部按蒸馏条件过滤），真正删掉了会话再打 stale 标记
	memOwners := UserMemory.CollectMemoryOwnersForSessions(c.Request.Context(), parsedSessionIDs)
	// 对话是私人空间：任何人（含超管/ALL级）只能删除自己的会话
	tx := global.GVA_DB.Delete(&[]model.AgentSession{}, "session_id in ? AND created_by = ? AND tenant_id = ?", parsedSessionIDs, sys_utils.GetUserID(c), sys_utils.GetTenantId(c))
	if tx.Error == nil && tx.RowsAffected > 0 {
		UserMemory.MarkOwnersStale(c.Request.Context(), memOwners)
	}
	return tx.Error
}

// UpdateAgentSession 更新会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) UpdateAgentSession(c *gin.Context, as request.AgentSessionUpdate) (err error) {
	if as.SessionID == nil || *as.SessionID == "" {
		return fmt.Errorf("sessionID不能为空")
	}

	session, err := s.GetAccessibleSession(c, *as.SessionID)
	if err != nil {
		return err
	}

	updates := make(map[string]interface{})

	if as.Title != nil {
		updates["title"] = *as.Title
	}
	if as.IsPinned != nil {
		updates["is_pinned"] = *as.IsPinned
	}
	// 归属项目：>0 加入/移动到该项目；0 移出项目（置空 project_id）。
	if as.ProjectID != nil {
		if session.ProjectID != nil {
			var p model.Project
			if err := global.GVA_DB.First(&p, *session.ProjectID).Error; err != nil {
				return err
			}
			if p.ManagedBy == "operations_analysis" {
				return errors.New("运营分析会话不能移动到其他项目")
			}
		}

		if *as.ProjectID == 0 {
			updates["project_id"] = nil
		} else {
			var project model.Project
			if err := global.GVA_DB.First(&project, *as.ProjectID).Error; err != nil {
				return fmt.Errorf("项目不存在: %w", err)
			}
			if project.ManagedBy == "operations_analysis" {
				return errors.New("请从运营分析项目中开始对话")
			}
			if !orgService.Service.Organizational.CanViewOwnedResource(c, project.OrgID, project.CreatedBy, project.VisibilityScope) {
				return errors.New("无权将会话加入该项目")
			}
			updates["project_id"] = *as.ProjectID
		}
	}
	// 会话模型：>0 保存该会话选用的模型；0 清除(回到默认)。
	if as.LLMID != nil {
		if *as.LLMID == 0 {
			updates["llm_id"] = nil
		} else {
			updates["llm_id"] = *as.LLMID
		}
	}
	// 会话级工具偏好(「+」菜单)：serializer:json 字段用 map Updates 时需手动 json.Marshal(见 model/project.go 注释)。
	if as.SessionSkillNames != nil {
		if err := validateSessionSkillNames(c, *as.SessionSkillNames); err != nil {
			return err
		}
		raw, _ := json.Marshal(*as.SessionSkillNames)
		updates["session_skill_names"] = string(raw)
	}
	if as.SessionMcpIDs != nil {
		if err := validateSessionMcpIDs(c, *as.SessionMcpIDs); err != nil {
			return err
		}
		raw, _ := json.Marshal(*as.SessionMcpIDs)
		updates["session_mcp_ids"] = string(raw)
	}
	if as.WebSearch != nil {
		updates["web_search_enabled"] = *as.WebSearch
	}

	if len(updates) == 0 {
		return nil
	}

	err = global.GVA_DB.Model(&session).Updates(updates).Error

	return err
}

func validateSessionSkillNames(c *gin.Context, names []string) error {
	for _, rawName := range names {
		name := strings.TrimSpace(rawName)
		if name == "" {
			continue
		}
		var count int64
		db := scopeVisibleSkills(c, global.GVA_DB.Model(&model.AgentSkill{}))
		if err := db.Where("status = 1 AND LOWER(name) = LOWER(?)", name).Count(&count).Error; err != nil {
			return fmt.Errorf("校验会话技能 %q 失败: %w", name, err)
		}
		if count == 0 {
			return fmt.Errorf("无权使用技能 %q", name)
		}
	}
	return nil
}

func validateSessionMcpIDs(c *gin.Context, ids []uint) error {
	for _, id := range ids {
		if id == 0 {
			continue
		}
		if _, err := mcpService.McpServer.GetMcpServer(c, strconv.FormatUint(uint64(id), 10)); err != nil {
			return fmt.Errorf("无权使用 MCP 服务 %d: %w", id, err)
		}
	}
	return nil
}

// GetAgentSessionBySessionID 根据SessionID获取会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) GetAgentSessionBySessionID(c *gin.Context, SessionID string) (as model.AgentSession, err error) {
	as, err = s.GetAccessibleSession(c, SessionID)
	if err != nil {
		return
	}

	sessionUUID, err := agentuuid.Parse(SessionID, "sessionID")
	if err != nil {
		return as, err
	}

	err = global.GVA_DB.Where("session_id = ? AND tenant_id = ?", sessionUUID, sys_utils.GetTenantId(c)).Preload("Message", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC")
	}).First(&as).Error

	if err != nil {
		return
	}
	return
}

// GetAccessibleSession 获取当前用户可访问的会话
func (s *as) GetAccessibleSession(c *gin.Context, sessionID string) (session model.AgentSession, err error) {
	if sessionID == "" {
		return session, fmt.Errorf("sessionID不能为空")
	}

	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return session, err
	}

	// 对话是私人空间：一律仅本人可读（含超管/ALL级）。
	// 治理场景走「会话审计」的组织级只读通路（audit.getShareableSession 对本函数的失败有独立兜底）。
	db := global.GVA_DB.Where("session_id = ? AND is_anonymous = ?", sessionUUID, false).
		Where("created_by = ? AND tenant_id = ?", sys_utils.GetUserID(c), sys_utils.GetTenantId(c))

	err = db.First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return session, fmt.Errorf("会话不存在或无权访问")
		}
		return session, err
	}

	return session, nil
}

// ValidateSessionAccess 校验会话访问权限以及会话与助理的对应关系
func (s *as) ValidateSessionAccess(c *gin.Context, sessionID string, agentUUID string) error {
	session, err := s.GetAccessibleSession(c, sessionID)
	if err != nil {
		return err
	}

	if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
		return fmt.Errorf("会话未关联助理")
	}

	if agentUUID != "" {
		parsedAgentUUID, parseErr := agentuuid.Parse(agentUUID, "agentUUID")
		if parseErr != nil {
			return parseErr
		}
		if *session.AgentUUID != parsedAgentUUID {
			return fmt.Errorf("会话与当前助理不匹配")
		}
	}

	return nil
}

// GetAgentSessionInfoList 分页获取会话记录
// Author [yourname](https://github.com/yourname)
func (s *as) GetAgentSessionInfoList(c *gin.Context, info request.AgentSessionSearch) (list []model.AgentSession, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	// 检查权限
	db := global.GVA_DB.Model(&model.AgentSession{})

	ass := make([]model.AgentSession, 0)

	// 默认过滤掉调试会话
	db = db.Where("is_debug = ?", false)

	// 过滤掉匿名会话（匿名会话通过 public API 获取）
	db = db.Where("is_anonymous = ?", false)

	if info.StartCreatedAt != nil {
		db = db.Where("created_at >= ?", *info.StartCreatedAt)
	}

	if info.EndCreatedAt != nil {
		db = db.Where("created_at <= ?", *info.EndCreatedAt)
	}

	if info.AgentUUID != nil {
		parsedAgentUUID, parseErr := agentuuid.ParseOptional(info.AgentUUID, "agentUUID")
		if parseErr != nil {
			return nil, 0, parseErr
		}
		if parsedAgentUUID != nil {
			db = db.Where("agent_uuid = ?", *parsedAgentUUID)
		}
	}

	// 对话列表是私人空间：一律只看自己的会话（含超管/ALL级，防止管理员/高等级角色看到他人聊天记录）
	db = db.Where("created_by = ? AND tenant_id = ?", sys_utils.GetUserID(c), sys_utils.GetTenantId(c))

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	if limit != 0 {
		db = db.Order("updated_at DESC").Limit(limit).Offset(offset)
	}
	err = db.Find(&ass).Error
	return ass, total, err
}

// GetSharedSessionByToken 获取分享的会话详情（公开访问）
func (s *as) GetSharedSessionByToken(token string) (session model.AgentSession, agent model.Agent, err error) {
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var share model.AgentSessionShare
		if err := tx.Where("token = ?", token).First(&share).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("分享记录不存在")
			}
			return err
		}

		if share.RevokedAt != nil {
			return fmt.Errorf("分享已撤销")
		}
		if share.ExpiresAt != nil && share.ExpiresAt.Before(time.Now()) {
			return fmt.Errorf("分享已过期")
		}

		if share.TenantID == nil || *share.TenantID == 0 {
			return fmt.Errorf("分享记录缺少企业归属")
		}

		if err := tx.Where("session_id = ? AND tenant_id = ?", share.SessionID, *share.TenantID).
			Preload("Message", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at ASC")
			}).
			First(&session).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("会话不存在")
			}
			return err
		}

		if session.AgentUUID == nil || *session.AgentUUID == uuid.Nil {
			return fmt.Errorf("会话不存在或不可分享")
		}

		if err := tx.Where("uuid::text = ?", session.AgentUUID.String()).First(&agent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("助理不存在")
			}
			return err
		}

		now := time.Now()
		if err := tx.Model(&share).Updates(map[string]interface{}{
			"view_count":     gorm.Expr("view_count + 1"),
			"last_viewed_at": &now,
		}).Error; err != nil {
			return err
		}

		return nil
	})
	return session, agent, err
}
