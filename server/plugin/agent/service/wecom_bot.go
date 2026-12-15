package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel/contract"
	msgModel "github.com/ArtisanCloud/PowerWeChat/v3/src/work/server/handlers/models"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var WecomBot = new(wecomBotService)

type wecomBotService struct{}

// ============================ CRUD ============================

func (s *wecomBotService) Create(req request.CreateWecomBotRequest, createdBy *uint) (*model.AgentWecomBot, error) {
	if err := validateBotTarget(req.TargetType, req.TargetUUID); err != nil {
		return nil, err
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	bot := &model.AgentWecomBot{
		Name:           strings.TrimSpace(req.Name),
		CorpID:         strings.TrimSpace(req.CorpID),
		AgentID:        req.AgentID,
		Secret:         strings.TrimSpace(req.Secret),
		Token:          strings.TrimSpace(req.Token),
		EncodingAESKey: strings.TrimSpace(req.EncodingAESKey),
		CallbackToken:  newCallbackToken(),
		TargetType:     req.TargetType,
		TargetUUID:     req.TargetUUID,
		Enabled:        enabled,
		CreatedBy:      createdBy,
	}
	if err := global.GVA_DB.Create(bot).Error; err != nil {
		return nil, fmt.Errorf("创建企微机器人绑定失败: %v", err)
	}
	return bot, nil
}

func (s *wecomBotService) Update(req request.UpdateWecomBotRequest) (*model.AgentWecomBot, error) {
	var bot model.AgentWecomBot
	if err := global.GVA_DB.First(&bot, req.ID).Error; err != nil {
		return nil, errors.New("绑定不存在")
	}
	if strings.TrimSpace(req.Name) != "" {
		bot.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.CorpID) != "" {
		bot.CorpID = strings.TrimSpace(req.CorpID)
	}
	if req.AgentID != 0 {
		bot.AgentID = req.AgentID
	}
	// 密钥类字段：留空 = 不修改
	if strings.TrimSpace(req.Secret) != "" {
		bot.Secret = strings.TrimSpace(req.Secret)
	}
	if strings.TrimSpace(req.Token) != "" {
		bot.Token = strings.TrimSpace(req.Token)
	}
	if strings.TrimSpace(req.EncodingAESKey) != "" {
		bot.EncodingAESKey = strings.TrimSpace(req.EncodingAESKey)
	}
	if req.Enabled != nil {
		bot.Enabled = *req.Enabled
	}
	if err := global.GVA_DB.Save(&bot).Error; err != nil {
		return nil, fmt.Errorf("更新失败: %v", err)
	}
	wecomInvalidate(bot.ID) // 凭证可能变了，重建 work 客户端
	return &bot, nil
}

func (s *wecomBotService) Delete(id uint) error {
	if err := global.GVA_DB.Delete(&model.AgentWecomBot{}, id).Error; err != nil {
		return err
	}
	wecomInvalidate(id)
	return nil
}

func (s *wecomBotService) List(req request.ListWecomBotRequest) ([]model.AgentWecomBot, error) {
	db := global.GVA_DB.Model(&model.AgentWecomBot{})
	if strings.TrimSpace(req.TargetType) != "" {
		db = db.Where("target_type = ?", req.TargetType)
	}
	if strings.TrimSpace(req.TargetUUID) != "" {
		db = db.Where("target_uuid = ?", req.TargetUUID)
	}
	list := make([]model.AgentWecomBot, 0)
	if err := db.Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (s *wecomBotService) Get(id uint) (*model.AgentWecomBot, error) {
	var bot model.AgentWecomBot
	if err := global.GVA_DB.First(&bot, id).Error; err != nil {
		return nil, errors.New("绑定不存在")
	}
	return &bot, nil
}

func (s *wecomBotService) GetByCallbackToken(token string) (*model.AgentWecomBot, error) {
	var bot model.AgentWecomBot
	if err := global.GVA_DB.Where("callback_token = ?", token).First(&bot).Error; err != nil {
		return nil, errors.New("机器人不存在")
	}
	return &bot, nil
}

func (s *wecomBotService) Test(ctx context.Context, id uint) error {
	bot, err := s.Get(id)
	if err != nil {
		return err
	}
	if bot.CorpID == "" || bot.Secret == "" {
		return errors.New("请先填写 CorpID 与 Secret")
	}
	return wecomTestConnectivity(ctx, bot)
}

func (s *wecomBotService) touchLastEvent(botID uint) {
	now := time.Now()
	_ = global.GVA_DB.Model(&model.AgentWecomBot{}).Where("id = ?", botID).Update("last_event_at", now).Error
}

// ============================ 入站回调 ============================

// Verify 处理企微「接收消息」回调的 URL 验证(GET，echostr 解密)。返回解密后的明文。
func (s *wecomBotService) Verify(c *gin.Context) (string, error) {
	bot, err := s.GetByCallbackToken(strings.TrimSpace(c.Query("bot")))
	if err != nil {
		return "", err
	}
	app, err := wecomWork(bot)
	if err != nil {
		return "", err
	}
	rs, err := app.Server.VerifyURL(c.Request)
	if err != nil {
		return "", err
	}
	body, _ := io.ReadAll(rs.Body)
	return string(body), nil
}

// Notify 处理企微消息回调(POST)：解密 → 文本分支 → 去重 → 入队，立即空 ack。
func (s *wecomBotService) Notify(c *gin.Context) error {
	bot, err := s.GetByCallbackToken(strings.TrimSpace(c.Query("bot")))
	if err != nil {
		return err
	}
	app, err := wecomWork(bot)
	if err != nil {
		return err
	}
	botID := bot.ID
	_, err = app.Server.Notify(c.Request, func(event contract.EventInterface) interface{} {
		if event.GetMsgType() == "text" {
			msg := msgModel.MessageText{}
			if rerr := event.ReadMessage(&msg); rerr == nil {
				WecomBot.onText(botID, msg.FromUserName, msg.Content, msg.MsgID)
			} else {
				global.GVA_LOG.Warn("企微消息解析失败", zap.Error(rerr), zap.Uint("botID", botID))
			}
		}
		// 空 ack：慢的 LLM 留给 worker，通过主动发消息回复（企微 5s 内不回会重试）
		return kernel.SUCCESS_EMPTY_RESPONSE
	})
	return err
}

// onText 处理一条入站文本：去重 → 校验启用 → 入队。
func (s *wecomBotService) onText(botID uint, fromUser, content, msgID string) {
	content = strings.TrimSpace(content)
	if content == "" || fromUser == "" {
		return
	}
	if !feishuDedup("wecom:" + msgID) { // 复用通用去重(按 msgID)
		return
	}
	bot, err := s.Get(botID)
	if err != nil || !bot.Enabled {
		return
	}
	enqueueWecomReply(wecomReplyPayload{
		BotID:    botID,
		ToUser:   fromUser,
		Text:     content,
		MsgID:    msgID,
	})
}

// resolveSession 续聊：EndUserID = "wecom:<userID>"（共用通道逻辑）。
func (s *wecomBotService) resolveSession(ctx context.Context, bot *model.AgentWecomBot, userID string) (string, error) {
	return resolveAgentSession(ctx, bot.TargetType, bot.TargetUUID, "wecom:"+userID)
}
