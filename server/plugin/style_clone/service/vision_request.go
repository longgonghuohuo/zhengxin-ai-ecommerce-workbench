package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	"go.uber.org/zap"
)

func requestVisionAnalysis(ctx context.Context, baseURL, apiKey string, body []byte, modelName string) (string, error) {
	// Both attempts share the caller's deadline and concurrency slot.
	content, err := requestVisionAnalysisOnce(ctx, baseURL, apiKey, body)
	if !errors.Is(err, errVisionUnavailable) {
		return content, err
	}
	zap.L().Warn("视觉模型暂不可用，重试一次", zap.String("model", modelName), zap.Error(err))
	timer := time.NewTimer(300 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-timer.C:
	}
	content, err = requestVisionAnalysisOnce(ctx, baseURL, apiKey, body)
	if err != nil {
		zap.L().Warn("视觉模型重试失败", zap.String("model", modelName), zap.Error(err))
	}
	return content, err
}

func requestVisionAnalysisOnce(ctx context.Context, baseURL, apiKey string, body []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("视觉分析请求失败: %w", err)
	}
	defer resp.Body.Close()
	data, err := external_api.ReadAllLimited(resp.Body, external_api.MaxProviderJSONBytes)
	if err != nil {
		return "", fmt.Errorf("读取视觉分析响应失败: %w", err)
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return "", fmt.Errorf("默认视觉模型访问被拒绝（状态 %d），请管理员检查服务商凭证与权限", resp.StatusCode)
	}
	content, err := parseVisionProviderResponse(resp.StatusCode, data)
	if err != nil {
		return "", err
	}
	// A valid JSON result can contain quoted outage text from an image.
	value := strings.TrimSpace(content)
	value = strings.TrimPrefix(value, "```json")
	value = strings.TrimPrefix(value, "```")
	value = strings.TrimSuffix(strings.TrimSpace(value), "```")
	if start, end := strings.Index(value, "{"), strings.LastIndex(value, "}"); start >= 0 && end > start {
		value = value[start : end+1]
	}
	if !json.Valid([]byte(strings.TrimSpace(value))) {
		if err := unavailableVisionModelError(content); err != nil {
			return "", err
		}
	}
	return content, nil
}
