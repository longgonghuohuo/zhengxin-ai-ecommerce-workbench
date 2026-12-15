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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

// TestModel 在线测试单个模型是否可用。按 model_type + provider 协议选择探测方式，
// 与 BuildChatModel 路由保持一致：anthropic→/messages、官方 Gemini→暂不支持、其余 LLM→/chat/completions、
// embedding→/embeddings、火山 Vision embedding→/embeddings/multimodal、
// 通用 rerank→/rerank、火山 rerank→VikingDB AK/SK 签名协议。
func (s *ModelService) TestModel(ctx context.Context, id uint) (*response.CheckProviderResponse, error) {
	var m model.Model
	if err := global.GVA_DB.WithContext(ctx).Preload("Provider").First(&m, id).Error; err != nil {
		return nil, errors.New("模型不存在")
	}
	p := m.Provider
	res := &response.CheckProviderResponse{Model: m.Name}
	if p.BaseUrl == "" {
		res.Error = "服务商未配置 API 地址"
		return res, nil
	}
	base := strings.TrimRight(p.BaseUrl, "/")
	ptype := strings.ToLower(strings.TrimSpace(p.Type))

	switch m.ModelType {
	case "llm":
		if ptype == "anthropic" {
			return probeAnthropicMessages(base, p.ApiKey, m.Name), nil
		}
		if (ptype == "google" || ptype == "gemini") && strings.Contains(strings.ToLower(base), "googleapis.com") {
			res.Error = "官方 Gemini 原生协议暂不支持在线测试（经 OpenAI 兼容聚合网关接入的可测）"
			return res, nil
		}
		return probeChatCompletions(base, p.ApiKey, m.Name), nil
	case "ocr":
		// OCR 模型走 OpenAI 兼容 chat/completions(带图时才识图)，纯文本探测足以验证凭证/模型可达。
		return probeChatCompletions(base, p.ApiKey, m.Name), nil
	case "embedding":
		if ptype == "volcengine" &&
			strings.HasPrefix(strings.ToLower(strings.TrimSpace(m.Name)), "doubao-embedding-vision") {
			return probeVolcengineEmbedding(ctx, base, p.ApiKey, m.Name), nil
		}
		return probeEmbedding(base, p.ApiKey, m.Name), nil
	case "rerank":
		if ptype == external_api.ProviderTypeVolcengineRerank {
			return probeVikingDBRerank(
				ctx,
				base,
				p.ApiKey,
				p.ApiSecret,
				m.Name,
			), nil
		}
		return probeRerank(base, p.ApiKey, m.Name), nil
	default:
		res.Error = fmt.Sprintf("「%s」类型暂不支持在线测试", m.ModelType)
		return res, nil
	}
}

func probeVikingDBRerank(ctx context.Context, base, ak, sk, modelName string) *response.CheckProviderResponse {
	result := &response.CheckProviderResponse{Model: modelName}
	client := external_api.NewVikingDBRerankClient(base, ak, sk, modelName)
	start := time.Now()
	_, err := client.Rerank(
		ctx,
		"测试查询",
		[]external_api.RerankDocument{
			{Content: "用于验证火山重排服务是否可用的测试文档。"},
		},
	)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	result.Success = true
	result.Latency = time.Since(start).Milliseconds()
	return result
}

// doJSONProbe 发一条最小 JSON 请求探测，返回延迟/状态码/响应体。
func doJSONProbe(url, apiKey string, body map[string]interface{}, headers map[string]string) (int64, int, []byte, error) {
	jsonData, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return 0, 0, nil, fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 35 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			return 0, 0, nil, fmt.Errorf("连接超时")
		}
		return 0, 0, nil, fmt.Errorf("连接失败: %v", err)
	}
	defer resp.Body.Close()
	lat := time.Since(start).Milliseconds()
	b, _ := io.ReadAll(resp.Body)
	return lat, resp.StatusCode, b, nil
}

// extractAPIError 从响应体里抽取 error.message / message。
func extractAPIError(body []byte) string {
	var e map[string]interface{}
	if json.Unmarshal(body, &e) == nil {
		if eo, ok := e["error"].(map[string]interface{}); ok {
			if msg, ok := eo["message"].(string); ok {
				return msg
			}
		}
		if msg, ok := e["message"].(string); ok {
			return msg
		}
	}
	return ""
}

func probeResult(modelName string, lat int64, status int, body []byte, err error) *response.CheckProviderResponse {
	res := &response.CheckProviderResponse{Model: modelName}
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if status == http.StatusOK {
		res.Success = true
		res.Latency = lat
		return res
	}
	msg := extractAPIError(body)
	if msg == "" {
		msg = fmt.Sprintf("API 返回状态码 %d", status)
	}
	res.Error = msg
	return res
}

// probeChatCompletions OpenAI 兼容 chat/completions 探测。
// 宽松判定：HTTP 200 即视为可用，不强求非空内容（推理模型可能把 max_tokens 用尽在思考上，内容为空）。
func probeChatCompletions(base, key, modelName string) *response.CheckProviderResponse {
	body := map[string]interface{}{
		"model":      modelName,
		"messages":   []map[string]string{{"role": "user", "content": "hi"}},
		"max_tokens": 16,
	}
	lat, status, b, err := doJSONProbe(base+"/chat/completions", key, body, nil)
	return probeResult(modelName, lat, status, b, err)
}

func probeAnthropicMessages(base, key, modelName string) *response.CheckProviderResponse {
	body := map[string]interface{}{
		"model":      modelName,
		"max_tokens": 8,
		"messages":   []map[string]string{{"role": "user", "content": "hi"}},
	}
	// anthropic provider 的 base_url 约定不含 /v1（eino claude 客户端自带 /v1/messages），
	// 这里同样补 /v1/messages（兼容 base 带或不带 /v1）。
	url := strings.TrimSuffix(strings.TrimRight(base, "/"), "/v1") + "/v1/messages"
	lat, status, b, err := doJSONProbe(url, "", body, map[string]string{
		"anthropic-version": "2023-06-01",
		"x-api-key":         key,
	})
	return probeResult(modelName, lat, status, b, err)
}

func probeEmbedding(base, key, modelName string) *response.CheckProviderResponse {
	body := map[string]interface{}{"model": modelName, "input": "test"}
	lat, status, b, err := doJSONProbe(base+"/embeddings", key, body, nil)
	return probeResult(modelName, lat, status, b, err)
}

func probeVolcengineEmbedding(ctx context.Context, base, key, modelName string) *response.CheckProviderResponse {
	client := external_api.NewVolcengineEmbeddingClient(base, key, nil)
	return probeVolcengineEmbeddingWithClient(ctx, modelName, client)
}

func probeVolcengineEmbeddingWithClient(
	ctx context.Context,
	modelName string,
	client *external_api.VolcengineEmbeddingClient,
) *response.CheckProviderResponse {
	result := &response.CheckProviderResponse{Model: modelName}
	start := time.Now()
	if _, err := client.Embed(ctx, modelName, []string{"test"}, 1024); err != nil {
		result.Error = err.Error()
		return result
	}
	result.Success = true
	result.Latency = time.Since(start).Milliseconds()
	return result
}

func probeRerank(base, key, modelName string) *response.CheckProviderResponse {
	body := map[string]interface{}{
		"model":     modelName,
		"query":     "test",
		"documents": []string{"hello", "world"},
	}
	lat, status, b, err := doJSONProbe(base+"/rerank", key, body, nil)
	return probeResult(modelName, lat, status, b, err)
}
