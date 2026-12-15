package service

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"go.uber.org/zap"
)

// WecomReplyTaskType 企微机器人回复任务类型
const WecomReplyTaskType = "agent:wecom_bot_reply"

// wecomMaxRunes 单条企微消息的安全长度（企微文本/markdown 上限 2048 字节，中文约 680 字，留余量按字数切）
const wecomMaxRunes = 600

type wecomReplyPayload struct {
	BotID  uint   `json:"botID"`
	ToUser string `json:"toUser"`
	Text   string `json:"text"`
	MsgID  string `json:"msgID"`
}

// enqueueWecomReply 入队；无 asynq 时退化为后台 goroutine。
func enqueueWecomReply(p wecomReplyPayload) {
	payload, err := json.Marshal(p)
	if err != nil {
		global.GVA_LOG.Error("企微回复任务序列化失败", zap.Error(err))
		return
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		go processWecomReply(context.Background(), p)
		return
	}
	task := asynq.NewTask(WecomReplyTaskType, payload)
	opts := []asynq.Option{asynq.Queue("default"), asynq.MaxRetry(2)}
	if p.MsgID != "" {
		opts = append(opts, asynq.TaskID("wecom:"+p.MsgID), asynq.Retention(10*time.Minute))
	}
	if _, err := global.GVA_ASYNQ_CLIENT.Enqueue(task, opts...); err != nil {
		if err == asynq.ErrTaskIDConflict || err == asynq.ErrDuplicateTask {
			return
		}
		global.GVA_LOG.Warn("企微回复任务入队失败，改用内联处理", zap.Error(err))
		go processWecomReply(context.Background(), p)
	}
}

// HandleWecomReplyTask asynq 处理器
func HandleWecomReplyTask(ctx context.Context, t *asynq.Task) error {
	var p wecomReplyPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		global.GVA_LOG.Error("企微回复任务反序列化失败", zap.Error(err))
		return nil
	}
	processWecomReply(ctx, p)
	return nil
}

// processWecomReply 跑 agent/project → 主动发消息回复（企微消息不可编辑，故一次性发最终结果，按长度分条）。
func processWecomReply(ctx context.Context, p wecomReplyPayload) {
	defer func() {
		if r := recover(); r != nil {
			global.GVA_LOG.Error("企微回复任务 panic", zap.Any("panic", r), zap.Uint("botID", p.BotID))
		}
	}()

	bot, err := WecomBot.Get(p.BotID)
	if err != nil || !bot.Enabled {
		return
	}
	genCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()
	WecomBot.touchLastEvent(p.BotID)

	sessionID, err := WecomBot.resolveSession(genCtx, bot, p.ToUser)
	if err != nil {
		global.GVA_LOG.Error("企微会话解析失败", zap.Error(err), zap.Uint("botID", p.BotID))
		_ = wecomSendText(genCtx, bot, p.ToUser, "⚠️ 会话初始化失败，请稍后再试")
		return
	}

	fullText, _, runErr := RunBotChatTurn(genCtx, sessionID, p.Text, nil)
	if runErr != nil {
		_ = wecomSendText(genCtx, bot, p.ToUser, "⚠️ 处理失败："+runErr.Error())
		return
	}

	// 抽图（企微 v1 不上传媒体，图片以链接形式附在文末）+ 清洗
	clean, imageURLs := extractImageURLsAndClean(fullText)
	content := strings.TrimSpace(clean)
	for _, u := range imageURLs {
		content += "\n[图片] " + u
	}
	if strings.TrimSpace(content) == "" {
		content = "（无内容）"
	}

	wecomSendChunked(genCtx, bot, p.ToUser, content)
}

// wecomSendChunked 按 wecomMaxRunes 分条发送：单条用 markdown(桌面端更美)，多条用纯文本逐条发。
func wecomSendChunked(ctx context.Context, bot *model.AgentWecomBot, toUser, content string) {
	runes := []rune(content)
	if len(runes) <= wecomMaxRunes {
		if err := wecomSendMarkdown(ctx, bot, toUser, content); err != nil {
			global.GVA_LOG.Warn("企微发 markdown 失败，回退文本", zap.Error(err))
			_ = wecomSendText(ctx, bot, toUser, content)
		}
		return
	}
	for i := 0; i < len(runes); i += wecomMaxRunes {
		end := i + wecomMaxRunes
		if end > len(runes) {
			end = len(runes)
		}
		if err := wecomSendText(ctx, bot, toUser, string(runes[i:end])); err != nil {
			global.GVA_LOG.Warn("企微分条发送失败", zap.Error(err), zap.Uint("botID", bot.ID))
		}
	}
}
