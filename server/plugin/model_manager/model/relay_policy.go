package model

import (
	"errors"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"gorm.io/gorm"
)

// 对话、嵌入、图片、图片识别和视频模型统一经 MuskLove AI 中转站接入。
//
// 规则分三层，任何一层发现不合规都按「不可用」处理：
//  1. 写入：服务商和模型的新增、修改、启用都要通过 ValidateRelayModel / ValidateRelayBaseURL。
//  2. 读取：AfterFind 钩子在每次从数据库读出服务商时清空不合规服务商的地址和密钥，
//     所以即使直接改数据库，业务代码拿到的也是无法调用的空凭证。
//  3. 巡检：启动时和运行中定期把数据库里不合规的服务商和模型改为停用（见 initialize 包）。
//
// 只有下面列出的专用服务（语音、音乐、重排、搜索、文档解析、数字人）可以使用各自的服务商。

const (
	relayHost           = "muskloveai.com"
	RelayDefaultBaseURL = "https://api.muskloveai.com/v1"
)

var relayOnlyModelTypes = map[string]bool{
	"llm":       true,
	"embedding": true,
	"image":     true,
	"ocr":       true,
	"video":     true,
}

// 专用服务商类型，以及各自唯一允许承载的模型类型。
// 模型类型是封闭集合：不在这里也不在 relayOnlyModelTypes 里的类型一律不可用，
// 所以无法把对话模型登记成别的类型挂到专用服务商名下。
var dedicatedProviderTypes = map[string]string{
	"volcengine_asr":      "asr",
	"dashscope_asr":       "asr",
	"volcengine_rerank":   "rerank",
	"minimax":             "voice",
	"suno":                "music",
	"kie":                 "music",
	"skyhuman":            "digital_human",
	"zhihu":               "search",
	"bocha":               "search",
	"brave":               "search",
	"tavily":              "search",
	"volcengine_docparse": "doc_parse",
	"aliyun_docmind":      "doc_parse",
	"textin":              "doc_parse",
}

var dedicatedModelTypes = map[string]bool{
	"asr": true, "rerank": true, "voice": true, "music": true,
	"digital_human": true, "search": true, "doc_parse": true,
}

// RelayOnlyModelTypes 返回必须经中转站接入的模型类型。
func RelayOnlyModelTypes() []string {
	return []string{"llm", "embedding", "image", "ocr", "video"}
}

// AllowedProviderTypes 返回允许配置和调用的服务商类型。
func AllowedProviderTypes() []string {
	types := []string{ProviderTypeMuskLoveAI.String()}
	for providerType := range dedicatedProviderTypes {
		types = append(types, providerType)
	}
	return types
}

// IsRelayOnlyModelType 判断模型类型是否必须经中转站接入。
func IsRelayOnlyModelType(modelType string) bool {
	return relayOnlyModelTypes[modelType]
}

// IsAllowedProviderType 判断服务商类型是否允许配置和调用。
func IsAllowedProviderType(providerType string) bool {
	_, dedicated := dedicatedProviderTypes[providerType]
	return providerType == ProviderTypeMuskLoveAI.String() || dedicated
}

// ValidateRelayModel 校验模型类型与服务商的组合是否允许。
func ValidateRelayModel(providerType, modelType string) error {
	if IsRelayOnlyModelType(modelType) && providerType != ProviderTypeMuskLoveAI.String() {
		return errors.New("对话、嵌入、图片、图片识别和视频模型只能通过 MuskLove AI 接入")
	}
	return nil
}

// ValidateModelPair 是完整规则：中转站可承载任何已知类型，
// 专用服务商只能承载自己的那一种类型，未知类型和其他服务商一律拒绝。
func ValidateModelPair(providerType, modelType string) error {
	if err := ValidateRelayModel(providerType, modelType); err != nil {
		return err
	}
	if providerType == ProviderTypeMuskLoveAI.String() {
		if IsRelayOnlyModelType(modelType) || dedicatedModelTypes[modelType] {
			return nil
		}
		return errors.New("不支持的模型类型: " + modelType)
	}
	if want, ok := dedicatedProviderTypes[providerType]; ok && want == modelType {
		return nil
	}
	return errors.New("该服务商不能承载 " + modelType + " 类型的模型")
}

// RequireModel 在发起调用前校验：模型必须是预期类型，且模型与服务商的组合合规。
// 调用点写死预期类型，这样按编号绑定的模型不能被当成另一种能力使用。
func RequireModel(m *Model, wantType string) error {
	if !RelayReadsEnforced() || m == nil {
		return nil
	}
	if m.ModelType != wantType {
		return errors.New("模型「" + m.Name + "」不是 " + wantType + " 类型")
	}
	return CheckRelayUse(&m.Provider, wantType)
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

// 读取层的拦截在测试二进制里默认关闭，这样既有测试可以继续使用本地假服务；
// 需要验证拦截本身的测试用 EnforceRelayReadsForTest 打开。正式运行时始终开启，没有开关。
var enforceRelayReadsInTests atomic.Bool

// EnforceRelayReadsForTest 仅供测试使用。
func EnforceRelayReadsForTest(on bool) { enforceRelayReadsInTests.Store(on) }

// RelayReadsEnforced 报告读取层拦截是否生效。
func RelayReadsEnforced() bool {
	return !testing.Testing() || enforceRelayReadsInTests.Load()
}

// CheckRelayUse 在真正发起调用前校验：模型类型、服务商类型和服务商地址都要合规。
func CheckRelayUse(provider *ModelProvider, modelType string) error {
	if !RelayReadsEnforced() || provider == nil {
		return nil
	}
	if err := ValidateModelPair(provider.Type, modelType); err != nil {
		return err
	}
	if provider.Type == ProviderTypeMuskLoveAI.String() {
		return ValidateRelayBaseURL(provider.BaseUrl)
	}
	return nil
}

func blankProvider(provider *ModelProvider) {
	disabled := false
	provider.BaseUrl, provider.ApiKey, provider.ApiSecret, provider.Status = "", "", "", &disabled
}

func sanitizeProvider(provider *ModelProvider) {
	if !RelayReadsEnforced() || provider == nil || provider.ID == 0 {
		return
	}
	if !IsAllowedProviderType(provider.Type) {
		blankProvider(provider)
		return
	}
	if provider.Type == ProviderTypeMuskLoveAI.String() && ValidateRelayBaseURL(provider.BaseUrl) != nil {
		blankProvider(provider)
	}
}

// AfterFind 让不合规的服务商读出来就是停用且没有地址和密钥。
func (p *ModelProvider) AfterFind(_ *gorm.DB) error {
	sanitizeProvider(p)
	return nil
}

// AfterFind 处理随模型一起读出的服务商（Preload / Joins）。
func (m *Model) AfterFind(_ *gorm.DB) error {
	if m.Provider.ID == 0 {
		return nil
	}
	sanitizeProvider(&m.Provider)
	if RelayReadsEnforced() && ValidateModelPair(m.Provider.Type, m.ModelType) != nil {
		blankProvider(&m.Provider)
	}
	return nil
}
