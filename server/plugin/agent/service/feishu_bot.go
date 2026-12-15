package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	httpserverext "github.com/larksuite/oapi-sdk-go/v3/core/httpserverext"
	dispatcher "github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
)

var FeishuBot = new(feishuBotService)

type feishuBotService struct{}

// feishuDispatcherCache 每个 bot 缓存一个 SDK 事件分发器（含 challenge 校验/解密/验签）。
// sig 记录凭证签名，凭证变更时重建。
var feishuDispatcherCache sync.Map // botID(uint) -> *feishuDispatcherEntry

type feishuDispatcherEntry struct {
	sig     string
	handler func(http.ResponseWriter, *http.Request)
}

// feishuSeen 入站事件去重（飞书无 200 会重试；网络抖动也可能重发）。messageID -> unixNano。
var feishuSeen sync.Map

var feishuMentionRe = regexp.MustCompile(`@_(user_\d+|all)`)

// ============================ CRUD ============================

func newCallbackToken() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")
}

func (s *feishuBotService) validateTarget(targetType, targetUUID string) error {
	switch targetType {
	case model.FeishuBotTargetAgent:
		var cnt int64
		if err := global.GVA_DB.Table("agents").Where("uuid::text = ?", targetUUID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			return errors.New("绑定的智能体不存在")
		}
	case model.FeishuBotTargetProject:
		var cnt int64
		if err := global.GVA_DB.Table("agent_projects").Where("uuid = ?", targetUUID).Count(&cnt).Error; err != nil {
			return err
		}
		if cnt == 0 {
			return errors.New("绑定的项目不存在")
		}
	default:
		return errors.New("无效的对接目标类型(仅支持 agent/project)")
	}
	return nil
}

func (s *feishuBotService) Create(req request.CreateFeishuBotRequest, createdBy *uint) (*model.AgentFeishuBot, error) {
	if err := s.validateTarget(req.TargetType, req.TargetUUID); err != nil {
		return nil, err
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	bot := &model.AgentFeishuBot{
		Name:              strings.TrimSpace(req.Name),
		AppID:             strings.TrimSpace(req.AppID),
		AppSecret:         strings.TrimSpace(req.AppSecret),
		VerificationToken: strings.TrimSpace(req.VerificationToken),
		EncryptKey:        strings.TrimSpace(req.EncryptKey),
		CallbackToken:     newCallbackToken(),
		TargetType:        req.TargetType,
		TargetUUID:        req.TargetUUID,
		Mode:              normalizeFeishuMode(req.Mode),
		Enabled:           enabled,
		CreatedBy:         createdBy,
	}
	if err := global.GVA_DB.Create(bot).Error; err != nil {
		return nil, fmt.Errorf("创建飞书机器人绑定失败: %v", err)
	}
	// 长连接模式：立即建连
	s.startWS(bot)
	return bot, nil
}

// normalizeFeishuMode 把入站方式归一化为 callback / websocket，未知一律 callback。
func normalizeFeishuMode(mode string) string {
	if strings.TrimSpace(mode) == model.FeishuBotModeWebsocket {
		return model.FeishuBotModeWebsocket
	}
	return model.FeishuBotModeCallback
}

func (s *feishuBotService) Update(req request.UpdateFeishuBotRequest) (*model.AgentFeishuBot, error) {
	var bot model.AgentFeishuBot
	if err := global.GVA_DB.First(&bot, req.ID).Error; err != nil {
		return nil, errors.New("绑定不存在")
	}
	before := bot // 捕获旧值，判断长连接是否需要重连
	if strings.TrimSpace(req.Mode) != "" {
		bot.Mode = normalizeFeishuMode(req.Mode)
	}
	if strings.TrimSpace(req.Name) != "" {
		bot.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.AppID) != "" {
		bot.AppID = strings.TrimSpace(req.AppID)
	}
	// 密钥类字段：留空 = 不修改（前端展示脱敏，未改动不回传）
	if strings.TrimSpace(req.AppSecret) != "" {
		bot.AppSecret = strings.TrimSpace(req.AppSecret)
	}
	if strings.TrimSpace(req.VerificationToken) != "" {
		bot.VerificationToken = strings.TrimSpace(req.VerificationToken)
	}
	if strings.TrimSpace(req.EncryptKey) != "" {
		bot.EncryptKey = strings.TrimSpace(req.EncryptKey)
	}
	if req.Enabled != nil {
		bot.Enabled = *req.Enabled
	}
	if err := global.GVA_DB.Save(&bot).Error; err != nil {
		return nil, fmt.Errorf("更新失败: %v", err)
	}
	feishuDispatcherCache.Delete(bot.ID) // 凭证可能变了，下次回调重建分发器

	// 长连接：仅当影响连接的字段(模式/凭证/启用)变化时才重连，避免改个备注名也断连
	if before.Mode != bot.Mode ||
		before.AppID != bot.AppID ||
		before.AppSecret != bot.AppSecret ||
		before.Enabled != bot.Enabled {
		s.stopWS(bot.ID)
		s.startWS(&bot) // 非 websocket / 未启用时是 no-op
	}
	return &bot, nil
}

func (s *feishuBotService) Delete(id uint) error {
	if err := global.GVA_DB.Delete(&model.AgentFeishuBot{}, id).Error; err != nil {
		return err
	}
	feishuDispatcherCache.Delete(id)
	s.stopWS(id)
	return nil
}

func (s *feishuBotService) List(req request.ListFeishuBotRequest) ([]model.AgentFeishuBot, error) {
	db := global.GVA_DB.Model(&model.AgentFeishuBot{})
	if strings.TrimSpace(req.TargetType) != "" {
		db = db.Where("target_type = ?", req.TargetType)
	}
	if strings.TrimSpace(req.TargetUUID) != "" {
		db = db.Where("target_uuid = ?", req.TargetUUID)
	}
	list := make([]model.AgentFeishuBot, 0)
	if err := db.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *feishuBotService) Get(id uint) (*model.AgentFeishuBot, error) {
	var bot model.AgentFeishuBot
	if err := global.GVA_DB.First(&bot, id).Error; err != nil {
		return nil, errors.New("绑定不存在")
	}
	return &bot, nil
}

func (s *feishuBotService) GetByCallbackToken(token string) (*model.AgentFeishuBot, error) {
	var bot model.AgentFeishuBot
	if err := global.GVA_DB.Where("callback_token = ?", token).First(&bot).Error; err != nil {
		return nil, errors.New("机器人不存在")
	}
	return &bot, nil
}

func (s *feishuBotService) Test(ctx context.Context, id uint) error {
	bot, err := s.Get(id)
	if err != nil {
		return err
	}
	if bot.AppID == "" || bot.AppSecret == "" {
		return errors.New("请先填写 App ID 与 App Secret")
	}
	return feishuTestConnectivity(ctx, bot)
}

// ============================ 入站回调 ============================

// HandleCallback 公开回调入口：按 ?bot= 找到绑定，交给该 bot 的 SDK 分发器处理
// （url_verification challenge / AES 解密 / 验签 / 事件路由全由 SDK 完成）。
func (s *feishuBotService) HandleCallback(c *gin.Context) {
	token := strings.TrimSpace(c.Query("bot"))
	if token == "" {
		c.String(http.StatusBadRequest, "missing bot")
		return
	}
	bot, err := s.GetByCallbackToken(token)
	if err != nil {
		c.String(http.StatusNotFound, "bot not found")
		return
	}
	handler := s.dispatcherHandler(bot)
	handler(c.Writer, c.Request)
}

func (s *feishuBotService) dispatcherHandler(bot *model.AgentFeishuBot) func(http.ResponseWriter, *http.Request) {
	sig := bot.VerificationToken + "\x00" + bot.EncryptKey
	if v, ok := feishuDispatcherCache.Load(bot.ID); ok {
		if e := v.(*feishuDispatcherEntry); e.sig == sig {
			return e.handler
		}
	}
	botID := bot.ID
	d := dispatcher.NewEventDispatcher(bot.VerificationToken, bot.EncryptKey).
		OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
			return FeishuBot.onMessage(botID, event)
		})
	handler := httpserverext.NewEventHandlerFunc(d)
	feishuDispatcherCache.Store(bot.ID, &feishuDispatcherEntry{sig: sig, handler: handler})
	return handler
}

// onMessage 处理一条入站消息：抽文本 → 去重 → 续聊会话 → 入队（慢的 LLM 留给 worker）。
func (s *feishuBotService) onMessage(botID uint, event *larkim.P2MessageReceiveV1) error {
	if event == nil || event.Event == nil || event.Event.Message == nil {
		return nil
	}
	msg := event.Event.Message
	if msg.MessageType == nil || *msg.MessageType != "text" {
		return nil // v1 入站只接文本
	}
	text := feishuStripMentions(feishuExtractText(deref(msg.Content)))
	if strings.TrimSpace(text) == "" {
		return nil
	}
	messageID := deref(msg.MessageId)
	if !feishuDedup(messageID) {
		return nil // 重复事件，忽略
	}

	bot, err := s.Get(botID)
	if err != nil || !bot.Enabled {
		return nil
	}
	chatID := deref(msg.ChatId)
	if chatID == "" {
		return nil
	}

	enqueueFeishuReply(feishuReplyPayload{
		BotID:     botID,
		ChatID:    chatID,
		Text:      text,
		MessageID: messageID,
	})
	return nil
}

// resolveSession 续聊：按 EndUserID = "feishu:<chatID>" 复用/新建匿名会话（共用通道逻辑）。
func (s *feishuBotService) resolveSession(ctx context.Context, bot *model.AgentFeishuBot, chatID string) (string, error) {
	return resolveAgentSession(ctx, bot.TargetType, bot.TargetUUID, "feishu:"+chatID)
}

// ============================ helpers ============================

func feishuExtractText(content string) string {
	var m struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(content), &m); err != nil {
		return ""
	}
	return m.Text
}

func feishuStripMentions(text string) string {
	return strings.TrimSpace(feishuMentionRe.ReplaceAllString(text, ""))
}

// feishuDedup 返回 true 表示首次见到该消息（应处理）；同时惰性清理过期条目。
func feishuDedup(messageID string) bool {
	if messageID == "" {
		return true
	}
	now := time.Now().UnixNano()
	if _, loaded := feishuSeen.LoadOrStore(messageID, now); loaded {
		return false
	}
	// 惰性清理：超过 10 分钟的条目删掉，控制内存
	cutoff := now - int64(10*time.Minute)
	feishuSeen.Range(func(k, v any) bool {
		if ts, ok := v.(int64); ok && ts < cutoff {
			feishuSeen.Delete(k)
		}
		return true
	})
	return true
}

func (s *feishuBotService) touchLastEvent(botID uint) {
	now := time.Now()
	_ = global.GVA_DB.Model(&model.AgentFeishuBot{}).Where("id = ?", botID).Update("last_event_at", now).Error
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
