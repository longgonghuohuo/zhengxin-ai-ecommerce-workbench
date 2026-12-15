package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"go.uber.org/zap"
)

// feishuClientCache 缓存 *lark.Client（每个 client 自带 tenant_access_token 缓存，
// 复用可避免每条消息都重新换 token）。按 appID+secret 缓存，凭证变更自动失效。
var feishuClientCache sync.Map // key: appID+"\x00"+appSecret -> *lark.Client

func feishuClient(bot *model.AgentFeishuBot) *lark.Client {
	key := bot.AppID + "\x00" + bot.AppSecret
	if v, ok := feishuClientCache.Load(key); ok {
		return v.(*lark.Client)
	}
	cli := lark.NewClient(bot.AppID, bot.AppSecret)
	actual, _ := feishuClientCache.LoadOrStore(key, cli)
	return actual.(*lark.Client)
}

// buildMarkdownCard 构造一张 markdown 交互卡片的 content JSON（飞书 interactive 消息体）。
func buildMarkdownCard(markdown string) string {
	if markdown == "" {
		markdown = "​" // 零宽字符占位，避免空 content 被飞书拒绝
	}
	card := map[string]any{
		"config": map[string]any{"wide_screen_mode": true},
		"elements": []any{
			map[string]any{"tag": "markdown", "content": markdown},
		},
	}
	b, _ := json.Marshal(card)
	return string(b)
}

// feishuSendCard 发送一张 markdown 交互卡片，返回 message_id（供后续流式 Patch 更新）。
func feishuSendCard(ctx context.Context, bot *model.AgentFeishuBot, chatID, markdown string) (string, error) {
	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType("chat_id").
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(chatID).
			MsgType(larkim.MsgTypeInteractive).
			Content(buildMarkdownCard(markdown)).
			Build()).
		Build()
	resp, err := feishuClient(bot).Im.Message.Create(ctx, req)
	if err != nil {
		return "", err
	}
	if !resp.Success() {
		return "", fmt.Errorf("飞书发卡片失败: code=%d msg=%s", resp.Code, resp.Msg)
	}
	if resp.Data != nil && resp.Data.MessageId != nil {
		return *resp.Data.MessageId, nil
	}
	return "", nil
}

// feishuPatchCard 更新已发出卡片的内容（流式打字机 / 最终成稿）。
func feishuPatchCard(ctx context.Context, bot *model.AgentFeishuBot, messageID, markdown string) error {
	if messageID == "" {
		return fmt.Errorf("messageID 为空")
	}
	req := larkim.NewPatchMessageReqBuilder().
		MessageId(messageID).
		Body(larkim.NewPatchMessageReqBodyBuilder().
			Content(buildMarkdownCard(markdown)).
			Build()).
		Build()
	resp, err := feishuClient(bot).Im.Message.Patch(ctx, req)
	if err != nil {
		return err
	}
	if !resp.Success() {
		return fmt.Errorf("飞书更新卡片失败: code=%d msg=%s", resp.Code, resp.Msg)
	}
	return nil
}

// feishuSendImageByURL 下载图片 URL → 上传飞书拿 image_key → 发图片消息。
func feishuSendImageByURL(ctx context.Context, bot *model.AgentFeishuBot, chatID, imageURL string) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return err
	}
	httpResp, err := (&http.Client{Timeout: 30 * time.Second}).Do(httpReq)
	if err != nil {
		return err
	}
	defer httpResp.Body.Close()
	if httpResp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载图片失败: status=%d url=%s", httpResp.StatusCode, imageURL)
	}

	upReq := larkim.NewCreateImageReqBuilder().
		Body(larkim.NewCreateImageReqBodyBuilder().
			ImageType(larkim.CreateImageImageTypeMessage).
			Image(httpResp.Body).
			Build()).
		Build()
	upResp, err := feishuClient(bot).Im.Image.Create(ctx, upReq)
	if err != nil {
		return err
	}
	if !upResp.Success() || upResp.Data == nil || upResp.Data.ImageKey == nil {
		return fmt.Errorf("上传图片失败: code=%d msg=%s", upResp.Code, upResp.Msg)
	}

	content, _ := json.Marshal(map[string]string{"image_key": *upResp.Data.ImageKey})
	msgReq := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType("chat_id").
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(chatID).
			MsgType(larkim.MsgTypeImage).
			Content(string(content)).
			Build()).
		Build()
	msgResp, err := feishuClient(bot).Im.Message.Create(ctx, msgReq)
	if err != nil {
		return err
	}
	if !msgResp.Success() {
		return fmt.Errorf("飞书发图片消息失败: code=%d msg=%s", msgResp.Code, msgResp.Msg)
	}
	return nil
}

// feishuTestConnectivity 用 app_id/app_secret 换 tenant_access_token 来校验凭证是否可用
// （管理 UI 的「连通自测」按钮）。直接打官方 token 端点，只依赖应用凭证、不需要任何业务权限，
// 避免用 Chat.List 之类带 scope 的接口导致「凭证对但缺权限」的假失败。
func feishuTestConnectivity(ctx context.Context, bot *model.AgentFeishuBot) error {
	body, _ := json.Marshal(map[string]string{"app_id": bot.AppID, "app_secret": bot.AppSecret})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal",
		strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var out struct {
		Code int    `json:"code"`
		Msg  string `json:"msg"`
	}
	if derr := json.NewDecoder(resp.Body).Decode(&out); derr != nil {
		return fmt.Errorf("解析飞书响应失败: %v", derr)
	}
	if out.Code != 0 {
		return fmt.Errorf("凭证校验失败: code=%d msg=%s", out.Code, out.Msg)
	}
	global.GVA_LOG.Info("飞书机器人连通自测通过", zap.String("appID", bot.AppID))
	return nil
}
