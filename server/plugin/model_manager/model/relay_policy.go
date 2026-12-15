package model

import (
	"errors"
	"net/url"
	"strings"
)

// 对话、嵌入、图片和图片识别模型统一经 MuskLove AI 中转站接入。
// 视频、音乐、语音、重排、搜索、文档解析和数字人等专用服务不受此限制。

const relayHost = "muskloveai.com"

var relayOnlyModelTypes = map[string]bool{
	"llm":       true,
	"embedding": true,
	"image":     true,
	"ocr":       true,
}

// RelayOnlyModelTypes 返回必须经中转站接入的模型类型。
func RelayOnlyModelTypes() []string {
	return []string{"llm", "embedding", "image", "ocr"}
}

// IsRelayOnlyModelType 判断模型类型是否必须经中转站接入。
func IsRelayOnlyModelType(modelType string) bool {
	return relayOnlyModelTypes[modelType]
}

// ValidateRelayModel 校验模型类型与服务商的组合是否允许。
func ValidateRelayModel(providerType, modelType string) error {
	if IsRelayOnlyModelType(modelType) && providerType != ProviderTypeMuskLoveAI.String() {
		return errors.New("对话、嵌入、图片和图片识别模型只能通过 MuskLove AI 接入")
	}
	return nil
}

// ValidateRelayBaseURL 校验中转站地址：只接受 muskloveai.com 及其子域名的 HTTPS 地址。
func ValidateRelayBaseURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("MuskLove AI 接口地址需要是 muskloveai.com 的 HTTPS 地址")
	}
	host := strings.ToLower(u.Hostname())
	if host != relayHost && !strings.HasSuffix(host, "."+relayHost) {
		return errors.New("MuskLove AI 接口地址需要是 muskloveai.com 的 HTTPS 地址")
	}
	return nil
}
