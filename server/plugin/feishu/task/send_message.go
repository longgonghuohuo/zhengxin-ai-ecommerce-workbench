package task

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/plugin"
	"go.uber.org/zap"
)

const (
	TypeSendMessage = "feishu:send_message"
)

type SendMessagePayload struct {
	URL     string `json:"url"`
	Content string `json:"content"`
}

func NewSendMessageTask(url string, content string) (*asynq.Task, error) {
	payload := SendMessagePayload{
		URL:     url,
		Content: content,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化任务载荷失败: %v", err)
	}

	return asynq.NewTask(TypeSendMessage, data), nil
}

func HandleSendMessageTask(ctx context.Context, t *asynq.Task) error {
	var payload SendMessagePayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("解析任务载荷失败: %v", err)
	}

	// 直接在 handler 中实现发送逻辑,避免循环依赖
	timestamp := time.Now().UnixNano()
	sign, _ := genSign(plugin.Config.Token, timestamp)

	msg := map[string]interface{}{
		"timestamp": timestamp,
		"sign":      sign,
		"msg_type":  "text",
		"content": map[string]string{
			"text": payload.Content,
		},
	}

	if err := sendMessage(msg); err != nil {
		global.GVA_LOG.Error("[飞书] 发送消息失败", zap.Error(err))
		return err
	}

	return nil
}

// genSign 生成飞书签名
func genSign(secret string, timestamp int64) (string, error) {
	stringToSign := fmt.Sprintf("%v", timestamp) + "\n" + secret
	var data []byte
	h := hmac.New(sha256.New, []byte(stringToSign))
	_, err := h.Write(data)
	if err != nil {
		return "", err
	}
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return signature, nil
}

// sendMessage 发送飞书消息
func sendMessage(msg interface{}) error {
	client := &http.Client{}
	body := bytes.NewBuffer(nil)
	err := json.NewEncoder(body).Encode(msg)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, plugin.Config.Url, body)
	if err != nil {
		return err
	}
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	result, err := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		return fmt.Errorf("http code %d: %s", res.StatusCode, string(result))
	}
	if err != nil {
		return err
	}

	type responseStruct struct {
		ErrCode int `json:"errcode"`
	}
	var ret responseStruct

	if err := json.Unmarshal(result, &ret); err != nil {
		return err
	}

	if ret.ErrCode != 0 {
		return fmt.Errorf("errcode %d: %s", ret.ErrCode, string(result))
	}

	return nil
}
