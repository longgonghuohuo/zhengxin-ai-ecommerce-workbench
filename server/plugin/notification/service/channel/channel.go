package channel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Message 是渠道无关的通知内容，由 Service 组装后交给各适配器格式化。
type Message struct {
	Title   string
	Content string
	Level   string // info / warning / error
	// AsCard 富卡片渲染：正文是 markdown 时置 true，支持的渠道(飞书)会发交互式卡片
	// (彩色标题 + lark_md 渲染正文)；不支持的渠道退化为纯文本。
	AsCard bool
}

// Adapter 渠道适配器：把 Message 格式化成该渠道消息体并 POST 到 webhook。
type Adapter interface {
	// Send 发送一条消息。webhookURL 已在调用前完成 SSRF 校验。
	Send(webhookURL, secret string, msg Message) error
}

// levelEmoji 给级别配一个图标，便于群里一眼看出严重度。
func levelEmoji(level string) string {
	switch level {
	case "error":
		return "🔴"
	case "warning":
		return "🟡"
	default:
		return "🔵"
	}
}

// postJSON 通用 webhook POST，带超时。返回响应体供各适配器解析 errcode。
func postJSON(webhookURL string, body any) ([]byte, int, error) {
	buf := bytes.NewBuffer(nil)
	if err := json.NewEncoder(buf).Encode(body); err != nil {
		return nil, 0, err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodPost, webhookURL, buf)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusOK {
		return data, res.StatusCode, fmt.Errorf("webhook 返回非 200: %d", res.StatusCode)
	}
	return data, res.StatusCode, nil
}

// New 按类型返回对应渠道适配器，未知类型返回 nil。
func New(channelType string) Adapter {
	switch channelType {
	case "feishu":
		return &Feishu{}
	case "wecom":
		return &Wecom{}
	case "dingtalk":
		return &Dingtalk{}
	case "email":
		return &Email{}
	default:
		return nil
	}
}
