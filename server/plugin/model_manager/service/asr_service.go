package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service/external_api"
)

// AsrService 语音识别（ASR）服务：把音视频 URL 转写为文案。
//
// 凭证来源：模型管理的「默认 ASR 模型」所属 provider（开箱按 seed-asr / 火山语音识别）。
// 供其他插件直接调用：mmService.AsrService{}.TranscribeURL(ctx, url)。
type AsrService struct{}

// providerTypeVolcengineASR 火山语音识别 provider 类型（见 model_manager/initialize/gorm.go 种子）。
const providerTypeVolcengineASR = "volcengine_asr"

// providerTypeDashScopeASR is Qwen's asynchronous recorded-file ASR runtime.
const providerTypeDashScopeASR = "dashscope_asr"

// TranscribeURL 将音视频 URL 转写为完整文案。
// 走模型管理里配置的默认 ASR 模型对应 provider 的凭证；无配置则返回明确错误。
func (AsrService) TranscribeURL(ctx context.Context, audioURL string) (string, error) {
	res, err := AsrService{}.TranscribeURLDetailed(ctx, audioURL)
	if err != nil {
		return "", err
	}
	return res.Text, nil
}

// TranscribeURLWithModel 使用用户明确选择的 ASR 模型转写，不回退默认模型。
func (AsrService) TranscribeURLWithModel(ctx context.Context, modelID uint, audioURL string) (string, error) {
	res, err := AsrService{}.TranscribeURLDetailedWithModel(ctx, modelID, audioURL)
	if err != nil {
		return "", err
	}
	return res.Text, nil
}

// TranscribeURLDetailed 同 TranscribeURL，但返回分句/耗时等明细。
func (AsrService) TranscribeURLDetailed(ctx context.Context, audioURL string) (*external_api.TranscribeResult, error) {
	// 解析默认 ASR 模型及其 provider（含启用校验）。
	mdl, err := (&DefaultService{}).GetDefault(ctx, model.DefaultKeyASR)
	if err != nil {
		return nil, fmt.Errorf("未配置可用的默认语音识别模型: %w", err)
	}
	return AsrService{}.transcribeURLDetailed(ctx, mdl, audioURL)
}

// TranscribeURLDetailedWithModel 使用指定模型转写。模型、服务商、凭证和价格均在服务端校验。
func (AsrService) TranscribeURLDetailedWithModel(ctx context.Context, modelID uint, audioURL string) (*external_api.TranscribeResult, error) {
	mdl, err := AsrService{}.ValidateModel(ctx, modelID)
	if err != nil {
		return nil, err
	}
	return AsrService{}.transcribeURLDetailed(ctx, mdl, audioURL)
}

// ValidateModel 校验一个模型是否可以用于受计费的语音转写，不发起外部调用。
func (AsrService) ValidateModel(ctx context.Context, modelID uint) (model.Model, error) {
	if modelID == 0 {
		return model.Model{}, fmt.Errorf("请选择语音识别模型")
	}
	mdl, err := Service.ModelService.GetModel(ctx, modelID)
	if err != nil {
		return model.Model{}, fmt.Errorf("所选语音识别模型不存在: %w", err)
	}
	if err := validateASRModel(mdl); err != nil {
		return model.Model{}, err
	}
	return mdl, nil
}

func (AsrService) transcribeURLDetailed(ctx context.Context, mdl model.Model, audioURL string) (*external_api.TranscribeResult, error) {
	if strings.TrimSpace(audioURL) == "" {
		return nil, fmt.Errorf("音视频 URL 不能为空")
	}
	if err := validateASRModel(mdl); err != nil {
		return nil, err
	}
	provider := mdl.Provider

	switch provider.Type {
	case providerTypeVolcengineASR:
		appID, token, target, perr := parseVolcengineASRKey(provider.ApiKey)
		if perr != nil {
			return nil, perr
		}
		client := external_api.NewVolcengineAUCClient(provider.BaseUrl, appID, token, target)
		res, terr := client.TranscribeURL(ctx, audioURL, "")
		if terr != nil {
			return nil, terr
		}
		// 集中扣款：转写成功后按实际模型与音频时长自动扣组织积分。
		billASRForResult(ctx, mdl.ID, res)
		return res, nil
	case providerTypeDashScopeASR:
		client := external_api.NewDashScopeFileTransClient(provider.BaseUrl, provider.ApiKey, mdl.Name)
		res, terr := client.TranscribeURL(ctx, audioURL)
		if terr != nil {
			return nil, terr
		}
		billASRForResult(ctx, mdl.ID, res)
		return res, nil
	default:
		return nil, fmt.Errorf("暂不支持的语音识别服务商类型: %s", provider.Type)
	}
}

func validateASRModel(mdl model.Model) error {
	if mdl.ModelType != model.DefaultKeyModelType[model.DefaultKeyASR] {
		return fmt.Errorf("所选模型不是语音识别模型")
	}
	if mdl.Status == nil || !*mdl.Status || mdl.Provider.Status == nil || !*mdl.Provider.Status {
		return fmt.Errorf("所选语音识别模型或服务商未启用")
	}
	if strings.TrimSpace(mdl.Provider.BaseUrl) == "" {
		return fmt.Errorf("所选语音识别服务商未配置 API 地址")
	}
	if mdl.HourPrice <= 0 {
		return fmt.Errorf("所选语音识别模型未配置计费单价，已阻止付费调用")
	}
	switch mdl.Provider.Type {
	case providerTypeVolcengineASR:
		_, _, _, err := parseVolcengineASRKey(mdl.Provider.ApiKey)
		return err
	case providerTypeDashScopeASR:
		if strings.TrimSpace(mdl.Provider.ApiKey) == "" {
			return fmt.Errorf("千问录音转写未配置 API Key")
		}
		if strings.TrimSpace(mdl.Name) == "" {
			return fmt.Errorf("千问录音转写模型名称为空")
		}
		return nil
	default:
		return fmt.Errorf("暂不支持的语音识别服务商类型: %s", mdl.Provider.Type)
	}
}

// TranscribeBytes 流式语音识别：把音频字节(短音频/字节流)实时转写为文案。
// 与 TranscribeURL(录音文件识别)互补，共用同一默认 ASR provider 的 appid:token(流式 cluster 自动取流式默认)。
// format 如 wav/mp3/pcm/amr。成功后按音频时长(durationSecHint，由 ctx 经 WithASRBilling 带入)集中扣组织积分。
func (AsrService) TranscribeBytes(ctx context.Context, audioData []byte, format string) (string, error) {
	if len(audioData) == 0 {
		return "", fmt.Errorf("音频数据不能为空")
	}
	mdl, err := (&DefaultService{}).GetDefault(ctx, model.DefaultKeyASR)
	if err != nil {
		return "", fmt.Errorf("未配置可用的默认语音识别模型: %w", err)
	}
	provider := mdl.Provider
	if provider.Type != providerTypeVolcengineASR {
		return "", fmt.Errorf("暂不支持的语音识别服务商类型: %s（当前仅支持 %s）", provider.Type, providerTypeVolcengineASR)
	}
	appID, token, _, perr := parseVolcengineASRKey(provider.ApiKey)
	if perr != nil {
		return "", perr
	}
	// 流式 cluster 与录音文件识别不同，统一用流式默认值，不沿用 key 里的 AUC cluster。
	client := external_api.NewVolcengineStreamClient(appID, token, "")
	text, terr := client.TranscribeBytes(ctx, audioData, format)
	if terr != nil {
		return "", terr
	}
	// 集中扣款：与 TranscribeURL 同口径，计费身份由 ctx(WithASRBilling)带入。
	billASRForBytes(ctx, mdl.ID, len(audioData), format)
	return text, nil
}

// parseVolcengineASRKey 解析火山语音识别凭证。
// 录音文件识别需要 AppID + Token，因此约定 api_key 格式为：
//
//	appid:token                         （默认使用 v3 录音文件识别 2.0）
//	appid:token:volc.bigasr.auc_turbo   （显式指定 v3 资源）
//	appid:token:volc_auc_common         （兼容旧版 v1 cluster）
func parseVolcengineASRKey(apiKey string) (appID, token, target string, err error) {
	raw := strings.TrimSpace(apiKey)
	if raw == "" {
		return "", "", "", fmt.Errorf("火山语音识别未配置密钥，请在「模型管理」给该服务商填写 appid:token")
	}
	parts := strings.Split(raw, ":")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	switch len(parts) {
	case 2:
		appID, token = parts[0], parts[1]
	case 3:
		appID, token, target = parts[0], parts[1], parts[2]
	default:
		return "", "", "", fmt.Errorf("火山语音识别密钥格式应为 appid:token（录音文件识别需 AppID），当前无法解析")
	}
	if appID == "" || token == "" {
		return "", "", "", fmt.Errorf("火山语音识别密钥的 appid / token 不能为空")
	}
	return appID, token, target, nil
}
