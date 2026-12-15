package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	pluginutils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"gorm.io/gorm"
)

type ProviderService struct{}

// CreateProvider 创建服务商（仅允许创建自定义类型）
func (s *ProviderService) CreateProvider(ctx context.Context, provider *model.ModelProvider) error {
	// 只允许创建自定义类型的服务商
	if provider.Type != "custom" {
		return errors.New("只能创建自定义类型的服务商")
	}
	if model.RelayReadsEnforced() {
		return errors.New("此版本不支持添加自定义服务商，对话、图片和视频模型请在 MuskLove AI 下配置")
	}

	// 检查名称是否重复
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.ModelProvider{}).
		Where("name = ?", provider.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("服务商名称已存在")
	}

	// 自定义类型不是系统预置
	provider.IsSystem = false

	return global.GVA_DB.WithContext(ctx).Create(provider).Error
}

// UpdateProvider 更新服务商
func (s *ProviderService) UpdateProvider(ctx context.Context, provider *model.ModelProvider, apiKey *string, apiSecret *string, alertEnabled *bool, alertThreshold *float64, billingMultiplier *float64) error {
	// 检查名称是否与其他记录重复
	var count int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.ModelProvider{}).
		Where("name = ? AND id != ?", provider.Name, provider.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("服务商名称已存在")
	}

	// 中转站服务商的类型和地址固定，其他服务商也不能改成中转站类型。
	var current model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).First(&current, provider.ID).Error; err != nil {
		return errors.New("服务商不存在")
	}
	if model.RelayReadsEnforced() && !model.IsAllowedProviderType(current.Type) {
		return errors.New("该服务商在此版本中不可用，对话、图片和视频模型请在 MuskLove AI 下配置")
	}
	if model.RelayReadsEnforced() && current.Type != provider.Type {
		return errors.New("不能更改服务商的类型")
	}
	relayType := model.ProviderTypeMuskLoveAI.String()
	if (current.Type == relayType) != (provider.Type == relayType) {
		return errors.New("不能更改 MuskLove AI 服务商的类型")
	}
	if provider.Type == relayType {
		if err := model.ValidateRelayBaseURL(provider.BaseUrl); err != nil {
			return err
		}
	}

	updates := map[string]interface{}{
		"name":     provider.Name,
		"type":     provider.Type,
		"base_url": provider.BaseUrl,
		"status":   provider.Status,
	}
	if apiKey != nil {
		updates["api_key"] = *apiKey
	}
	if apiSecret != nil {
		updates["api_secret"] = *apiSecret
	}
	if alertEnabled != nil {
		updates["balance_alert_enabled"] = *alertEnabled
	}
	if alertThreshold != nil {
		updates["balance_alert_threshold"] = *alertThreshold
	}
	if billingMultiplier != nil {
		updates["billing_multiplier"] = *billingMultiplier
	}

	return saveWithChatDefaults(ctx, provider, func(tx *gorm.DB) error {
		return tx.Model(&model.ModelProvider{}).
			Where("id = ?", provider.ID).
			Updates(updates).Error
	})
}

// DeleteProvider 删除服务商（级联删除关联模型，不允许删除系统预置服务商）
func (s *ProviderService) DeleteProvider(ctx context.Context, id uint) error {
	// 检查是否是系统预置服务商
	var provider model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).First(&provider, id).Error; err != nil {
		return errors.New("服务商不存在")
	}
	if provider.IsSystem {
		return errors.New("系统预置服务商不允许删除")
	}

	// 开启事务
	tx := global.GVA_DB.WithContext(ctx).Begin()

	modelIDs, err := getModelIDsByProviderIDs(tx, []uint{id})
	if err != nil {
		tx.Rollback()
		return err
	}

	// 级联删模型同样受引用守卫约束：默认项/智能体还指着其中某个模型时拒绝整删
	if err := checkModelsDeletable(ctx, modelIDs); err != nil {
		tx.Rollback()
		return err
	}

	// 先删除关联的模型
	if err := tx.Where("provider_id = ?", id).Delete(&model.Model{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 再删除服务商
	if err := tx.Delete(&model.ModelProvider{}, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// DeleteProviderByIds 批量删除服务商（级联删除关联模型，不允许删除系统预置服务商）
func (s *ProviderService) DeleteProviderByIds(ctx context.Context, ids []uint) error {
	if len(ids) == 0 {
		return nil
	}

	// 检查是否包含系统预置服务商
	var systemCount int64
	if err := global.GVA_DB.WithContext(ctx).Model(&model.ModelProvider{}).
		Where("id IN ? AND is_system = ?", ids, true).Count(&systemCount).Error; err != nil {
		return err
	}
	if systemCount > 0 {
		return errors.New("选择的服务商中包含系统预置服务商，不允许删除")
	}

	// 开启事务
	tx := global.GVA_DB.WithContext(ctx).Begin()

	modelIDs, err := getModelIDsByProviderIDs(tx, ids)
	if err != nil {
		tx.Rollback()
		return err
	}

	// 级联删模型同样受引用守卫约束（同 DeleteProvider）
	if err := checkModelsDeletable(ctx, modelIDs); err != nil {
		tx.Rollback()
		return err
	}

	// 先删除关联的模型
	if err := tx.Where("provider_id IN ?", ids).Delete(&model.Model{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 再删除服务商
	if err := tx.Delete(&model.ModelProvider{}, ids).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}

// GetProvider 根据ID获取服务商详情
func (s *ProviderService) GetProvider(ctx context.Context, id uint) (provider model.ModelProvider, err error) {
	err = global.GVA_DB.WithContext(ctx).
		Preload("Models").
		Where("id = ?", id).
		First(&provider).Error
	return
}

// GetProviderList 分页获取服务商列表
func (s *ProviderService) GetProviderList(ctx context.Context, info request.ProviderSearch) (list []model.ModelProvider, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)

	db := global.GVA_DB.WithContext(ctx).Model(&model.ModelProvider{})

	// 条件筛选
	if info.Name != "" {
		db = db.Where("name LIKE ?", "%"+info.Name+"%")
	}
	if info.Type != "" {
		db = db.Where("type = ?", info.Type)
	}
	if info.Status != nil {
		db = db.Where("status = ?", *info.Status)
	}
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}

	// 计算总数
	if err = db.Count(&total).Error; err != nil {
		return
	}

	// 分页查询
	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}

	err = db.Preload("Models").Order("created_at DESC").Find(&list).Error
	return
}

// GetAllProviders 获取所有启用的服务商（无分页）
func (s *ProviderService) GetAllProviders(ctx context.Context) (list []model.ModelProvider, err error) {
	err = global.GVA_DB.WithContext(ctx).
		Where("status = ?", true).
		Preload("Models", "status = ?", true).
		Order("created_at DESC").
		Find(&list).Error
	return
}

// CheckProvider 检测服务商连接
func (s *ProviderService) CheckProvider(ctx context.Context, req request.CheckProviderRequest) (*response.CheckProviderResponse, error) {
	baseURL, apiKey, modelName, err := loadProviderCheckConfig(ctx, req)
	if err != nil {
		return nil, err
	}

	// 设置超时时间，默认 15 秒
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 15
	}

	// 执行检测
	result, err := s.doCheckConnection(ctx, baseURL, apiKey, modelName, timeout)
	if err != nil {
		return &response.CheckProviderResponse{
			Success: false,
			Error:   err.Error(),
			Model:   modelName,
		}, nil
	}

	return result, nil
}

// loadProviderCheckConfig only returns the endpoint and credential already
// persisted for the selected provider. Request-controlled overrides would let
// a connectivity check exfiltrate a stored credential to an arbitrary host.
func loadProviderCheckConfig(ctx context.Context, req request.CheckProviderRequest) (baseURL, apiKey, modelName string, err error) {
	if req.ID == 0 {
		return "", "", "", errors.New("服务商ID不能为空，请先保存服务商配置")
	}

	var provider model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).
		Preload("Models", "status = ?", true).
		First(&provider, req.ID).Error; err != nil {
		return "", "", "", errors.New("服务商不存在")
	}
	if strings.TrimSpace(provider.BaseUrl) == "" {
		return "", "", "", errors.New("API 地址不能为空")
	}
	for _, candidate := range provider.Models {
		if candidate.ModelType == "llm" {
			modelName = candidate.Name
			break
		}
	}
	if modelName == "" && len(provider.Models) > 0 {
		modelName = provider.Models[0].Name
	}
	if modelName == "" {
		return "", "", "", errors.New("请先为服务商添加可用模型")
	}
	return provider.BaseUrl, provider.ApiKey, modelName, nil
}

// doCheckConnection 执行实际的连接检测
func (s *ProviderService) doCheckConnection(ctx context.Context, baseUrl, apiKey, modelName string, timeout int) (*response.CheckProviderResponse, error) {
	parsedBaseURL, err := pluginutils.ParsePublicHTTPURL(baseUrl)
	if err != nil {
		return nil, fmt.Errorf("API 地址不安全: %w", err)
	}

	// 构建 OpenAI 兼容的 chat/completions 请求
	targetURL := strings.TrimSuffix(parsedBaseURL.String(), "/") + "/chat/completions"

	reqBody := map[string]interface{}{
		"model": modelName,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "hi",
			},
		},
		"max_tokens": 10,
		"stream":     false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("请求序列化失败: %v", err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	// 创建带超时的 HTTP 客户端
	client := pluginutils.NewSafePublicHTTPClient(time.Duration(timeout) * time.Second)

	// 记录开始时间
	startTime := time.Now()

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			return nil, fmt.Errorf("连接超时（%d秒）", timeout)
		}
		return nil, fmt.Errorf("连接失败: %v", err)
	}
	defer resp.Body.Close()

	// 计算延迟
	latency := time.Since(startTime).Milliseconds()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		// 尝试解析错误信息
		var errResp map[string]interface{}
		if json.Unmarshal(body, &errResp) == nil {
			if errObj, ok := errResp["error"].(map[string]interface{}); ok {
				if msg, ok := errObj["message"].(string); ok {
					return nil, fmt.Errorf("API 错误: %s", msg)
				}
			}
		}
		return nil, fmt.Errorf("API 返回错误状态码: %d", resp.StatusCode)
	}

	// 验证响应内容是否有效（OpenAI 格式）
	var respData map[string]interface{}
	if err := json.Unmarshal(body, &respData); err != nil {
		return nil, fmt.Errorf("响应格式无效: %v", err)
	}

	// 检查是否有 choices 字段
	choices, ok := respData["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return nil, fmt.Errorf("API 响应无效: 缺少 choices 字段或为空")
	}

	// 检查第一个 choice 是否有 message 内容
	firstChoice, ok := choices[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("API 响应无效: choice 格式错误")
	}

	message, ok := firstChoice["message"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("API 响应无效: 缺少 message 字段")
	}

	content, _ := message["content"].(string)
	if content == "" {
		return nil, fmt.Errorf("API 响应无效: 模型未返回内容")
	}

	return &response.CheckProviderResponse{
		Success: true,
		Latency: latency,
		Model:   modelName,
	}, nil
}
