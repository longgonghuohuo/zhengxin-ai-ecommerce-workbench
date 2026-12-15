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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type agentShare struct{}

// CreateShare 为某个智能体生成一条对外发布凭证。
func (s *agentShare) CreateShare(c *gin.Context, req request.CreateAgentShareRequest) (*response.AgentShareItem, error) {
	agentUUID, err := agentuuid.Parse(req.AgentUUID, "agentUUID")
	if err != nil {
		return nil, err
	}

	// 必须是能管理该智能体的人才能对外发布
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ?", agentUUID.String()).First(&agent).Error; err != nil {
		return nil, errors.New("智能体不存在")
	}
	if !orgService.Service.Organizational.CanManageOwnedResource(c, agent.OrgID, agent.CreatedBy) {
		return nil, errors.New("无权对外发布该智能体")
	}

	accessType := strings.TrimSpace(req.AccessType)
	if accessType == "" {
		accessType = model.ShareAccessPublic
	}
	if accessType != model.ShareAccessPublic && accessType != model.ShareAccessPassword {
		return nil, errors.New("非法的访问类型")
	}

	share := model.AgentShare{
		AgentUUID:  agentUUID,
		Token:      strings.ReplaceAll(uuid.NewString(), "-", ""),
		Name:       strings.TrimSpace(req.Name),
		AccessType: accessType,
		ExpiresAt:  req.ExpiresAt,
		CallLimit:  normalizeLimit(req.CallLimit),
		Enabled:    true,
		CreatedBy:  sys_utils.GetUserID(c),
		OrgID:      agent.OrgID,
	}

	if accessType == model.ShareAccessPassword {
		if strings.TrimSpace(req.Password) == "" {
			return nil, errors.New("口令访问必须设置口令")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("口令加密失败: %w", err)
		}
		share.Password = string(hash)
	}

	if err := global.GVA_DB.Create(&share).Error; err != nil {
		return nil, fmt.Errorf("创建对外发布凭证失败: %w", err)
	}

	item := s.toItem(c, &share)
	return &item, nil
}

// UpdateShare 更新凭证（访问控制 / 启停）。
func (s *agentShare) UpdateShare(c *gin.Context, req request.UpdateAgentShareRequest) error {
	share, err := s.findOwned(c, req.ID)
	if err != nil {
		return err
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.AccessType != nil {
		at := strings.TrimSpace(*req.AccessType)
		if at != model.ShareAccessPublic && at != model.ShareAccessPassword {
			return errors.New("非法的访问类型")
		}
		updates["access_type"] = at
		if at == model.ShareAccessPublic {
			updates["password"] = "" // 切回公开则清除口令
		}
	}
	if req.Password != nil {
		if strings.TrimSpace(*req.Password) == "" {
			updates["password"] = ""
		} else {
			hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("口令加密失败: %w", err)
			}
			updates["password"] = string(hash)
		}
	}
	if req.ClearExpiresAt {
		updates["expires_at"] = nil
	} else if req.ExpiresAt != nil {
		updates["expires_at"] = req.ExpiresAt
	}
	if req.ClearCallLimit {
		updates["call_limit"] = nil
	} else if req.CallLimit != nil {
		updates["call_limit"] = normalizeLimit(req.CallLimit)
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
		if *req.Enabled {
			updates["revoked_at"] = nil
		}
	}

	if len(updates) == 0 {
		return nil
	}
	return global.GVA_DB.Model(&model.AgentShare{}).Where("id = ?", share.ID).Updates(updates).Error
}

// RevokeShare 停用凭证（撤销对外链接，链接立即失效）。
func (s *agentShare) RevokeShare(c *gin.Context, id uint) error {
	share, err := s.findOwned(c, id)
	if err != nil {
		return err
	}
	now := time.Now()
	return global.GVA_DB.Model(&model.AgentShare{}).Where("id = ?", share.ID).
		Updates(map[string]any{"enabled": false, "revoked_at": &now}).Error
}

// DeleteShare 删除凭证。
func (s *agentShare) DeleteShare(c *gin.Context, id uint) error {
	share, err := s.findOwned(c, id)
	if err != nil {
		return err
	}
	return global.GVA_DB.Delete(&model.AgentShare{}, share.ID).Error
}

// ListShares 列出某智能体下「我创建的」对外发布凭证。
func (s *agentShare) ListShares(c *gin.Context, req request.AgentShareSearch) ([]response.AgentShareItem, int64, error) {
	agentUUID, err := agentuuid.Parse(req.AgentUUID, "agentUUID")
	if err != nil {
		return nil, 0, err
	}

	db := global.GVA_DB.Model(&model.AgentShare{}).
		Where("agent_uuid::text = ?", agentUUID.String()).
		Where("created_by = ?", sys_utils.GetUserID(c)).
		Where("org_id IN ?", orgService.Service.Organizational.GetOrgCompanyScopeIDs(c))

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if req.PageSize > 0 {
		db = db.Limit(req.PageSize).Offset(req.PageSize * (req.Page - 1))
	}

	var shares []model.AgentShare
	if err := db.Order("created_at DESC").Find(&shares).Error; err != nil {
		return nil, 0, err
	}

	list := make([]response.AgentShareItem, 0, len(shares))
	for i := range shares {
		list = append(list, s.toItem(c, &shares[i]))
	}
	return list, total, nil
}

// ResolvePublicAgent 解析对外访问凭证 -> 目标 Agent。
// shareCode 既支持新的对外发布 token，也兼容旧的「Agent UUID + is_public」直链。
// 仅校验启用/撤销/过期（不校验口令、不消耗次数），用于 getAgentInfo 渲染口令门。
func (s *agentShare) ResolvePublicAgent(shareCode string) (*model.AgentShare, *model.Agent, error) {
	code := strings.TrimSpace(shareCode)
	if code == "" {
		return nil, nil, errors.New("分享码不能为空")
	}

	// 1) 优先按对外发布 token 解析
	var share model.AgentShare
	if err := global.GVA_DB.Where("token = ?", code).First(&share).Error; err == nil {
		if share.IsRevoked() {
			return nil, nil, errors.New("该分享链接已停用")
		}
		if share.IsExpired() {
			return nil, nil, errors.New("该分享链接已过期")
		}
		agent, err := s.loadAgent(share.AgentUUID.String())
		if err != nil {
			return nil, nil, err
		}
		return &share, agent, nil
	}

	// 2) 兼容旧链路：Agent UUID + is_public
	shareUUID, err := agentuuid.Parse(code, "shareCode")
	if err != nil {
		return nil, nil, errors.New("分享链接无效")
	}
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ? AND is_public = ?", shareUUID.String(), true).
		Preload("LLM").First(&agent).Error; err != nil {
		return nil, nil, errors.New("Agent不存在或未开放公开访问")
	}
	fillAgentModelConfig(&agent)
	fillModelCapabilities(agent.LLM)
	return nil, &agent, nil
}

// ValidateAccess 完整访问校验（含口令）。createSession / 口令门用。
// 通过返回 (share, agent)；share 可能为 nil（旧 UUID 直链）。
func (s *agentShare) ValidateAccess(shareCode, password string) (*model.AgentShare, *model.Agent, error) {
	share, agent, err := s.ResolvePublicAgent(shareCode)
	if err != nil {
		return nil, nil, err
	}
	if share == nil {
		return nil, agent, nil // 旧直链无访问控制
	}
	if share.ReachedLimit() {
		return nil, nil, errors.New("该分享链接调用次数已达上限")
	}
	if share.RequirePassword() {
		if strings.TrimSpace(password) == "" {
			return nil, nil, errors.New("请输入访问口令")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(share.Password), []byte(password)); err != nil {
			return nil, nil, errors.New("访问口令不正确")
		}
	}
	return share, agent, nil
}

// ConsumeCall 原子消费一次调用额度（达上限拒绝）。每次对外对话调用一次。
func (s *agentShare) ConsumeCall(shareID uint) error {
	res := global.GVA_DB.Model(&model.AgentShare{}).
		Where("id = ?", shareID).
		Where("call_limit IS NULL OR call_limit <= 0 OR usage_count < call_limit").
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1"))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("该分享链接调用次数已达上限")
	}
	return nil
}

// GetShareByToken 取启用中的凭证（落 session.share_id 用）。
func (s *agentShare) GetShareByToken(token string) (*model.AgentShare, error) {
	var share model.AgentShare
	if err := global.GVA_DB.Where("token = ?", strings.TrimSpace(token)).First(&share).Error; err != nil {
		return nil, err
	}
	return &share, nil
}

func (s *agentShare) findOwned(c *gin.Context, id uint) (*model.AgentShare, error) {
	var share model.AgentShare
	if err := global.GVA_DB.Where("id = ? AND created_by = ?", id, sys_utils.GetUserID(c)).
		Where("org_id IN ?", orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)).
		First(&share).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("分享凭证不存在或无权操作")
		}
		return nil, err
	}
	return &share, nil
}

func (s *agentShare) loadAgent(agentUUID string) (*model.Agent, error) {
	var agent model.Agent
	if err := global.GVA_DB.Where("uuid::text = ?", agentUUID).
		Preload("LLM").Preload("KBs").Preload("McpServers").First(&agent).Error; err != nil {
		return nil, errors.New("智能体不存在")
	}
	fillAgentModelConfig(&agent)
	fillModelCapabilities(agent.LLM)
	return &agent, nil
}

func (s *agentShare) toItem(c *gin.Context, share *model.AgentShare) response.AgentShareItem {
	item := response.AgentShareItem{
		ID:          share.ID,
		AgentUUID:   share.AgentUUID.String(),
		Token:       share.Token,
		ShareURL:    s.buildShareURL(c, share.Token),
		Name:        share.Name,
		AccessType:  share.AccessType,
		HasPassword: share.Password != "",
		CallLimit:   share.CallLimit,
		UsageCount:  share.UsageCount,
		Enabled:     share.Enabled,
		Status:      shareStatus(share),
		CreatedBy:   share.CreatedBy,
		CreatedAt:   share.CreatedAt.Format("2006-01-02 15:04:05"),
	}
	item.EmbedCode = buildEmbedCode(item.ShareURL)
	if share.ExpiresAt != nil {
		item.ExpiresAt = share.ExpiresAt.Format("2006-01-02 15:04:05")
	}
	if share.RevokedAt != nil {
		item.RevokedAt = share.RevokedAt.Format("2006-01-02 15:04:05")
	}
	return item
}

func (s *agentShare) buildShareURL(c *gin.Context, token string) string {
	return fmt.Sprintf("%s/agent/share?code=%s", resolveOrigin(c), token)
}

func shareStatus(share *model.AgentShare) string {
	switch {
	case share.IsRevoked():
		return "disabled"
	case share.IsExpired():
		return "expired"
	case share.ReachedLimit():
		return "exhausted"
	default:
		return "active"
	}
}

func buildEmbedCode(shareURL string) string {
	return fmt.Sprintf(`<iframe src="%s" width="400" height="640" frameborder="0" style="border:1px solid #eee;border-radius:12px"></iframe>`, shareURL)
}

func normalizeLimit(limit *int) *int {
	if limit == nil || *limit <= 0 {
		return nil
	}
	return limit
}

// resolveOrigin 复用与会话分享一致的来源推断逻辑。
func resolveOrigin(c *gin.Context) string {
	if origin := strings.TrimSpace(c.GetHeader("Origin")); origin != "" {
		return strings.TrimRight(origin, "/")
	}
	if referer := strings.TrimSpace(c.GetHeader("Referer")); referer != "" {
		if parsed, err := url.Parse(referer); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			return fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
		}
	}
	scheme := c.GetHeader("X-Forwarded-Proto")
	host := c.GetHeader("X-Forwarded-Host")
	if scheme == "" {
		if c.Request != nil && c.Request.TLS != nil {
			scheme = "https"
		} else {
			scheme = "http"
		}
	}
	if host == "" && c.Request != nil {
		host = c.Request.Host
	}
	return fmt.Sprintf("%s://%s", scheme, host)
}
