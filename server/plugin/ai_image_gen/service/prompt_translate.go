package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmsvc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

type PromptTranslateService struct{}

// hasChinese 判断字符串是否含中文
func hasChinese(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// Translate 最佳努力翻译：中文→英文（提示词）或英文→中文。
// 复用默认生图网关的 chat/completions 能力；网关未配置时返回明确错误，前端可静默降级。
func (s *PromptTranslateService) Translate(req *request.TranslatePromptRequest) (*response.TranslatePromptResponse, error) {
	// 翻译模型统一取 model_manager 的默认模型(优先快速模型，回退默认对话模型)，
	// 不再依赖本插件 config.yaml 的网关——与图片/视频模型一样以 model_manager 为唯一来源。
	m, err := mmsvc.Service.DefaultService.GetDefaultFast(context.Background())
	if err != nil {
		m, err = mmsvc.Service.DefaultService.GetDefaultLLM(context.Background())
		if err != nil {
			return nil, fmt.Errorf("未配置翻译模型(请在模型管理-默认配置设置快速/对话模型)")
		}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(m.Provider.BaseUrl), "/")
	apiKey := strings.TrimSpace(m.Provider.ApiKey)
	if baseURL == "" || apiKey == "" {
		return nil, fmt.Errorf("默认翻译模型服务商未配置网关地址或密钥")
	}

	src := strings.TrimSpace(req.Text)
	if src == "" {
		return nil, fmt.Errorf("待翻译内容为空")
	}

	// 目标语言：显式优先，否则按内容自动判断（含中文→英文，否则→中文）
	target := strings.ToLower(strings.TrimSpace(req.Target))
	if target != "zh" && target != "en" {
		if hasChinese(src) {
			target = "en"
		} else {
			target = "zh"
		}
	}

	var sysPrompt string
	if target == "en" {
		sysPrompt = "你是 AIGC 绘画提示词翻译助手。把用户输入翻译成简洁、地道的英文绘画提示词，只输出翻译结果本身，不要解释、不要引号、不要标点结尾。"
	} else {
		sysPrompt = "你是 AIGC 绘画提示词翻译助手。把用户输入的英文提示词翻译成简洁的中文，只输出翻译结果本身，不要解释、不要引号。"
	}

	body := map[string]interface{}{
		"model": m.Name,
		"messages": []map[string]string{
			{"role": "system", "content": sysPrompt},
			{"role": "user", "content": src},
		},
		"temperature": 0.2,
		"stream":      false,
	}
	bodyBytes, _ := json.Marshal(body)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("翻译请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBytes, readErr := external_api.ReadAllLimited(resp.Body, external_api.MaxProviderJSONBytes)
	if readErr != nil {
		return nil, fmt.Errorf("读取翻译响应失败: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("翻译网关返回 %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("解析翻译结果失败: %v", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("翻译结果为空")
	}

	result := strings.TrimSpace(parsed.Choices[0].Message.Content)
	result = strings.Trim(result, "\"'“”‘’")
	return &response.TranslatePromptResponse{Source: src, Result: result, Lang: target}, nil
}
