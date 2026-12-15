package service

import (
	"bytes"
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
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/feishu/plugin"
	"go.uber.org/zap"
)

type feishu struct{}

// SendTextMessage 发送飞书文字信息
func (e *feishu) SendTextMessage(content string) (err error) {
	timestamp := time.Now().UnixNano()
	sign, _ := genSign(plugin.Config.Token, timestamp)
	msg := map[string]interface{}{
		"timestamp": timestamp,
		"sign":      sign,
		"msg_type":  "text",
		"content": map[string]string{
			"text": content,
		},
	}
	return sendMessage(msg)
}

// SendPostMessage 发送飞书富文本信息
func (e *feishu) SendPostMessage(content interface{}) (err error) {
	timestamp := time.Now().UnixNano()
	sign, _ := genSign(plugin.Config.Token, timestamp)
	msg := map[string]interface{}{
		"timestamp": timestamp,
		"sign":      sign,
		"msg_type":  "post",
		"content":   content,
	}
	return sendMessage(msg)
}

// GetConfig 获取飞书配置
func (e *feishu) GetConfig() interface{} {
	return plugin.Config
}

// UpdateConfig 更新飞书配置
func (e *feishu) UpdateConfig(config response.ConfigRequest) error {
	plugin.Config.Token = config.Token
	plugin.Config.Url = config.Url
	// 更新全局配置（兼容旧代码）
	plugin.Config.Token = config.Token
	plugin.Config.Url = config.Url
	return nil
}

// SendTextMessageAt 在指定时间发送飞书文本消息
// scheduleTime: 指定的发送时间
// content: 消息内容
// 返回: taskID (用于取消任务), error
func (e *feishu) SendTextMessageAt(scheduleTime time.Time, content string) (string, error) {
	// 验证时间
	if scheduleTime.Before(time.Now()) {
		return "", fmt.Errorf("发送时间不能早于当前时间")
	}

	// 创建任务 Payload
	type SendMessagePayload struct {
		URL     string `json:"url"`
		Content string `json:"content"`
	}
	payload := SendMessagePayload{
		URL:     "",
		Content: content,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化任务载荷失败: %v", err)
	}

	// 创建 Asynq 任务
	messageTask := asynq.NewTask("feishu:send_message", data)

	// 发送到 Asynq 队列
	info, err := global.GVA_ASYNQ_CLIENT.Enqueue(
		messageTask,
		asynq.ProcessAt(scheduleTime), // 指定时间执行
		asynq.Queue("default"),
	)
	if err != nil {
		return "", fmt.Errorf("任务入队失败: %v", err)
	}

	global.GVA_LOG.Info("[飞书] 定时消息任务已创建",
		zap.String("taskID", info.ID),
		zap.Time("scheduleTime", scheduleTime))

	return info.ID, nil
}

// SendTextMessageAfter 在指定延时后发送飞书文本消息
// delay: 延时时长 (例如: 2*time.Minute, 1*time.Hour)
// content: 消息内容
// 返回: taskID (用于取消任务), error
func (e *feishu) SendTextMessageAfter(delay time.Duration, content string) (string, error) {
	// 创建任务 Payload
	type SendMessagePayload struct {
		URL     string `json:"url"`
		Content string `json:"content"`
	}
	payload := SendMessagePayload{
		URL:     "",
		Content: content,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("序列化任务载荷失败: %v", err)
	}

	// 创建 Asynq 任务
	messageTask := asynq.NewTask("feishu:send_message", data)

	// 发送到 Asynq 队列
	info, err := global.GVA_ASYNQ_CLIENT.Enqueue(
		messageTask,
		asynq.ProcessIn(delay), // 延时执行
		asynq.Queue("default"),
	)
	if err != nil {
		return "", fmt.Errorf("任务入队失败: %v", err)
	}

	return info.ID, nil
}

// CancelScheduledMessage 取消定时消息任务
// taskID: 任务ID (由 SendTextMessageAt 或 SendTextMessageAfter 返回)
func (e *feishu) CancelScheduledMessage(taskID string) error {
	err := global.GVA_ASYNQ_INSPECTOR.DeleteTask("default", taskID)
	if err != nil {
		return fmt.Errorf("取消任务失败: %v", err)
	}

	global.GVA_LOG.Info("[飞书] 定时消息任务已取消", zap.String("taskID", taskID))
	return nil
}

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
		return fmt.Errorf("send feishu message failed, %s", httpErrorMessage(req, res, result, "http code is not 200"))
	}
	if err != nil {
		return fmt.Errorf("send feishu message failed, %s", httpErrorMessage(req, res, result, err.Error()))
	}

	type responseStruct struct {
		ErrCode int `json:"errcode"`
	}
	var ret responseStruct

	if err := json.Unmarshal(result, &ret); err != nil {
		return fmt.Errorf("send feishu message failed, %s", httpErrorMessage(req, res, result, err.Error()))
	}

	if ret.ErrCode != 0 {
		return fmt.Errorf("send feishu message failed, %s", httpErrorMessage(req, res, result, "errcode is not 0"))
	}

	return nil
}

func httpErrorMessage(request *http.Request, response *http.Response, body []byte, error string) string {
	return fmt.Sprintf(
		"http request failure, error: %s, status code: %d, %s %s, body:\n%s",
		error,
		response.StatusCode,
		request.Method,
		request.URL.String(),
		string(body),
	)
}

func genSign(secret string, timestamp int64) (string, error) {
	//timestamp + key 做sha256, 再进行base64 encode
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
