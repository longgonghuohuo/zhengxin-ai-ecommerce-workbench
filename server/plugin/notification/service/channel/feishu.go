package channel

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

// Feishu 飞书群机器人适配器。
//
// 使用 text 消息类型；若配置了 Secret，则按飞书规范带 timestamp + sign 签名
// （抄 server/plugin/feishu 的 HMAC-SHA256 写法）。
type Feishu struct{}

func (f *Feishu) Send(webhookURL, secret string, msg Message) error {
	var body map[string]any
	if msg.AsCard {
		body = f.cardBody(msg)
	} else {
		text := fmt.Sprintf("%s 【%s】%s", levelEmoji(msg.Level), msg.Title, msg.Content)
		body = map[string]any{
			"msg_type": "text",
			"content": map[string]string{
				"text": text,
			},
		}
	}

	// 飞书签名校验（可选）：timestamp + secret 做 HMAC-SHA256 再 base64。
	if secret != "" {
		ts := time.Now().Unix()
		sign, err := feishuSign(secret, ts)
		if err != nil {
			return fmt.Errorf("飞书签名失败: %w", err)
		}
		body["timestamp"] = fmt.Sprintf("%d", ts)
		body["sign"] = sign
	}

	data, _, err := postJSON(webhookURL, body)
	if err != nil {
		return err
	}

	var ret struct {
		Code    int    `json:"code"`
		Msg     string `json:"msg"`
		ErrCode int    `json:"errcode"`
	}
	if e := json.Unmarshal(data, &ret); e == nil {
		if ret.Code != 0 || ret.ErrCode != 0 {
			return fmt.Errorf("飞书返回错误: code=%d errcode=%d msg=%s", ret.Code, ret.ErrCode, ret.Msg)
		}
	}
	return nil
}

// cardBody 组装飞书交互式卡片：彩色标题(按级别) + lark_md 渲染的 markdown 正文。
// AI 出的复盘文档本就是 markdown，卡片能原生渲染(加粗/列表/分割线)，比纯文本可读性高很多。
func (f *Feishu) cardBody(msg Message) map[string]any {
	header := map[string]any{
		"title": map[string]string{
			"tag":     "plain_text",
			"content": fmt.Sprintf("%s %s", levelEmoji(msg.Level), msg.Title),
		},
		"template": feishuHeaderColor(msg.Level),
	}
	elements := []any{
		map[string]any{
			"tag": "markdown",
			// 飞书 markdown 元素直接吃 GitHub 风格 markdown。
			"content": msg.Content,
		},
	}
	return map[string]any{
		"msg_type": "interactive",
		"card": map[string]any{
			"config":   map[string]any{"wide_screen_mode": true},
			"header":   header,
			"elements": elements,
		},
	}
}

// feishuHeaderColor 按级别给卡片标题配色：info=蓝 / warning=橙 / error=红。
func feishuHeaderColor(level string) string {
	switch level {
	case "error":
		return "red"
	case "warning":
		return "orange"
	default:
		return "blue"
	}
}

// feishuSign 飞书自定义机器人签名：HMAC-SHA256(key=timestamp+"\n"+secret, data=空) 再 base64。
func feishuSign(secret string, timestamp int64) (string, error) {
	stringToSign := fmt.Sprintf("%d", timestamp) + "\n" + secret
	h := hmac.New(sha256.New, []byte(stringToSign))
	if _, err := h.Write([]byte{}); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}
