package service

import (
	"context"
	"sync"

	dispatcher "github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	larkws "github.com/larksuite/oapi-sdk-go/v3/ws"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"go.uber.org/zap"
)

// feishuWSClients 运行中的长连接客户端：botID -> *larkws.Client。
// 长连接模式下 bot 主动连飞书收事件，免公网回调 URL（适合内网/不想暴露端点）。
var feishuWSClients sync.Map

// isWebsocketMode 该 bot 是否走长连接。
func isWebsocketMode(bot *model.AgentFeishuBot) bool {
	return bot.Mode == model.FeishuBotModeWebsocket
}

// startWS 为一个长连接 bot 建连（幂等：先停旧的）。仅 websocket 模式 + 启用才生效。
func (s *feishuBotService) startWS(bot *model.AgentFeishuBot) {
	if bot == nil || !isWebsocketMode(bot) || !bot.Enabled {
		return
	}
	if bot.AppID == "" || bot.AppSecret == "" {
		global.GVA_LOG.Warn("飞书长连接缺少 AppID/AppSecret，跳过", zap.Uint("botID", bot.ID))
		return
	}
	s.stopWS(bot.ID)

	botID := bot.ID
	// 长连接模式事件经鉴权通道下发、已解密，分发器无需 token/encryptKey。
	d := dispatcher.NewEventDispatcher("", "").
		OnP2MessageReceiveV1(func(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
			return FeishuBot.onMessage(botID, event)
		})
	cli := larkws.NewClient(bot.AppID, bot.AppSecret,
		larkws.WithEventHandler(d),
		larkws.WithAutoReconnect(true),
	)
	feishuWSClients.Store(botID, cli)

	go func() {
		// Start 会阻塞维持连接（内部自动重连）；Close() 才会让它收尾。
		if err := cli.Start(context.Background()); err != nil {
			global.GVA_LOG.Error("飞书长连接退出", zap.Uint("botID", botID), zap.Error(err))
		}
	}()
	global.GVA_LOG.Info("飞书机器人长连接已启动", zap.Uint("botID", botID), zap.String("appID", bot.AppID))
}

// stopWS 关闭并注销某 bot 的长连接。
func (s *feishuBotService) stopWS(botID uint) {
	if v, ok := feishuWSClients.LoadAndDelete(botID); ok {
		if cli, ok := v.(*larkws.Client); ok {
			cli.Close() // 置 autoReconnect=false 并断开，读循环随即收尾
			global.GVA_LOG.Info("飞书机器人长连接已停止", zap.Uint("botID", botID))
		}
	}
}

// IsWSRunning 该 bot 是否有运行中的长连接（供前端展示状态）。
func (s *feishuBotService) IsWSRunning(botID uint) bool {
	_, ok := feishuWSClients.Load(botID)
	return ok
}

// StartAllWS 启动时拉起所有「长连接 + 启用」的 bot。
func (s *feishuBotService) StartAllWS() {
	if global.GVA_DB == nil {
		return
	}
	var bots []model.AgentFeishuBot
	if err := global.GVA_DB.Where("mode = ? AND enabled = ?", model.FeishuBotModeWebsocket, true).Find(&bots).Error; err != nil {
		global.GVA_LOG.Warn("加载飞书长连接 bot 失败", zap.Error(err))
		return
	}
	for i := range bots {
		s.startWS(&bots[i])
	}
	if len(bots) > 0 {
		global.GVA_LOG.Info("飞书机器人长连接批量启动完成", zap.Int("count", len(bots)))
	}
}
