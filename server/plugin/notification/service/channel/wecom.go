package channel

import (
	"encoding/json"
	"fmt"
)

// Wecom 企业微信群机器人适配器。
//
// 企微群机器人无签名密钥（webhook 自带 key 参数），消息体为 markdown 类型，
// POST 到 WebhookURL：{"msgtype":"markdown","markdown":{"content":"..."}}。
type Wecom struct{}

func (w *Wecom) Send(webhookURL, _ string, msg Message) error {
	content := fmt.Sprintf("%s **%s**\n%s", levelEmoji(msg.Level), msg.Title, msg.Content)

	body := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": content,
		},
	}

	data, _, err := postJSON(webhookURL, body)
	if err != nil {
		return err
	}

	var ret struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if e := json.Unmarshal(data, &ret); e == nil {
		if ret.ErrCode != 0 {
			return fmt.Errorf("企微返回错误: errcode=%d errmsg=%s", ret.ErrCode, ret.ErrMsg)
		}
	}
	return nil
}
