package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/response"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	shareSnapshotVersion  = 1
	shareLifetime         = 7 * 24 * time.Hour
	maxShareSnapshotBytes = 8 << 20
)

type ShareService struct{}

func (s *ShareService) CreateProjectShare(ctx context.Context, orgID, tenantID, userID uint, req request.CreateProjectShare) (response.ShareItem, error) {
	projectID := req.ProjectID
	if err := requireShareIdentity(orgID, tenantID, userID); err != nil {
		return response.ShareItem{}, err
	}
	if projectID == 0 {
		return response.ShareItem{}, errors.New("请选择要分享的项目")
	}
	if err := Service.Team.ensureProjectTeam(ctx, orgID, projectID); err != nil {
		return response.ShareItem{}, fmt.Errorf("准备项目小组失败: %w", err)
	}
	includeConversations := req.IncludeConversations == nil || *req.IncludeConversations
	snapshot, err := s.buildSnapshot(ctx, orgID, tenantID, userID, projectID, "", includeConversations)
	if err != nil {
		return response.ShareItem{}, err
	}
	return s.persistShare(ctx, orgID, tenantID, userID, projectID, nil, snapshot)
}

func (s *ShareService) CreateConversationShare(ctx context.Context, orgID, tenantID, userID uint, req request.CreateConversationShare) (response.ShareItem, error) {
	if err := requireShareIdentity(orgID, tenantID, userID); err != nil {
		return response.ShareItem{}, err
	}
	sessionID, err := uuid.Parse(strings.TrimSpace(req.SessionID))
	if err != nil {
		return response.ShareItem{}, errors.New("会话 ID 无效")
	}
	mapping, err := getMember(ctx, global.GVA_DB, orgID, req.MemberKey, req.ProjectID)
	if err != nil {
		return response.ShareItem{}, fmt.Errorf("读取会话成员失败: %w", err)
	}
	agent, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *mapping.AgentID)
	if err != nil {
		return response.ShareItem{}, err
	}
	var session agentModel.AgentSession
	if err := global.GVA_DB.WithContext(ctx).
		Where("session_id = ? AND project_id = ? AND org_id = ? AND tenant_id = ? AND created_by = ? AND agent_uuid = ? AND is_anonymous = ?", sessionID, req.ProjectID, orgID, tenantID, userID, agent.UUID, false).
		First(&session).Error; err != nil {
		return response.ShareItem{}, fmt.Errorf("会话不存在或无权分享: %w", err)
	}
	snapshot, err := s.buildSnapshot(ctx, orgID, tenantID, userID, req.ProjectID, sessionID.String(), true)
	if err != nil {
		return response.ShareItem{}, err
	}
	return s.persistShare(ctx, orgID, tenantID, userID, req.ProjectID, &sessionID, snapshot)
}

func (s *ShareService) buildSnapshot(ctx context.Context, orgID, tenantID, userID, projectID uint, onlySessionID string, includeConversations bool) (model.ShareSnapshot, error) {
	var project agentModel.Project
	if err := global.GVA_DB.WithContext(ctx).Where("id = ? AND org_id = ? AND managed_by = ?", projectID, orgID, "operations_analysis").First(&project).Error; err != nil {
		return model.ShareSnapshot{}, fmt.Errorf("项目不存在或无权访问: %w", err)
	}
	scope := model.ShareScopeProject
	if onlySessionID != "" {
		scope = model.ShareScopeConversation
	}
	snapshot := model.ShareSnapshot{
		IncludeConversations: &includeConversations,
		Version:              shareSnapshotVersion, Scope: scope,
		Project: model.ShareSnapshotProject{Name: project.Name, Description: shareString(project.Description)},
		Members: make([]model.ShareSnapshotMember, 0), Conversations: make([]model.ShareSnapshotConversation, 0),
	}
	members := make([]model.Member, 0)
	if err := memberScope(global.GVA_DB.WithContext(ctx), orgID, projectID).Order("id ASC").Find(&members).Error; err != nil {
		return snapshot, fmt.Errorf("读取项目成员失败: %w", err)
	}
	agentToMember := make(map[string]string, len(members))
	for _, member := range members {
		if member.AgentID == nil {
			return snapshot, fmt.Errorf("项目成员关联缺失: memberKey=%s", member.MemberKey)
		}
		agent, err := agentService.Service.ManagedAgent.Get(ctx, global.GVA_DB, orgID, *member.AgentID)
		if err != nil {
			return snapshot, fmt.Errorf("读取项目成员失败: memberKey=%s: %w", member.MemberKey, err)
		}
		snapshot.Members = append(snapshot.Members, model.ShareSnapshotMember{MemberKey: member.MemberKey, Name: agent.Name, Description: agent.Description, SystemPrompt: agent.SystemPrompt, ModelID: agent.ModelID, RequiresVision: agent.RequiresVision})
		agentToMember[agent.UUID] = member.MemberKey
	}
	// Configuration-only shares must never query or serialize conversation data.
	if !includeConversations {
		return snapshot, nil
	}
	sessions := make([]agentModel.AgentSession, 0)
	query := global.GVA_DB.WithContext(ctx).Where("project_id = ? AND org_id = ? AND tenant_id = ? AND created_by = ? AND is_anonymous = ?", projectID, orgID, tenantID, userID, false)
	if onlySessionID != "" {
		query = query.Where("session_id = ?", onlySessionID)
	}
	if err := query.Order("created_at ASC").Find(&sessions).Error; err != nil {
		return snapshot, fmt.Errorf("读取项目会话失败: %w", err)
	}
	if onlySessionID != "" && len(sessions) != 1 {
		return snapshot, errors.New("会话不存在或无权分享")
	}
	for _, session := range sessions {
		if session.SessionID == nil || session.AgentUUID == nil {
			return snapshot, errors.New("会话关联信息缺失")
		}
		memberKey, ok := agentToMember[session.AgentUUID.String()]
		if !ok {
			return snapshot, fmt.Errorf("会话成员不属于当前项目: sessionID=%s", session.SessionID.String())
		}
		messages := make([]agentModel.AgentMessage, 0)
		if err := global.GVA_DB.WithContext(ctx).Where("session_id = ?", *session.SessionID).Order("created_at ASC").Find(&messages).Error; err != nil {
			return snapshot, fmt.Errorf("读取会话消息失败: sessionID=%s: %w", session.SessionID.String(), err)
		}
		visible, err := snapshotVisibleMessages(messages)
		if err != nil {
			return snapshot, fmt.Errorf("净化会话消息失败: sessionID=%s: %w", session.SessionID.String(), err)
		}
		snapshot.Conversations = append(snapshot.Conversations, model.ShareSnapshotConversation{MemberKey: memberKey, Title: shareString(session.Title), CreatedAt: session.CreatedAt, Messages: visible})
	}
	return snapshot, nil
}

func snapshotVisibleMessages(messages []agentModel.AgentMessage) ([]model.ShareSnapshotMessage, error) {
	result := make([]model.ShareSnapshotMessage, 0, len(messages))
	for _, message := range messages {
		if message.Role != schema.User && message.Role != schema.Assistant || message.Content == nil {
			continue
		}
		content, err := json.Marshal(*message.Content)
		if err != nil {
			return result, fmt.Errorf("序列化可见消息失败: messageID=%s: %w", message.MessageID.String(), err)
		}
		if string(content) == "null" || string(content) == "[]" {
			continue
		}
		result = append(result, model.ShareSnapshotMessage{Role: string(message.Role), AgentName: shareString(message.AgentName), Content: content, CreatedAt: message.CreatedAt})
	}
	return result, nil
}

func (s *ShareService) persistShare(ctx context.Context, orgID, tenantID, userID, projectID uint, sessionID *uuid.UUID, snapshot model.ShareSnapshot) (response.ShareItem, error) {
	raw, err := json.Marshal(snapshot)
	if err != nil {
		return response.ShareItem{}, fmt.Errorf("生成分享快照失败: %w", err)
	}
	if len(raw) > maxShareSnapshotBytes {
		return response.ShareItem{}, fmt.Errorf("分享内容超过 %d MB，请改为分享单个对话", maxShareSnapshotBytes>>20)
	}
	expiresAt := time.Now().Add(shareLifetime)
	share := model.Share{Token: strings.ReplaceAll(uuid.NewString(), "-", ""), Scope: snapshot.Scope, SourceProjectID: &projectID, SourceSessionID: sessionID, SourceOrgID: &orgID, SourceTenantID: &tenantID, CreatedBy: userID, Snapshot: raw, ExpiresAt: &expiresAt}
	if err := global.GVA_DB.WithContext(ctx).Create(&share).Error; err != nil {
		return response.ShareItem{}, fmt.Errorf("保存分享快照失败: %w", err)
	}
	return shareItem(share), nil
}

func (s *ShareService) GetSharePreview(ctx context.Context, userID uint, token string) (response.SharePreview, error) {
	if userID == 0 {
		return response.SharePreview{}, errors.New("请先登录")
	}
	share, snapshot, err := s.loadActiveShare(ctx, token, time.Now())
	if err != nil {
		return response.SharePreview{}, err
	}
	now := time.Now()
	if err := global.GVA_DB.WithContext(ctx).Model(&model.Share{}).Where("id = ?", share.ID).Updates(map[string]any{"view_count": gorm.Expr("view_count + 1"), "last_viewed_at": &now}).Error; err != nil {
		return response.SharePreview{}, fmt.Errorf("记录分享预览失败: %w", err)
	}
	return previewOf(share, snapshot), nil
}

func (s *ShareService) ImportShare(ctx context.Context, tenantID, orgID, userID uint, token string) (response.ShareImportResult, error) {
	if err := requireShareIdentity(orgID, tenantID, userID); err != nil {
		return response.ShareImportResult{}, err
	}
	var result response.ShareImportResult
	err := global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var share model.Share
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token = ?", strings.TrimSpace(token)).First(&share).Error; err != nil {
			return errors.New("分享链接无效")
		}
		if err := validateShareState(share, time.Now()); err != nil {
			return err
		}
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", 90431, int64(share.ID)).Error; err != nil {
				return fmt.Errorf("锁定分享导入失败: %w", err)
			}
		}
		var existing model.ShareImport
		err := tx.Where("share_id = ? AND target_org_id = ? AND target_user_id = ?", share.ID, orgID, userID).First(&existing).Error
		if err == nil {
			if existing.TargetProjectID == nil {
				return errors.New("已有导入记录缺少目标项目")
			}
			sessionID, memberKey := firstImportedSession(ctx, tx, *existing.TargetProjectID, userID)
			result = response.ShareImportResult{ProjectID: *existing.TargetProjectID, SessionID: sessionID, MemberKey: memberKey, Imported: false}
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("检查分享导入记录失败: %w", err)
		}
		var snapshot model.ShareSnapshot
		if err := json.Unmarshal(share.Snapshot, &snapshot); err != nil {
			return fmt.Errorf("解析分享快照失败: %w", err)
		}
		if snapshot.Version != shareSnapshotVersion || snapshot.Scope != share.Scope {
			return errors.New("分享快照版本不兼容")
		}
		projectID, sessionID, err := s.importSnapshot(ctx, tx, tenantID, orgID, userID, snapshot)
		if err != nil {
			return err
		}
		importRow := model.ShareImport{ShareID: &share.ID, TargetTenantID: &tenantID, TargetOrgID: &orgID, TargetUserID: userID, TargetProjectID: &projectID}
		if err := tx.Create(&importRow).Error; err != nil {
			return fmt.Errorf("记录分享导入失败: %w", err)
		}
		memberKey := ""
		if len(snapshot.Conversations) > 0 {
			memberKey = snapshot.Conversations[0].MemberKey
		}
		result = response.ShareImportResult{ProjectID: projectID, SessionID: sessionID, MemberKey: memberKey, Imported: true}
		return nil
	})
	return result, err
}

func (s *ShareService) importSnapshot(ctx context.Context, tx *gorm.DB, tenantID, orgID, userID uint, snapshot model.ShareSnapshot) (uint, string, error) {
	project, err := agentService.Service.ManagedProject.Create(ctx, tx, orgID, userID, inheritedProjectName(snapshot.Project.Name), snapshot.Project.Description)
	if err != nil {
		return 0, "", fmt.Errorf("创建继承项目失败: %w", err)
	}
	members := normalizedImportMembers(snapshot.Members)
	experts := make([]string, 0, len(members)-1)
	agentBySourceKey := make(map[string]string, len(members))
	var leaderModelID *uint
	for _, member := range members {
		memberKey := member.MemberKey
		if strings.HasPrefix(memberKey, customMemberPrefix) {
			memberKey = newCustomMemberKey()
		}
		modelID := availableImportedModelID(ctx, member.ModelID, member.RequiresVision, member.MemberKey)
		created, err := agentService.Service.ManagedAgent.Create(ctx, tx, orgID, userID, member.Name, member.Description, member.RequiresVision, modelID)
		if err != nil {
			return 0, "", fmt.Errorf("创建继承项目成员失败: memberKey=%s: %w", member.MemberKey, err)
		}
		if err := agentService.Service.ManagedAgent.Update(ctx, tx, orgID, userID, created.ID, member.SystemPrompt, modelID); err != nil {
			return 0, "", fmt.Errorf("恢复继承项目成员配置失败: memberKey=%s: %w", member.MemberKey, err)
		}
		if err := tx.Create(&model.Member{OrgID: &orgID, ProjectID: &project.ID, MemberKey: memberKey, AgentID: &created.ID}).Error; err != nil {
			return 0, "", fmt.Errorf("创建继承项目成员映射失败: memberKey=%s: %w", memberKey, err)
		}
		if err := agentService.Service.ManagedProject.BindAgent(ctx, tx, orgID, project.ID, created.ID, memberKey); err != nil {
			return 0, "", fmt.Errorf("绑定继承项目成员失败: memberKey=%s: %w", memberKey, err)
		}
		agentBySourceKey[member.MemberKey] = created.UUID
		if memberKey == "leader" {
			leaderModelID = modelID
			if err := agentService.Service.ManagedProject.SetLeader(ctx, tx, orgID, project.ID, member.SystemPrompt, modelID); err != nil {
				return 0, "", fmt.Errorf("恢复继承项目组长配置失败: %w", err)
			}
		} else {
			experts = append(experts, created.UUID)
		}
	}
	if err := agentService.Service.ManagedProject.SetTeam(ctx, tx, orgID, project.ID, experts, leaderModelID); err != nil {
		return 0, "", fmt.Errorf("同步继承项目专家列表失败: %w", err)
	}
	firstSessionID := ""
	for _, conversation := range snapshot.Conversations {
		agentUUID, ok := agentBySourceKey[conversation.MemberKey]
		if !ok {
			return 0, "", fmt.Errorf("继承会话的成员配置缺失: memberKey=%s", conversation.MemberKey)
		}
		parsedAgentUUID, err := uuid.Parse(agentUUID)
		if err != nil {
			return 0, "", fmt.Errorf("继承项目成员 UUID 无效: memberKey=%s: %w", conversation.MemberKey, err)
		}
		sessionID := uuid.New()
		mode := "member"
		if conversation.MemberKey == "leader" {
			mode = "leader"
		}
		createdAt := conversation.CreatedAt
		if createdAt.IsZero() {
			createdAt = time.Now()
		}
		title := conversation.Title
		session := agentModel.AgentSession{SessionID: &sessionID, AgentUUID: &parsedAgentUUID, Title: &title, CreatedBy: &userID, TenantID: &tenantID, OrgID: &orgID, ProjectID: &project.ID, ProjectChatMode: mode, CreatedAt: createdAt, UpdatedAt: createdAt}
		if err := tx.Create(&session).Error; err != nil {
			return 0, "", fmt.Errorf("创建继承会话失败: memberKey=%s: %w", conversation.MemberKey, err)
		}
		if firstSessionID == "" {
			firstSessionID = sessionID.String()
		}
		for _, message := range conversation.Messages {
			parts := make(agentModel.ChatMessageParts, 0)
			if err := json.Unmarshal(message.Content, &parts); err != nil {
				return 0, "", fmt.Errorf("解析继承消息失败: memberKey=%s: %w", conversation.MemberKey, err)
			}
			messageCreatedAt := message.CreatedAt
			if messageCreatedAt.IsZero() {
				messageCreatedAt = createdAt
			}
			var agentName *string
			if message.AgentName != "" {
				name := message.AgentName
				agentName = &name
			}
			row := agentModel.AgentMessage{MessageID: uuid.New(), SessionID: &sessionID, Role: schema.RoleType(message.Role), AgentName: agentName, Content: &parts, CreatedAt: messageCreatedAt, UpdatedAt: messageCreatedAt}
			if err := tx.Create(&row).Error; err != nil {
				return 0, "", fmt.Errorf("写入继承消息失败: memberKey=%s: %w", conversation.MemberKey, err)
			}
		}
	}
	return project.ID, firstSessionID, nil
}

func normalizedImportMembers(source []model.ShareSnapshotMember) []model.ShareSnapshotMember {
	byKey := make(map[string]model.ShareSnapshotMember, len(source))
	custom := make([]model.ShareSnapshotMember, 0)
	for _, member := range source {
		if strings.HasPrefix(member.MemberKey, customMemberPrefix) {
			custom = append(custom, member)
			continue
		}
		byKey[member.MemberKey] = member
	}
	result := make([]model.ShareSnapshotMember, 0, len(source)+len(roles)+1)
	for _, r := range append([]role{leaderRole}, roles...) {
		if member, ok := byKey[r.Key]; ok {
			result = append(result, member)
		} else {
			result = append(result, model.ShareSnapshotMember{MemberKey: r.Key, Name: r.Name, Description: r.Description, RequiresVision: r.Vision})
		}
	}
	return append(result, custom...)
}

func availableImportedModelID(ctx context.Context, modelID *uint, vision bool, memberKey string) *uint {
	if modelID == nil {
		return nil
	}
	llm, err := mmService.Service.ModelService.GetModel(ctx, *modelID)
	if err == nil {
		err = agent_builder.ValidateManagedModel(llm, vision)
	}
	if err != nil {
		global.GVA_LOG.Warn("继承项目的源模型不可用，保留指令并置空模型", zap.String("memberKey", memberKey), zap.Uint("modelID", *modelID), zap.Error(err))
		return nil
	}
	copyID := *modelID
	return &copyID
}

func (s *ShareService) RevokeShare(ctx context.Context, tenantID, userID, id uint) error {
	if tenantID == 0 || userID == 0 || id == 0 {
		return errors.New("分享撤销参数无效")
	}
	now := time.Now()
	result := global.GVA_DB.WithContext(ctx).Model(&model.Share{}).Where("id = ? AND source_tenant_id = ? AND created_by = ? AND revoked_at IS NULL", id, tenantID, userID).Update("revoked_at", &now)
	if result.Error != nil {
		return fmt.Errorf("撤销分享失败: %w", result.Error)
	}
	if result.RowsAffected != 1 {
		return errors.New("分享不存在、已撤销或无权操作")
	}
	return nil
}

func (s *ShareService) GetMyShareList(ctx context.Context, tenantID, userID uint) ([]response.ShareItem, error) {
	result := make([]response.ShareItem, 0)
	if tenantID == 0 || userID == 0 {
		return result, errors.New("请先登录")
	}
	rows := make([]model.Share, 0)
	if err := global.GVA_DB.WithContext(ctx).Where("source_tenant_id = ? AND created_by = ?", tenantID, userID).Order("created_at DESC").Limit(100).Find(&rows).Error; err != nil {
		return result, fmt.Errorf("读取我的分享失败: %w", err)
	}
	for _, row := range rows {
		result = append(result, shareItem(row))
	}
	return result, nil
}

func (s *ShareService) loadActiveShare(ctx context.Context, token string, now time.Time) (model.Share, model.ShareSnapshot, error) {
	var share model.Share
	if err := global.GVA_DB.WithContext(ctx).Where("token = ?", strings.TrimSpace(token)).First(&share).Error; err != nil {
		return share, model.ShareSnapshot{}, errors.New("分享链接无效")
	}
	if err := validateShareState(share, now); err != nil {
		return share, model.ShareSnapshot{}, err
	}
	var snapshot model.ShareSnapshot
	if err := json.Unmarshal(share.Snapshot, &snapshot); err != nil {
		return share, snapshot, fmt.Errorf("解析分享快照失败: %w", err)
	}
	if snapshot.Version != shareSnapshotVersion || snapshot.Scope != share.Scope {
		return share, snapshot, errors.New("分享快照版本不兼容")
	}
	return share, snapshot, nil
}

func validateShareState(share model.Share, now time.Time) error {
	if share.RevokedAt != nil {
		return errors.New("分享链接已撤销")
	}
	if share.ExpiresAt != nil && !share.ExpiresAt.After(now) {
		return errors.New("分享链接已过期")
	}
	return nil
}

func previewOf(share model.Share, snapshot model.ShareSnapshot) response.SharePreview {
	members := make([]response.ShareMemberPreview, 0, len(snapshot.Members))
	for _, member := range snapshot.Members {
		members = append(members, response.ShareMemberPreview{MemberKey: member.MemberKey, Name: member.Name, Description: member.Description})
	}
	conversations := make([]response.ShareConversationPreview, 0, len(snapshot.Conversations))
	for _, conversation := range snapshot.Conversations {
		messages := make([]response.ShareMessagePreview, 0, len(conversation.Messages))
		for _, message := range conversation.Messages {
			messages = append(messages, response.ShareMessagePreview{Role: message.Role, AgentName: message.AgentName, Content: message.Content, CreatedAt: message.CreatedAt})
		}
		conversations = append(conversations, response.ShareConversationPreview{MemberKey: conversation.MemberKey, Title: conversation.Title, CreatedAt: conversation.CreatedAt, Messages: messages})
	}
	return response.SharePreview{IncludeConversations: snapshot.IncludeConversations, Scope: share.Scope, ExpiresAt: formatShareTime(share.ExpiresAt), Project: response.ShareProjectPreview{Name: snapshot.Project.Name, Description: snapshot.Project.Description, MemberCount: len(snapshot.Members), ConversationCount: len(snapshot.Conversations)}, Members: members, Conversations: conversations}
}

func shareItem(share model.Share) response.ShareItem {
	return response.ShareItem{ID: share.ID, Scope: share.Scope, Token: share.Token, ShareURL: "/operations-analysis/share?token=" + share.Token, ExpiresAt: formatShareTime(share.ExpiresAt), RevokedAt: formatShareTime(share.RevokedAt), CreatedAt: share.CreatedAt.Format(time.RFC3339)}
}

func requireShareIdentity(orgID, tenantID, userID uint) error {
	if orgID == 0 || tenantID == 0 || userID == 0 {
		return errors.New("请先选择有效组织并登录")
	}
	return nil
}

func inheritedProjectName(name string) string {
	base := strings.TrimSpace(name)
	if base == "" {
		base = "分享的运营分析项目"
	}
	suffix := "（继承）"
	runes := []rune(base)
	if len(runes)+len([]rune(suffix)) > 100 {
		runes = runes[:100-len([]rune(suffix))]
	}
	return string(runes) + suffix
}

func firstImportedSession(ctx context.Context, tx *gorm.DB, projectID, userID uint) (string, string) {
	var session agentModel.AgentSession
	if err := tx.WithContext(ctx).Where("project_id = ? AND created_by = ?", projectID, userID).Order("created_at ASC").First(&session).Error; err != nil || session.SessionID == nil {
		return "", ""
	}
	var agent agentModel.Agent
	if session.AgentUUID == nil || tx.WithContext(ctx).Select("managed_role").Where("uuid = ?", *session.AgentUUID).First(&agent).Error != nil {
		return session.SessionID.String(), ""
	}
	return session.SessionID.String(), agent.ManagedRole
}

func formatShareTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format(time.RFC3339)
}

func shareString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
