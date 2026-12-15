package channel

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Dingtalk 钉钉群机器人适配器。
//
// markdown 消息类型；若配置了 Secret（加签），按钉钉规范在 URL 上拼 timestamp + sign。
// 注意：钉钉签名机制与飞书不同——key=secret、data=timestamp+"\n"+secret，timestamp 为毫秒，
// 且 sign 放在 URL query（飞书是放 body）。
type Dingtalk struct{}

func (d *Dingtalk) Send(webhookURL, secret string, msg Message) error {
	emoji := levelEmoji(msg.Level)
	body := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"title": fmt.Sprintf("%s %s", emoji, msg.Title),
			"text":  fmt.Sprintf("#### %s %s\n\n%s", emoji, msg.Title, msg.Content),
		},
	}

	sendURL := webhookURL
	// 钉钉加签（可选）：sign 拼到 URL query。
	if secret != "" {
		ts := time.Now().UnixMilli()
		sign, err := dingtalkSign(secret, ts)
		if err != nil {
			return fmt.Errorf("钉钉签名失败: %w", err)
		}
		sep := "?"
		if strings.Contains(webhookURL, "?") {
			sep = "&"
		}
		sendURL = fmt.Sprintf("%s%stimestamp=%d&sign=%s", webhookURL, sep, ts, url.QueryEscape(sign))
	}

	data, _, err := postJSON(sendURL, body)
	if err != nil {
		return err
	}

	var ret struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if e := json.Unmarshal(data, &ret); e == nil {
		if ret.ErrCode != 0 {
			return fmt.Errorf("钉钉返回错误: errcode=%d errmsg=%s", ret.ErrCode, ret.ErrMsg)
		}
	}
	return nil
}

// dingtalkSign 钉钉加签：sign = base64(HMAC-SHA256(key=secret, data=timestamp+"\n"+secret))。
func dingtalkSign(secret string, timestampMs int64) (string, error) {
	stringToSign := fmt.Sprintf("%d", timestampMs) + "\n" + secret
	h := hmac.New(sha256.New, []byte(secret))
	if _, err := h.Write([]byte(stringToSign)); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}
