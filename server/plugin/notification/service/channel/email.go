package channel

import (
	"fmt"
	"strings"

	emailUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/email/utils"
)

// Email 邮箱适配器。
//
// 复用 email 插件的 SMTP 发送能力（utils.Email，系统级 config.yaml 配置 SMTP）。
// 与 webhook 类渠道不同：不走 postJSON / SSRF，签名密钥不适用。
//
// 为了适配统一的 Adapter 接口，这里复用 Send 的第一个形参承载「收件人列表」：
// 即 webhookURL 形参在 email 渠道下实际是 Recipients（逗号分隔），secret 忽略。
// Service 层会针对 email 类型显式传 ch.Recipients。
type Email struct{}

// Send 把消息以 HTML 邮件形式发给 recipients（逗号分隔）。
//
//	recipients 形参对应 Adapter.Send 的 webhookURL 位置；email 渠道复用该形参传收件人。
func (e *Email) Send(recipients, _ string, msg Message) error {
	recipients = strings.TrimSpace(recipients)
	if recipients == "" {
		return fmt.Errorf("邮箱收件人为空")
	}
	subject := fmt.Sprintf("%s %s", levelEmoji(msg.Level), msg.Title)
	body := buildEmailBody(msg)
	// utils.Email 内部按逗号 split 收件人，逐个发送（系统级 SMTP 配置）。
	if err := emailUtils.Email(recipients, subject, body); err != nil {
		return fmt.Errorf("邮件发送失败: %w", err)
	}
	return nil
}

// buildEmailBody 把 Message 渲染成简单 HTML 正文（带级别图标）。
func buildEmailBody(msg Message) string {
	content := msg.Content
	// 邮件正文用 <br> 还原换行，避免 HTML 折叠空白。
	content = strings.ReplaceAll(content, "\n", "<br/>")
	return fmt.Sprintf(
		"<div style=\"font-family:-apple-system,Segoe UI,Helvetica,Arial,sans-serif;font-size:14px;line-height:1.6;color:#1f2329\">"+
			"<p style=\"font-size:16px;font-weight:600\">%s 【%s】</p>"+
			"<div>%s</div>"+
			"</div>",
		levelEmoji(msg.Level), msg.Title, content,
	)
}
