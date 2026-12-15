package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

var errVisionUnavailable = errors.New("默认视觉模型暂不可用，请稍后重试；持续失败请管理员检查默认视觉模型及其服务商通道（更换出图模型不会影响此设置）")

// unavailableVisionModelError only examines provider errors or non-JSON output.
// Valid analysis JSON may quote arbitrary image text and must not be classified as an outage.
func unavailableVisionModelError(message string) error {
	lower := strings.ToLower(message)
	for _, marker := range []string{"no longer available", "model_not_found", "model has been deprecated", "model is deprecated", "model has been retired", "model is retired", "model does not exist", "模型已下线", "模型已停用"} {
		if strings.Contains(lower, marker) {
			return errVisionUnavailable
		}
	}
	return nil
}

// parseVisionProviderResponse handles HTTP-200 error envelopes before reading choices.
// Provider bodies are never echoed to users: they can include credentials or gateway internals.
func parseVisionProviderResponse(status int, body []byte) (string, error) {
	var result struct {
		Error   json.RawMessage `json:"error"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
				Refusal string `json:"refusal"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
	}
	decodeErr := json.Unmarshal(body, &result)
	if status != http.StatusOK || (len(result.Error) > 0 && string(result.Error) != "null") {
		if err := unavailableVisionModelError(string(result.Error)); err != nil {
			return "", err
		}
		if decodeErr != nil {
			if err := unavailableVisionModelError(string(body)); err != nil {
				return "", err
			}
		}
		return "", fmt.Errorf("默认视觉模型调用失败（网关状态 %d），请管理员检查模型服务商配置后重试", status)
	}
	if decodeErr != nil {
		if err := unavailableVisionModelError(string(body)); err != nil {
			return "", err
		}
		return "", fmt.Errorf("视觉网关返回了无法解析的响应，请稍后重试或联系管理员")
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("视觉模型未返回分析内容，请稍后重试")
	}
	choice := result.Choices[0]
	if choice.Message.Refusal != "" || choice.FinishReason == "content_filter" {
		return "", fmt.Errorf("视觉模型拒绝分析这组图片，请检查图片内容后重试")
	}
	if choice.FinishReason == "length" {
		return "", fmt.Errorf("视觉分析结果被截断，请减少图片数量或联系管理员调整模型输出上限")
	}
	if strings.TrimSpace(choice.Message.Content) == "" {
		return "", fmt.Errorf("视觉模型未返回分析内容，请稍后重试")
	}
	return choice.Message.Content, nil
}
