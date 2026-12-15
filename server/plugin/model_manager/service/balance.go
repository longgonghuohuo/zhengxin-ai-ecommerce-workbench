package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/response"
	notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
	"go.uber.org/zap"
)

// balanceAlertDedupWindowSec 低余额告警去重窗口（6 小时），避免同一服务商反复告警刷屏。
const balanceAlertDedupWindowSec = 6 * 3600

// BalanceQuerier 余额查询策略：给定 base_url + api_key，返回归一化余额。
// 每家厂商接口/字段各异，由各自的实现负责映射到统一的 ProviderBalanceResponse。
type BalanceQuerier func(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error)

// balanceRegistry 余额查询工厂：provider type -> querier。
// 只有在此注册的服务商类型才支持余额查询——绝大多数 LLM 厂商（OpenAI/Anthropic/Ollama 等）
// 没有“用 API Key 直接查余额”的公开接口，故不在此列，前端也不会显示余额。
var balanceRegistry = map[string]BalanceQuerier{
	"deepseek":    queryDeepSeekBalance,
	"siliconflow": querySiliconFlowBalance,
	"moonshot":    queryMoonshotBalance,
	"openrouter":  queryOpenRouterBalance,
	"skyhuman":    querySkyhumanBalance, // 数字人（飞天）：account/credit 返回剩余积分 left
	"bocha":       queryBochaBalance,    // 博查搜索：/v1/fund/remaining 返回账户余额（元）
	// 注：MiniMax 无「用 API Key 查余额」的公开接口（余额只能在控制台看），故不注册。
}

// SupportsBalance 判断某服务商类型是否支持余额查询。
func SupportsBalance(providerType string) bool {
	_, ok := balanceRegistry[normalizeProviderType(providerType)]
	return ok
}

// QueryBalance 查询指定服务商账户余额。
// 不支持余额查询的类型返回 Supported=false（非错误，前端据此隐藏余额区块）。
func (s *ProviderService) QueryBalance(ctx context.Context, id uint) (*response.ProviderBalanceResponse, error) {
	var provider model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).First(&provider, id).Error; err != nil {
		return nil, errors.New("服务商不存在")
	}

	querier, ok := balanceRegistry[normalizeProviderType(provider.Type)]
	if !ok {
		return &response.ProviderBalanceResponse{Supported: false}, nil
	}
	if strings.TrimSpace(provider.ApiKey) == "" {
		return &response.ProviderBalanceResponse{Supported: true, Error: "未配置 API 密钥"}, nil
	}

	res, err := querier(ctx, provider.BaseUrl, provider.ApiKey)
	if err != nil {
		return &response.ProviderBalanceResponse{Supported: true, Error: err.Error()}, nil
	}
	res.Supported = true
	return res, nil
}

func normalizeProviderType(t string) string {
	return strings.ToLower(strings.TrimSpace(t))
}

// CheckAndAlertBalances 巡检所有开启「低余额预警」的服务商：余额低于阈值时经通知中心(飞书等)告警。
// 由定时任务周期调用；best-effort，单个服务商查询失败不影响其余。
// 告警按服务商去重(6h 窗口)，渠道由管理员在通知中心配置，这里不关心走哪个渠道。
func (s *ProviderService) CheckAndAlertBalances(ctx context.Context) {
	var providers []model.ModelProvider
	if err := global.GVA_DB.WithContext(ctx).
		Where("balance_alert_enabled = ?", true).
		Find(&providers).Error; err != nil {
		global.GVA_LOG.Error("巡检服务商余额预警失败", zap.Error(err))
		return
	}

	for i := range providers {
		p := providers[i]
		querier, ok := balanceRegistry[normalizeProviderType(p.Type)]
		if !ok || strings.TrimSpace(p.ApiKey) == "" {
			continue
		}

		res, err := querier(ctx, p.BaseUrl, p.ApiKey)
		if err != nil {
			global.GVA_LOG.Warn("查询服务商余额失败，跳过预警",
				zap.String("provider", p.Name), zap.Error(err))
			continue
		}

		threshold := p.BalanceAlertThreshold
		if threshold <= 0 {
			threshold = model.DefaultBalanceAlertThreshold
		}
		if res.TotalBalance >= threshold {
			continue
		}

		currency := res.Currency
		if currency == "" {
			currency = "元"
		}
		_, err = notify.Send(notify.SendInput{
			Title: fmt.Sprintf("模型余额预警：%s", p.Name),
			Content: fmt.Sprintf("服务商「%s」当前可用余额 %.2f %s，已低于预警阈值 %.2f，请及时充值。",
				p.Name, res.TotalBalance, currency, threshold),
			Level:          notify.LevelWarning,
			DedupKey:       fmt.Sprintf("mm:balance:low:%d", p.ID),
			DedupWindowSec: balanceAlertDedupWindowSec,
		})
		if err != nil {
			global.GVA_LOG.Warn("发送低余额预警失败", zap.String("provider", p.Name), zap.Error(err))
		}
	}
}

// doAuthedGet 发一条 Bearer 鉴权的 GET 请求，返回状态码与响应体。
func doAuthedGet(ctx context.Context, url, apiKey string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("创建请求失败: %v", err)
	}
	req.Header.Set("Accept", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(err.Error(), "timeout") || strings.Contains(err.Error(), "deadline exceeded") {
			return 0, nil, fmt.Errorf("连接超时")
		}
		return 0, nil, fmt.Errorf("连接失败: %v", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, nil
}

// balanceHTTPError 把非 200 响应转成友好错误（优先取 error.message / message）。
func balanceHTTPError(status int, body []byte) error {
	if msg := extractAPIError(body); msg != "" {
		return fmt.Errorf("查询失败: %s", msg)
	}
	if status == http.StatusUnauthorized || status == http.StatusForbidden {
		return errors.New("API 密钥无效或无权限")
	}
	return fmt.Errorf("查询失败，状态码 %d", status)
}

// parseFloatLoose 宽松解析金额：兼容字符串("12.34")与数字两种 JSON 形态。
func parseFloatLoose(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	case json.Number:
		f, _ := x.Float64()
		return f
	}
	return 0
}

// trimTrailingV1 去掉末尾的 /v1（deepseek 余额接口在根路径，不带 /v1）。
func trimTrailingV1(base string) string {
	base = strings.TrimRight(base, "/")
	return strings.TrimSuffix(base, "/v1")
}

// ensureV1 确保 base 以 /v1 结尾（siliconflow/moonshot 余额接口在 /v1 下）。
func ensureV1(base string) string {
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/v1") {
		return base
	}
	return base + "/v1"
}

// ==================== 各厂商实现 ====================

// queryDeepSeekBalance DeepSeek 余额查询。
// GET {host}/user/balance -> {is_available, balance_infos:[{currency,total_balance,granted_balance,topped_up_balance}]}
// 文档：https://api-docs.deepseek.com/zh-cn/api/get-user-balance
func queryDeepSeekBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := trimTrailingV1(baseUrl) + "/user/balance"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		IsAvailable  bool `json:"is_available"`
		BalanceInfos []struct {
			Currency        string `json:"currency"`
			TotalBalance    string `json:"total_balance"`
			GrantedBalance  string `json:"granted_balance"`
			ToppedUpBalance string `json:"topped_up_balance"`
		} `json:"balance_infos"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}

	res := &response.ProviderBalanceResponse{IsAvailable: r.IsAvailable, Raw: string(body)}
	// 优先取 CNY，否则取第一条
	info := -1
	for i := range r.BalanceInfos {
		if strings.EqualFold(r.BalanceInfos[i].Currency, "CNY") {
			info = i
			break
		}
	}
	if info < 0 && len(r.BalanceInfos) > 0 {
		info = 0
	}
	if info >= 0 {
		b := r.BalanceInfos[info]
		res.Currency = b.Currency
		res.TotalBalance = parseFloatLoose(b.TotalBalance)
		res.GrantedBalance = parseFloatLoose(b.GrantedBalance)
		res.ToppedUpBalance = parseFloatLoose(b.ToppedUpBalance)
	}
	return res, nil
}

// querySiliconFlowBalance 硅基流动余额查询。
// GET {host}/v1/user/info -> {code,status,data:{balance,chargeBalance,totalBalance}}
func querySiliconFlowBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := ensureV1(baseUrl) + "/user/info"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		Status bool `json:"status"`
		Data   struct {
			Balance       string `json:"balance"`
			ChargeBalance string `json:"chargeBalance"`
			TotalBalance  string `json:"totalBalance"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}

	total := parseFloatLoose(r.Data.TotalBalance)
	if total == 0 {
		total = parseFloatLoose(r.Data.Balance)
	}
	return &response.ProviderBalanceResponse{
		IsAvailable:     r.Status && total > 0,
		Currency:        "CNY",
		TotalBalance:    total,
		ToppedUpBalance: parseFloatLoose(r.Data.ChargeBalance),
		Raw:             string(body),
	}, nil
}

// queryMoonshotBalance Moonshot/Kimi 余额查询。
// GET {host}/v1/users/me/balance -> {code,data:{available_balance,voucher_balance,cash_balance},status}
func queryMoonshotBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := ensureV1(baseUrl) + "/users/me/balance"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		Status bool `json:"status"`
		Data   struct {
			AvailableBalance float64 `json:"available_balance"`
			VoucherBalance   float64 `json:"voucher_balance"`
			CashBalance      float64 `json:"cash_balance"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}

	return &response.ProviderBalanceResponse{
		IsAvailable:     r.Data.AvailableBalance > 0,
		Currency:        "CNY",
		TotalBalance:    r.Data.AvailableBalance,
		GrantedBalance:  r.Data.VoucherBalance,
		ToppedUpBalance: r.Data.CashBalance,
		Raw:             string(body),
	}, nil
}

// queryOpenRouterBalance OpenRouter 额度查询。
// GET {host}/credits -> {data:{total_credits,total_usage}}（剩余 = total_credits - total_usage，单位 USD）
func queryOpenRouterBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := strings.TrimRight(baseUrl, "/") + "/credits"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		Data struct {
			TotalCredits float64 `json:"total_credits"`
			TotalUsage   float64 `json:"total_usage"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}

	remaining := r.Data.TotalCredits - r.Data.TotalUsage
	return &response.ProviderBalanceResponse{
		IsAvailable:     remaining > 0,
		Currency:        "USD",
		TotalBalance:    remaining,
		ToppedUpBalance: r.Data.TotalCredits,
		Raw:             string(body),
	}, nil
}

// queryBochaBalance 博查搜索账户余额。
// GET {host}/v1/fund/remaining (Bearer) -> {success, code, data:{remaining}}（remaining 单位元）
// 文档：https://api.bocha.cn/v1/fund/remaining
func queryBochaBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := ensureV1(baseUrl) + "/fund/remaining"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		Success bool `json:"success"`
		Data    struct {
			Remaining any `json:"remaining"` // 兼容数字/字符串
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}

	remaining := parseFloatLoose(r.Data.Remaining)
	return &response.ProviderBalanceResponse{
		IsAvailable:  remaining > 0,
		Currency:     "元",
		TotalBalance: remaining,
		Raw:          string(body),
	}, nil
}

// querySkyhumanBalance 数字人（飞天）账户余额。
// GET {host}/api/v2/fly/account/credit (Bearer) -> 信封字段平铺顶层，剩余积分在 left（也兼容 data.left）。
func querySkyhumanBalance(ctx context.Context, baseUrl, apiKey string) (*response.ProviderBalanceResponse, error) {
	url := strings.TrimRight(baseUrl, "/") + "/api/v2/fly/account/credit"
	status, body, err := doAuthedGet(ctx, url, apiKey)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, balanceHTTPError(status, body)
	}

	var r struct {
		Code    int     `json:"code"`
		Message string  `json:"message"`
		Left    float64 `json:"left"`
		Data    struct {
			Left float64 `json:"left"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("解析余额响应失败: %v", err)
	}
	if r.Code != 0 && r.Message != "" {
		return nil, fmt.Errorf("%s", r.Message)
	}

	left := r.Left
	if left == 0 && r.Data.Left != 0 {
		left = r.Data.Left
	}
	return &response.ProviderBalanceResponse{
		IsAvailable:  left > 0,
		Currency:     "积分",
		TotalBalance: left,
		Raw:          string(body),
	}, nil
}
