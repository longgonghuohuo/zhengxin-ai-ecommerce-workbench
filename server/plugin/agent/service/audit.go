package service

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"gorm.io/gorm"
)

type auditService struct{}

type sessionAuditRow struct {
	SessionID    string    `gorm:"column:session_id"`
	Title        *string   `gorm:"column:title"`
	AgentUUID    *string   `gorm:"column:agent_uuid"`
	AgentName    *string   `gorm:"column:agent_name"`
	AgentAvatar  *string   `gorm:"column:agent_avatar"`
	CreatedBy    *uint     `gorm:"column:created_by"`
	CreatorName  *string   `gorm:"column:creator_name"`
	OrgID        *uint     `gorm:"column:org_id"`
	MessageCount int64     `gorm:"column:message_count"`
	ShareCount   int64     `gorm:"column:share_count"`
	IsPinned     bool      `gorm:"column:is_pinned"`
	IsDebug      bool      `gorm:"column:is_debug"`
	IsAnonymous  bool      `gorm:"column:is_anonymous"`
	EndUserID    *string   `gorm:"column:end_user_id"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

type sessionShareRow struct {
	ID           uint       `gorm:"column:id"`
	SessionID    string     `gorm:"column:session_id"`
	Title        *string    `gorm:"column:title"`
	AgentUUID    *string    `gorm:"column:agent_uuid"`
	AgentName    *string    `gorm:"column:agent_name"`
	AgentAvatar  *string    `gorm:"column:agent_avatar"`
	Token        string     `gorm:"column:token"`
	ShareType    string     `gorm:"column:share_type"`
	CreatedBy    uint       `gorm:"column:created_by"`
	CreatorName  *string    `gorm:"column:creator_name"`
	ViewCount    int64      `gorm:"column:view_count"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	ExpiresAt    *time.Time `gorm:"column:expires_at"`
	RevokedAt    *time.Time `gorm:"column:revoked_at"`
	LastViewedAt *time.Time `gorm:"column:last_viewed_at"`
}

var Audit = new(auditService)

func (s *auditService) buildAuditBaseQuery(c *gin.Context) (*gorm.DB, error) {
	if !orgService.Service.Organizational.CanAuditConversations(c) {
		return nil, errors.New("当前角色无会话审计权限")
	}

	tenantID := sys_utils.GetTenantId(c)
	if tenantID == 0 {
		return nil, errors.New("缺少企业上下文")
	}

	db := global.GVA_DB.Table("agent_sessions AS s").
		Joins("LEFT JOIN agents AS a ON a.uuid::text = s.agent_uuid::text").
		Joins("LEFT JOIN sys_users AS u ON u.id = s.created_by").
		Where("s.deleted_at IS NULL").
		Where("s.tenant_id = ?", tenantID)

	userIDs, ok := orgService.Service.Organizational.GetAccessibleUserIDs(c)
	if !ok {
		return nil, errors.New("获取可审计成员范围失败")
	}
	if userIDs != nil {
		if len(userIDs) == 0 {
			return nil, errors.New("当前无可审计成员范围")
		}
		// 普通会话按「会话创建者」归属；对外匿名会话无创建者，按「Agent 拥有者」归属，
		// 这样对外发布的外部对话也能在所属成员的审计范围内被查到。
		db = db.Where(
			"(s.is_anonymous = false AND s.created_by IN ?) OR (s.is_anonymous = true AND a.created_by IN ?)",
			userIDs, userIDs,
		)
	}

	return db, nil
}

func (s *auditService) buildShareBaseQuery(c *gin.Context) (*gorm.DB, error) {
	if !orgService.Service.Organizational.CanAuditConversations(c) {
		return nil, errors.New("当前角色无会话审计权限")
	}

	tenantID := sys_utils.GetTenantId(c)
	if tenantID == 0 {
		return nil, errors.New("缺少企业上下文")
	}

	db := global.GVA_DB.Table("agent_session_share AS sh").
		Joins("JOIN agent_sessions AS s ON s.session_id::text = sh.session_id::text").
		Joins("LEFT JOIN agents AS a ON a.uuid::text = s.agent_uuid::text").
		Joins("LEFT JOIN sys_users AS u ON u.id = sh.created_by").
		Where("sh.deleted_at IS NULL").
		Where("s.deleted_at IS NULL").
		Where("sh.tenant_id = ? AND s.tenant_id = ?", tenantID, tenantID).
		Where("s.is_anonymous = ?", false)

	userIDs, ok := orgService.Service.Organizational.GetAccessibleUserIDs(c)
	if !ok {
		return nil, errors.New("获取可审计成员范围失败")
	}
	if userIDs != nil {
		if len(userIDs) == 0 {
			return nil, errors.New("当前无可审计成员范围")
		}
		db = db.Where("s.created_by IN ?", userIDs)
	}

	return db, nil
}

func (s *auditService) buildMyShareBaseQuery(c *gin.Context) *gorm.DB {
	return global.GVA_DB.Table("agent_session_share AS sh").
		Joins("JOIN agent_sessions AS s ON s.session_id::text = sh.session_id::text").
		Joins("LEFT JOIN agents AS a ON a.uuid::text = s.agent_uuid::text").
		Joins("LEFT JOIN sys_users AS u ON u.id = sh.created_by").
		Where("sh.deleted_at IS NULL").
		Where("s.deleted_at IS NULL").
		Where("sh.tenant_id = ? AND s.tenant_id = ?", sys_utils.GetTenantId(c), sys_utils.GetTenantId(c)).
		Where("s.is_anonymous = ?", false).
		Where("sh.created_by = ?", sys_utils.GetUserID(c))
}

func (s *auditService) GetSessionAuditList(c *gin.Context, req agentRequest.SessionAuditSearch) (list []agentResponse.SessionAuditItem, total int64, err error) {
	db, err := s.buildAuditBaseQuery(c)
	if err != nil {
		return nil, 0, err
	}

	if req.StartCreatedAt != nil {
		db = db.Where("s.created_at >= ?", *req.StartCreatedAt)
	}
	if req.EndCreatedAt != nil {
		db = db.Where("s.created_at <= ?", *req.EndCreatedAt)
	}
	if req.AgentUUID != nil && strings.TrimSpace(*req.AgentUUID) != "" {
		parsedAgentUUID, parseErr := agentuuid.Parse(strings.TrimSpace(*req.AgentUUID), "agentUUID")
		if parseErr != nil {
			return nil, 0, parseErr
		}
		db = db.Where("s.agent_uuid::text = ?", parsedAgentUUID.String())
	}
	if req.UserID != nil {
		db = db.Where("s.created_by = ?", *req.UserID)
	}
	switch strings.ToLower(strings.TrimSpace(req.Scope)) {
	case "internal":
		db = db.Where("s.is_anonymous = ?", false)
	case "external":
		db = db.Where("s.is_anonymous = ?", true)
	}
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		likeKeyword := "%" + keyword + "%"
		db = db.Where(
			"(COALESCE(s.title, '') ILIKE ? OR COALESCE(a.name, '') ILIKE ? OR COALESCE(u.nick_name, '') ILIKE ?)",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.PageSize > 0 {
		db = db.Limit(req.PageSize).Offset(req.PageSize * (req.Page - 1))
	}

	var rows []sessionAuditRow
	err = db.Select(`
		s.session_id::text AS session_id,
		s.title,
		s.agent_uuid::text AS agent_uuid,
		s.created_by,
		s.is_pinned,
		s.is_debug,
		s.is_anonymous,
		s.end_user_id,
		s.created_at,
		s.updated_at,
		a.org_id,
		a.name AS agent_name,
		a.avatar AS agent_avatar,
		u.nick_name AS creator_name,
		(SELECT COUNT(1) FROM agent_message AS m WHERE m.session_id = s.session_id AND m.deleted_at IS NULL) AS message_count,
		(SELECT COUNT(1) FROM agent_session_share AS sh WHERE sh.session_id = s.session_id AND sh.deleted_at IS NULL AND sh.revoked_at IS NULL) AS share_count
	`).Order("s.updated_at DESC").Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	list = make([]agentResponse.SessionAuditItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, agentResponse.SessionAuditItem{
			SessionID:    row.SessionID,
			Title:        stringValue(row.Title),
			AgentUUID:    stringValue(row.AgentUUID),
			AgentName:    stringValue(row.AgentName),
			AgentAvatar:  stringValue(row.AgentAvatar),
			CreatedBy:    row.CreatedBy,
			CreatorName:  stringValue(row.CreatorName),
			OrgID:        row.OrgID,
			MessageCount: row.MessageCount,
			ShareCount:   row.ShareCount,
			IsPinned:     row.IsPinned,
			IsDebug:      row.IsDebug,
			IsAnonymous:  row.IsAnonymous,
			EndUserID:    stringValue(row.EndUserID),
			CreatedAt:    row.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    row.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return list, total, nil
}

func (s *auditService) GetSessionAuditDetail(c *gin.Context, sessionID string) (*agentResponse.SessionAuditDetail, error) {
	db, err := s.buildAuditBaseQuery(c)
	if err != nil {
		return nil, err
	}

	var row sessionAuditRow
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	err = db.Select(`
		s.session_id::text AS session_id,
		s.title,
		s.agent_uuid::text AS agent_uuid,
		s.created_by,
		s.is_pinned,
		s.is_debug,
		s.is_anonymous,
		s.end_user_id,
		s.created_at,
		s.updated_at,
		a.org_id,
		a.name AS agent_name,
		a.avatar AS agent_avatar,
		u.nick_name AS creator_name,
		0 AS message_count,
		0 AS share_count
		`).Where("s.session_id::text = ?", sessionUUID.String()).Scan(&row).Error
	if err != nil {
		return nil, err
	}
	if row.SessionID == "" {
		return nil, errors.New("会话不存在或无权审计")
	}

	var messages []agentModel.AgentMessage
	if err := global.GVA_DB.Where("session_id::text = ?", sessionUUID.String()).Order("created_at ASC").Find(&messages).Error; err != nil {
		return nil, err
	}

	shares, _, err := s.GetSessionShareList(c, agentRequest.SessionShareSearch{
		SessionID: &sessionID,
	})
	if err != nil {
		return nil, err
	}

	return &agentResponse.SessionAuditDetail{
		SessionID:   row.SessionID,
		Title:       stringValue(row.Title),
		AgentUUID:   stringValue(row.AgentUUID),
		AgentName:   stringValue(row.AgentName),
		AgentAvatar: stringValue(row.AgentAvatar),
		CreatedBy:   row.CreatedBy,
		CreatorName: stringValue(row.CreatorName),
		OrgID:       row.OrgID,
		IsPinned:    row.IsPinned,
		IsDebug:     row.IsDebug,
		IsAnonymous: row.IsAnonymous,
		EndUserID:   stringValue(row.EndUserID),
		CreatedAt:   row.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:   row.UpdatedAt.Format("2006-01-02 15:04:05"),
		Messages:    messages,
		Shares:      shares,
	}, nil
}

func (s *auditService) CreateSessionShare(c *gin.Context, req agentRequest.SessionShareCreateRequest) (*agentResponse.SessionShareItem, error) {
	session, err := s.getShareableSession(c, req.SessionID)
	if err != nil {
		return nil, err
	}
	if session.SessionID == nil || *session.SessionID == uuid.Nil {
		return nil, errors.New("会话不存在或不可分享")
	}

	expiresInDays := 7
	if req.ExpiresInDays != nil && *req.ExpiresInDays > 0 {
		expiresInDays = *req.ExpiresInDays
	}

	shareType := strings.TrimSpace(req.ShareType)
	if shareType == "" {
		shareType = "live"
	}

	token := strings.ReplaceAll(uuid.NewString(), "-", "")
	expiresAt := time.Now().Add(time.Duration(expiresInDays) * 24 * time.Hour)
	share := agentModel.AgentSessionShare{
		SessionID: *session.SessionID,
		Token:     token,
		CreatedBy: sys_utils.GetUserID(c),
		TenantID:  session.TenantID,
		ShareType: shareType,
		ExpiresAt: &expiresAt,
	}

	if err := global.GVA_DB.Create(&share).Error; err != nil {
		return nil, err
	}

	return &agentResponse.SessionShareItem{
		ID:           share.ID,
		SessionID:    share.SessionID.String(),
		Title:        "",
		AgentUUID:    agentuuid.String(session.AgentUUID),
		AgentName:    "",
		AgentAvatar:  "",
		Token:        share.Token,
		ShareURL:     s.buildShareURL(c, share.Token),
		ShareType:    share.ShareType,
		CreatedBy:    share.CreatedBy,
		CreatorName:  "",
		ViewCount:    share.ViewCount,
		CreatedAt:    share.CreatedAt.Format("2006-01-02 15:04:05"),
		ExpiresAt:    formatOptionalTime(share.ExpiresAt),
		RevokedAt:    "",
		LastViewedAt: "",
	}, nil
}

func (s *auditService) GetSessionShareList(c *gin.Context, req agentRequest.SessionShareSearch) (list []agentResponse.SessionShareItem, total int64, err error) {
	db, err := s.buildShareBaseQuery(c)
	if err != nil {
		return nil, 0, err
	}

	return s.listSessionShares(c, db, req)
}

func (s *auditService) GetMySessionShareList(c *gin.Context, req agentRequest.SessionShareSearch) (list []agentResponse.SessionShareItem, total int64, err error) {
	return s.listSessionShares(c, s.buildMyShareBaseQuery(c), req)
}

// GetAgentSessionShareList 按单个智能体返回分享记录（嵌入智能体编辑页用）。
// 角色感知：组织管理员（可审计会话）看本组织可见成员的全部分享；普通成员只看自己的分享。
// 必须传 agentUUID，避免越权拉取全量分享。
func (s *auditService) GetAgentSessionShareList(c *gin.Context, req agentRequest.SessionShareSearch) (list []agentResponse.SessionShareItem, total int64, err error) {
	if req.AgentUUID == nil || strings.TrimSpace(*req.AgentUUID) == "" {
		return nil, 0, errors.New("缺少 agentUUID")
	}

	var db *gorm.DB
	if orgService.Service.Organizational.CanAuditConversations(c) {
		db, err = s.buildShareBaseQuery(c)
		if err != nil {
			return nil, 0, err
		}
	} else {
		db = s.buildMyShareBaseQuery(c)
	}

	return s.listSessionShares(c, db, req)
}

// RevokeAgentSessionShare 角色感知撤销：组织管理员可撤销本组织成员的分享，普通成员只能撤销自己的。
func (s *auditService) RevokeAgentSessionShare(c *gin.Context, id uint) error {
	if orgService.Service.Organizational.CanAuditConversations(c) {
		return s.RevokeSessionShare(c, id)
	}
	return s.RevokeMySessionShare(c, id)
}

func (s *auditService) listSessionShares(c *gin.Context, db *gorm.DB, req agentRequest.SessionShareSearch) (list []agentResponse.SessionShareItem, total int64, err error) {
	if keyword := strings.TrimSpace(req.Keyword); keyword != "" {
		likeKeyword := "%" + keyword + "%"
		db = db.Where(
			"(COALESCE(s.title, '') ILIKE ? OR COALESCE(a.name, '') ILIKE ? OR COALESCE(u.nick_name, '') ILIKE ?)",
			likeKeyword,
			likeKeyword,
			likeKeyword,
		)
	}

	if req.SessionID != nil && strings.TrimSpace(*req.SessionID) != "" {
		parsedSessionUUID, parseErr := agentuuid.Parse(strings.TrimSpace(*req.SessionID), "sessionID")
		if parseErr != nil {
			return nil, 0, parseErr
		}
		db = db.Where("sh.session_id::text = ?", parsedSessionUUID.String())
	}

	if req.AgentUUID != nil && strings.TrimSpace(*req.AgentUUID) != "" {
		parsedAgentUUID, parseErr := agentuuid.Parse(strings.TrimSpace(*req.AgentUUID), "agentUUID")
		if parseErr != nil {
			return nil, 0, parseErr
		}
		db = db.Where("s.agent_uuid::text = ?", parsedAgentUUID.String())
	}

	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if req.PageSize > 0 {
		db = db.Limit(req.PageSize).Offset(req.PageSize * (req.Page - 1))
	}

	var rows []sessionShareRow
	err = db.Select(`
		sh.id,
		sh.session_id::text AS session_id,
		s.title,
		s.agent_uuid::text AS agent_uuid,
		a.name AS agent_name,
		a.avatar AS agent_avatar,
		sh.token,
		sh.share_type,
		sh.created_by,
		sh.view_count,
		sh.created_at,
		sh.expires_at,
		sh.revoked_at,
		sh.last_viewed_at,
		u.nick_name AS creator_name
	`).Order("sh.created_at DESC").Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	list = make([]agentResponse.SessionShareItem, 0, len(rows))
	for _, row := range rows {
		list = append(list, agentResponse.SessionShareItem{
			ID:           row.ID,
			SessionID:    row.SessionID,
			Title:        stringValue(row.Title),
			AgentUUID:    stringValue(row.AgentUUID),
			AgentName:    stringValue(row.AgentName),
			AgentAvatar:  stringValue(row.AgentAvatar),
			Token:        row.Token,
			ShareURL:     s.buildShareURL(c, row.Token),
			ShareType:    row.ShareType,
			CreatedBy:    row.CreatedBy,
			CreatorName:  stringValue(row.CreatorName),
			ViewCount:    row.ViewCount,
			CreatedAt:    row.CreatedAt.Format("2006-01-02 15:04:05"),
			ExpiresAt:    formatOptionalTime(row.ExpiresAt),
			RevokedAt:    formatOptionalTime(row.RevokedAt),
			LastViewedAt: formatOptionalTime(row.LastViewedAt),
		})
	}

	return list, total, nil
}

func (s *auditService) RevokeSessionShare(c *gin.Context, id uint) error {
	db, err := s.buildShareBaseQuery(c)
	if err != nil {
		return err
	}

	var share agentModel.AgentSessionShare
	if err := db.Where("sh.id = ?", id).First(&share).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分享记录不存在或无权访问")
		}
		return err
	}

	now := time.Now()
	return global.GVA_DB.Model(&agentModel.AgentSessionShare{}).
		Where("id = ? AND tenant_id = ?", id, sys_utils.GetTenantId(c)).
		Update("revoked_at", &now).Error
}

func (s *auditService) RevokeMySessionShare(c *gin.Context, id uint) error {
	db := s.buildMyShareBaseQuery(c)

	var share agentModel.AgentSessionShare
	if err := db.Where("sh.id = ?", id).First(&share).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("分享记录不存在或无权访问")
		}
		return err
	}

	now := time.Now()
	return global.GVA_DB.Model(&agentModel.AgentSessionShare{}).
		Where("id = ? AND tenant_id = ?", id, sys_utils.GetTenantId(c)).
		Update("revoked_at", &now).Error
}

func (s *auditService) getShareableSession(c *gin.Context, sessionID string) (*agentModel.AgentSession, error) {
	session, err := AgentSession.GetAccessibleSession(c, sessionID)
	if err == nil {
		return &session, nil
	}

	detail, detailErr := s.GetSessionAuditDetail(c, sessionID)
	if detailErr != nil {
		return nil, detailErr
	}

	sessionUUID, parseErr := uuid.Parse(detail.SessionID)
	if parseErr != nil {
		return nil, parseErr
	}

	agentUUID, parseErr := agentuuid.Parse(detail.AgentUUID, "agentUUID")
	if parseErr != nil {
		return nil, parseErr
	}
	return &agentModel.AgentSession{
		SessionID: &sessionUUID,
		CreatedBy: detail.CreatedBy,
		AgentUUID: &agentUUID,
		TenantID:  sys_utils.Pointer(sys_utils.GetTenantId(c)),
		OrgID:     detail.OrgID,
	}, nil
}

func (s *auditService) buildShareURL(c *gin.Context, token string) string {
	if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
		return fmt.Sprintf("%s/agent/shared?token=%s", strings.TrimRight(origin, "/"), token)
	}

	if referer := strings.TrimSpace(c.GetHeader("Referer")); referer != "" {
		if parsed, err := url.Parse(referer); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			return fmt.Sprintf("%s://%s/agent/shared?token=%s", parsed.Scheme, parsed.Host, token)
		}
	}

	scheme := c.GetHeader("X-Forwarded-Proto")
	host := c.GetHeader("X-Forwarded-Host")
	if scheme == "" {
		if c.Request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	if host == "" {
		host = c.Request.Host
	}
	return fmt.Sprintf("%s://%s/agent/shared?token=%s", scheme, host, token)
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func formatOptionalTime(value *time.Time) string {
	if value == nil || value.IsZero() {
		return ""
	}
	return value.Format("2006-01-02 15:04:05")
}
