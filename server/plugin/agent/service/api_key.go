package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ApiKeyService struct{}

var ApiKey = new(ApiKeyService)

// generateApiKey 生成API密钥，格式为 nuwa-xxxxxxxxxx
func (s *ApiKeyService) generateApiKey() (string, error) {
	// 生成16字节随机数据
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("生成API密钥随机数失败: %w", err)
	}

	// 转换为十六进制字符串
	randomStr := hex.EncodeToString(bytes)

	// 返回格式化的API密钥
	return fmt.Sprintf("nuwa-%s", randomStr), nil
}

// CreateApiKey 创建API密钥
func (s *ApiKeyService) CreateApiKey(ctx context.Context, req request.CreateApiKeyRequest, userID, tenantID, orgID uint) (response.CreateApiKeyResponse, error) {
	if userID == 0 || tenantID == 0 || orgID == 0 {
		return response.CreateApiKeyResponse{}, errors.New("缺少企业用户上下文")
	}
	for _, id := range req.AllowedAgents {
		if err := Service.ManagedAgent.RejectExternalUse(ctx, id.String()); err != nil {
			return response.CreateApiKeyResponse{}, err
		}
	}
	// 生成API密钥
	apiKey, err := s.generateApiKey()
	if err != nil {
		return response.CreateApiKeyResponse{}, err
	}

	// 创建数据库记录
	apiKeyModel := model.AgentApiKey{
		Name:        req.Name,
		Key:         apiKey,
		Description: req.Description,
		TenantID:    tenantID,
		OrgID:       orgID,
		CreatedBy:   userID,
		IsActive:    true,
	}

	// 设置允许的Agent列表
	apiKeyModel.SetAllowedAgentUUIDs(req.AllowedAgents)

	// 保存到数据库
	if err := global.GVA_DB.Create(&apiKeyModel).Error; err != nil {
		global.GVA_LOG.Error("创建API密钥失败", zap.Error(err))
		return response.CreateApiKeyResponse{}, err
	}

	// 缓存到Redis
	s.cacheApiKey(apiKeyModel)

	return response.ToCreateApiKeyResponse(apiKeyModel), nil
}

// GetApiKeyList 获取API密钥列表
func (s *ApiKeyService) GetApiKeyList(ctx context.Context, req request.GetApiKeysRequest, tenantID uint) (response.GetApiKeysResponse, error) {
	var apiKeys []model.AgentApiKey

	db := global.GVA_DB.Model(&model.AgentApiKey{}).Where("tenant_id = ?", tenantID)

	// 添加查询条件
	if req.Name != "" {
		db = db.Where("name LIKE ?", "%"+req.Name+"%")
	}
	if req.IsActive != nil {
		db = db.Where("is_active = ?", *req.IsActive)
	}

	if err := db.Order("created_at DESC").Find(&apiKeys).Error; err != nil {
		return response.GetApiKeysResponse{}, err
	}

	if req.RestrictVisibleAgents {
		apiKeys = s.filterApiKeysByVisibleAgents(apiKeys, req.VisibleAgentUUIDs)
	}

	total := int64(len(apiKeys))
	offset := (req.Page - 1) * req.PageSize
	if offset > len(apiKeys) {
		apiKeys = []model.AgentApiKey{}
	} else if req.PageSize > 0 {
		end := offset + req.PageSize
		if end > len(apiKeys) {
			end = len(apiKeys)
		}
		apiKeys = apiKeys[offset:end]
	}

	// 转换响应
	apiKeyResponses := make([]response.ApiKeyResponse, len(apiKeys))
	for i, apiKey := range apiKeys {
		apiKeyResponses[i] = response.ToApiKeyResponse(apiKey)
	}

	return response.GetApiKeysResponse{
		List:     apiKeyResponses,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// UpdateApiKey 更新API密钥
func (s *ApiKeyService) UpdateApiKey(ctx context.Context, req request.UpdateApiKeyRequest, tenantID uint) error {
	var apiKey model.AgentApiKey
	if err := global.GVA_DB.Where("id = ? AND tenant_id = ?", req.ID, tenantID).First(&apiKey).Error; err != nil {
		return err
	}

	// 更新字段
	apiKey.Name = req.Name
	apiKey.Description = req.Description
	apiKey.IsActive = req.IsActive

	if err := global.GVA_DB.Save(&apiKey).Error; err != nil {
		return err
	}

	// 更新Redis缓存
	s.cacheApiKey(apiKey)

	return nil
}

// DeleteApiKey 删除API密钥
func (s *ApiKeyService) DeleteApiKey(ctx context.Context, id, tenantID uint) error {
	var apiKey model.AgentApiKey
	if err := global.GVA_DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&apiKey).Error; err != nil {
		return err
	}

	// 从数据库删除
	if err := global.GVA_DB.Delete(&apiKey).Error; err != nil {
		return err
	}

	// 从Redis删除缓存
	s.removeCacheApiKey(apiKey.Key)

	return nil
}

// ValidateApiKey 验证API密钥并返回允许的Agent列表
func (s *ApiKeyService) ValidateApiKey(ctx context.Context, key string) ([]uuid.UUID, error) {
	// 每次查库校验企业状态，确保暂停企业后 API Key 立即失效；缓存只作写穿预热，不作为授权事实源。
	var apiKey model.AgentApiKey
	if err := global.GVA_DB.Where("key = ? AND is_active = ?", key, true).
		Where("tenant_id IN (SELECT id FROM org_tenants WHERE deleted_at IS NULL AND status = ?)", "active").
		First(&apiKey).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("无效的API密钥")
		}
		return nil, err
	}

	// 更新使用统计
	go s.updateUsageStats(apiKey.ID)

	// 获取允许的Agent列表
	allowedAgents, err := apiKey.GetAllowedAgentUUIDs()
	if err != nil {
		return nil, err
	}

	// 缓存到Redis
	s.cacheApiKey(apiKey)

	return allowedAgents, nil
}

// cacheApiKey 缓存API密钥到Redis
func (s *ApiKeyService) cacheApiKey(apiKey model.AgentApiKey) {
	if global.GVA_REDIS == nil {
		return
	}

	allowedAgents, err := apiKey.GetAllowedAgentUUIDs()
	if err != nil {
		global.GVA_LOG.Error("解析允许的Agent列表失败", zap.Error(err))
		return
	}

	// 将UUID列表转换为字符串列表进行缓存
	agentStrs := make([]string, len(allowedAgents))
	for i, agent := range allowedAgents {
		agentStrs[i] = agent.String()
	}

	cacheKey := fmt.Sprintf("agent:api_key:%s", apiKey.Key)

	// 缓存1小时
	if err := global.GVA_REDIS.Set(context.Background(), cacheKey, agentStrs, time.Hour).Err(); err != nil {
		global.GVA_LOG.Error("缓存API密钥失败", zap.Error(err))
	}
}

func (s *ApiKeyService) GetApiKeyByID(ctx context.Context, id, tenantID uint) (model.AgentApiKey, error) {
	var apiKey model.AgentApiKey
	if err := global.GVA_DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&apiKey).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return apiKey, fmt.Errorf("API密钥不存在")
		}
		return apiKey, err
	}
	return apiKey, nil
}

// ValidateAgentAccessForAPIKey 校验当前用户对绑定的所有Agent均有访问权限
func (s *ApiKeyService) ValidateAgentAccessForAPIKey(c *gin.Context, allowedAgents []uuid.UUID) error {
	for _, agentUUID := range allowedAgents {
		if err := Service.ManagedAgent.RejectExternalUse(c.Request.Context(), agentUUID.String()); err != nil {
			return err
		}
		if err := Agent.EnsureAgentAccess(c, agentUUID.String()); err != nil {
			return err
		}
	}
	return nil
}

// EnsureApiKeyManageable 校验当前用户是否可管理指定API密钥：超管放行，否则须对密钥绑定的全部Agent有访问权限
func (s *ApiKeyService) EnsureApiKeyManageable(c *gin.Context, id uint) error {
	apiKey, err := s.GetApiKeyByID(c.Request.Context(), id, sys_utils.GetTenantId(c))
	if err != nil {
		return err
	}

	allowedAgents, err := apiKey.GetAllowedAgentUUIDs()
	if err != nil {
		return err
	}
	if len(allowedAgents) == 0 {
		return fmt.Errorf("API密钥未绑定可管理的Agent")
	}

	return s.ValidateAgentAccessForAPIKey(c, allowedAgents)
}

func (s *ApiKeyService) filterApiKeysByVisibleAgents(apiKeys []model.AgentApiKey, visibleAgentUUIDs []uuid.UUID) []model.AgentApiKey {
	if len(visibleAgentUUIDs) == 0 {
		return []model.AgentApiKey{}
	}

	visibleSet := make(map[uuid.UUID]struct{}, len(visibleAgentUUIDs))
	for _, agentUUID := range visibleAgentUUIDs {
		visibleSet[agentUUID] = struct{}{}
	}

	filtered := make([]model.AgentApiKey, 0, len(apiKeys))
	for _, apiKey := range apiKeys {
		allowedAgents, err := apiKey.GetAllowedAgentUUIDs()
		if err != nil || len(allowedAgents) == 0 {
			continue
		}

		allVisible := true
		for _, agentUUID := range allowedAgents {
			if _, ok := visibleSet[agentUUID]; !ok {
				allVisible = false
				break
			}
		}

		if allVisible {
			filtered = append(filtered, apiKey)
		}
	}

	return filtered
}

// getCachedApiKey 从Redis获取缓存的API密钥
func (s *ApiKeyService) getCachedApiKey(key string) ([]uuid.UUID, bool) {
	if global.GVA_REDIS == nil {
		return nil, false
	}

	cacheKey := fmt.Sprintf("agent:api_key:%s", key)

	var agentStrs []string
	if err := global.GVA_REDIS.Get(context.Background(), cacheKey).Scan(&agentStrs); err != nil {
		return nil, false
	}

	// 转换字符串列表为UUID列表
	allowedAgents := make([]uuid.UUID, len(agentStrs))
	for i, agentStr := range agentStrs {
		if agent, err := uuid.Parse(agentStr); err == nil {
			allowedAgents[i] = agent
		}
	}

	return allowedAgents, true
}

// removeCacheApiKey 从Redis删除缓存的API密钥
func (s *ApiKeyService) removeCacheApiKey(key string) {
	if global.GVA_REDIS == nil {
		return
	}

	cacheKey := fmt.Sprintf("agent:api_key:%s", key)
	global.GVA_REDIS.Del(context.Background(), cacheKey)
}

// updateUsageStats 更新使用统计
func (s *ApiKeyService) updateUsageStats(id uint) {
	now := time.Now()
	global.GVA_DB.Model(&model.AgentApiKey{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"usage_count":  gorm.Expr("usage_count + 1"),
			"last_used_at": now,
		})
}
