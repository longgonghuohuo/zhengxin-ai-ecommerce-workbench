package service

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/hibiken/asynq"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"go.uber.org/zap"
)

// FeishuReplyTaskType 飞书机器人回复任务类型
const FeishuReplyTaskType = "agent:feishu_bot_reply"

// feishuReplyPayload 入队载荷
type feishuReplyPayload struct {
	BotID     uint   `json:"botID"`
	ChatID    string `json:"chatID"`
	Text      string `json:"text"`
	MessageID string `json:"messageID"`
}

// 流式卡片更新节流间隔（飞书卡片更新有 QPS 限制，避免过密 Patch）
const feishuCardPatchInterval = 700 * time.Millisecond

var (
	mdImageRe   = regexp.MustCompile(`!\[[^\]]*\]\((https?://[^)\s]+)\)`)
	bareImageRe = regexp.MustCompile(`https?://[^\s)]+\.(?:png|jpe?g|webp|gif)(?:\?[^\s)]*)?`)
)

// enqueueFeishuReply 入队回复任务；无 asynq 时退化为后台 goroutine（保证无 Redis 也能用）。
func enqueueFeishuReply(p feishuReplyPayload) {
	payload, err := json.Marshal(p)
	if err != nil {
		global.GVA_LOG.Error("飞书回复任务序列化失败", zap.Error(err))
		return
	}
	if global.GVA_ASYNQ_CLIENT == nil {
		go processFeishuReply(context.Background(), p)
		return
	}
	task := asynq.NewTask(FeishuReplyTaskType, payload)
	// 用 messageID 做幂等 TaskID，飞书重发的同一条消息不会重复入队
	opts := []asynq.Option{asynq.Queue("default"), asynq.MaxRetry(2)}
	if p.MessageID != "" {
		opts = append(opts, asynq.TaskID("feishu:"+p.MessageID), asynq.Retention(10*time.Minute))
	}
	if _, err := global.GVA_ASYNQ_CLIENT.Enqueue(task, opts...); err != nil {
		// TaskID 冲突 = 已入队同一消息，属正常去重，不当错误
		if err == asynq.ErrTaskIDConflict || err == asynq.ErrDuplicateTask {
			return
		}
		global.GVA_LOG.Warn("飞书回复任务入队失败，改用内联处理", zap.Error(err))
		go processFeishuReply(context.Background(), p)
	}
}

// HandleFeishuReplyTask asynq 处理器
func HandleFeishuReplyTask(ctx context.Context, t *asynq.Task) error {
	var p feishuReplyPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		global.GVA_LOG.Error("飞书回复任务反序列化失败", zap.Error(err))
		return nil // 脏数据不重试
	}
	processFeishuReply(ctx, p)
	return nil
}

// processFeishuReply 真正干活：发思考卡片 → 跑 agent/project（流式 Patch）→ 成稿 → 发图。
func processFeishuReply(ctx context.Context, p feishuReplyPayload) {
	defer func() {
		if r := recover(); r != nil {
			global.GVA_LOG.Error("飞书回复任务 panic", zap.Any("panic", r), zap.Uint("botID", p.BotID))
		}
	}()

	bot, err := FeishuBot.Get(p.BotID)
	if err != nil || !bot.Enabled {
		return
	}

	// 生成脱离请求生命周期、带兜底超时的 ctx（避免 worker 关停打断/泄漏）
	genCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Minute)
	defer cancel()

	FeishuBot.touchLastEvent(p.BotID)

	// 1) 续聊会话
	sessionID, err := FeishuBot.resolveSession(genCtx, bot, p.ChatID)
	if err != nil {
		global.GVA_LOG.Error("飞书机器人会话解析失败", zap.Error(err), zap.Uint("botID", p.BotID))
		_, _ = feishuSendCard(genCtx, bot, p.ChatID, "⚠️ 会话初始化失败，请稍后再试")
		return
	}

	// 2) 先发「正在思考」占位卡片
	thinkingID, err := feishuSendCard(genCtx, bot, p.ChatID, "正在思考…")
	if err != nil {
		global.GVA_LOG.Error("飞书发送占位卡片失败", zap.Error(err), zap.Uint("botID", p.BotID))
		return
	}

	// 3) 跑一轮，emit 增量节流更新卡片（打字机）
	var (
		buf       strings.Builder
		lastPatch time.Time
	)
	emit := func(delta string) {
		buf.WriteString(delta)
		if thinkingID == "" {
			return
		}
		if time.Since(lastPatch) < feishuCardPatchInterval {
			return
		}
		lastPatch = time.Now()
		if perr := feishuPatchCard(genCtx, bot, thinkingID, buf.String()+" ▍"); perr != nil {
			global.GVA_LOG.Debug("飞书流式更新卡片失败(忽略)", zap.Error(perr))
		}
	}

	fullText, _, runErr := RunBotChatTurn(genCtx, sessionID, p.Text, emit)
	if runErr != nil {
		errMsg := "⚠️ 处理失败：" + runErr.Error()
		feishuFinalize(genCtx, bot, p.ChatID, thinkingID, errMsg)
		return
	}

	// 4) 成稿：抽图、清洗文本，最终更新卡片
	cleanText, imageURLs := extractImageURLsAndClean(fullText)
	if strings.TrimSpace(cleanText) == "" {
		if len(imageURLs) > 0 {
			cleanText = "[图片]"
		} else {
			cleanText = "（无内容）"
		}
	}
	feishuFinalize(genCtx, bot, p.ChatID, thinkingID, cleanText)

	// 5) 图片单独以图片消息下发（卡片 markdown 不渲染外链图）
	for _, u := range imageURLs {
		if ierr := feishuSendImageByURL(genCtx, bot, p.ChatID, u); ierr != nil {
			global.GVA_LOG.Warn("飞书发送图片失败", zap.Error(ierr), zap.String("url", u))
		}
	}
}

// extractImageURLsAndClean 从最终文本里抽出图片 URL（markdown 图 + 裸图链），
// 并把 markdown 图语法从卡片文本中移除（卡片 markdown 不渲染外链图，改走图片消息）。
func extractImageURLsAndClean(text string) (clean string, urls []string) {
	seen := map[string]struct{}{}
	add := func(u string) {
		if u == "" {
			return
		}
		if _, ok := seen[u]; ok {
			return
		}
		seen[u] = struct{}{}
		urls = append(urls, u)
	}
	for _, m := range mdImageRe.FindAllStringSubmatch(text, -1) {
		if len(m) > 1 {
			add(m[1])
		}
	}
	clean = mdImageRe.ReplaceAllString(text, "")
	for _, u := range bareImageRe.FindAllString(clean, -1) {
		add(u)
	}
	return strings.TrimSpace(clean), urls
}

// feishuFinalize 把占位卡片更新为最终文本；没有占位卡片(发送失败)则补发一张。
func feishuFinalize(ctx context.Context, bot *model.AgentFeishuBot, chatID, messageID, markdown string) {
	if messageID != "" {
		if err := feishuPatchCard(ctx, bot, messageID, markdown); err == nil {
			return
		} else {
			global.GVA_LOG.Warn("飞书最终更新卡片失败，改为补发", zap.Error(err))
		}
	}
	if _, err := feishuSendCard(ctx, bot, chatID, markdown); err != nil {
		global.GVA_LOG.Error("飞书补发卡片失败", zap.Error(err))
	}
}
