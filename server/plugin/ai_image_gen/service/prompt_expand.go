package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/service/external_api"
	mmsvc "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// ExpandPrompts 把一段母提示词用 LLM「批量繁殖」成 N 条同风格、只变细节的变体提示词。
// 复用 model_manager 默认对话模型；未配置时返回明确错误，前端可提示用户去配置。
func (s *PromptTranslateService) ExpandPrompts(masterPrompt, instruction string, count int, forVideo bool) ([]string, error) {
	master := strings.TrimSpace(masterPrompt)
	if master == "" {
		return nil, fmt.Errorf("母提示词不能为空")
	}
	if count < 1 {
		count = 1
	}
	if count > 20 {
		count = 20
	}

	// 优先默认对话模型，回退快速模型
	m, err := mmsvc.Service.DefaultService.GetDefaultLLM(context.Background())
	if err != nil {
		m, err = mmsvc.Service.DefaultService.GetDefaultFast(context.Background())
		if err != nil {
			return nil, fmt.Errorf("未配置对话模型(请在模型管理-默认配置设置对话/快速模型)")
		}
	}
	baseURL := strings.TrimRight(strings.TrimSpace(m.Provider.BaseUrl), "/")
	apiKey := strings.TrimSpace(m.Provider.ApiKey)
	if baseURL == "" || apiKey == "" {
		return nil, fmt.Errorf("默认对话模型服务商未配置网关地址或密钥")
	}

	mediaWord := "图片"
	if forVideo {
		mediaWord = "视频"
	}
	sys := fmt.Sprintf(`你是 AIGC %s 提示词的「批量繁殖」助手。用户给你一段母提示词，你要在**保持整体风格、结构、镜头与画面调性一致**的前提下，繁殖出 %d 条**互不重复、各自完整、可直接用于生成的**变体提示词——只替换其中可变的细节（如产品名、人物、场景、道具、动作、口播文案等），其余保持不变。`, mediaWord, count)
	if strings.TrimSpace(instruction) != "" {
		sys += "\n额外要求：" + strings.TrimSpace(instruction)
	}
	sys += fmt.Sprintf("\n严格只输出一个 JSON 数组，包含 %d 个字符串，每个字符串是一条完整提示词；不要输出任何解释、编号或多余文字，不要用代码块包裹。", count)

	body := map[string]interface{}{
		"model": m.Name,
		"messages": []map[string]string{
			{"role": "system", "content": sys},
			{"role": "user", "content": master},
		},
		"temperature": 0.85,
		"stream":      false,
	}
	bodyBytes, _ := json.Marshal(body)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 95 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("扩写请求失败: %v", err)
	}
	defer resp.Body.Close()

	respBytes, readErr := external_api.ReadAllLimited(resp.Body, external_api.MaxProviderJSONBytes)
	if readErr != nil {
		return nil, fmt.Errorf("读取扩写响应失败: %w", readErr)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("扩写网关返回 %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return nil, fmt.Errorf("解析扩写结果失败: %v", err)
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("扩写结果为空")
	}

	prompts := parsePromptArray(parsed.Choices[0].Message.Content)
	if len(prompts) == 0 {
		return nil, fmt.Errorf("扩写结果为空，请调整母提示词后重试")
	}
	if len(prompts) > count {
		prompts = prompts[:count]
	}
	return prompts, nil
}

// parsePromptArray 从 LLM 文本里尽力提取字符串数组：先按 JSON 数组解析，失败则按行拆分并去编号。
func parsePromptArray(content string) []string {
	text := strings.TrimSpace(content)
	// 去掉可能的 ```json / ``` 代码块围栏
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	// 优先取第一个 [ 到最后一个 ] 之间的 JSON 数组
	if l := strings.Index(text, "["); l >= 0 {
		if r := strings.LastIndex(text, "]"); r > l {
			var arr []string
			if err := json.Unmarshal([]byte(text[l:r+1]), &arr); err == nil {
				return cleanPromptList(arr)
			}
		}
	}

	// 兜底：按行拆分，去掉序号前缀
	var lines []string
	for _, ln := range strings.Split(text, "\n") {
		lines = append(lines, ln)
	}
	return cleanPromptList(lines)
}

func cleanPromptList(items []string) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		s := strings.TrimSpace(it)
		// 去掉常见的序号前缀 "1. " / "1、" / "- "
		s = strings.TrimLeft(s, "0123456789.、)-：: 　")
		s = strings.Trim(s, "\"'“”‘’")
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
