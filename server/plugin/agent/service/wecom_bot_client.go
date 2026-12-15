package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/ArtisanCloud/PowerWeChat/v3/src/work"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/work/message/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"go.uber.org/zap"
)

// wecomWorkCache 缓存每个 bot 的 *work.Work（含 access_token 管理 + 回调验签/解密）。
var wecomWorkCache sync.Map // botID(uint) -> *wecomWorkEntry

type wecomWorkEntry struct {
	sig string
	app *work.Work
}

// wecomWork 取/建某 bot 的 PowerWeChat work 客户端（凭证变更自动重建）。
func wecomWork(bot *model.AgentWecomBot) (*work.Work, error) {
	sig := fmt.Sprintf("%s|%d|%s|%s|%s", bot.CorpID, bot.AgentID, bot.Secret, bot.Token, bot.EncodingAESKey)
	if v, ok := wecomWorkCache.Load(bot.ID); ok {
		if e := v.(*wecomWorkEntry); e.sig == sig {
			return e.app, nil
		}
	}
	app, err := work.NewWork(&work.UserConfig{
		CorpID:    bot.CorpID,
		AgentID:   bot.AgentID,
		Secret:    bot.Secret,
		Token:     bot.Token,
		AESKey:    bot.EncodingAESKey,
		HttpDebug: false,
		Debug:     false,
		Log:       work.Log{Level: "error", Stdout: false},
		Cache:     nil, // 用 PowerWeChat 默认内存缓存
	})
	if err != nil {
		return nil, fmt.Errorf("初始化企微应用失败: %v", err)
	}
	wecomWorkCache.Store(bot.ID, &wecomWorkEntry{sig: sig, app: app})
	return app, nil
}

func wecomInvalidate(botID uint) { wecomWorkCache.Delete(botID) }

// wecomSendText 以应用身份给某成员发文本消息。
func wecomSendText(ctx context.Context, bot *model.AgentWecomBot, toUser, content string) error {
	app, err := wecomWork(bot)
	if err != nil {
		return err
	}
	resp, err := app.Message.SendText(ctx, &request.RequestMessageSendText{
		RequestMessageSend: request.RequestMessageSend{ToUser: toUser, MsgType: "text", AgentID: bot.AgentID},
		Text:               &request.RequestText{Content: content},
	})
	if err != nil {
		return err
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("企微发消息失败: errcode=%d errmsg=%s", resp.ErrCode, resp.ErrMsg)
	}
	return nil
}

// wecomSendMarkdown 以应用身份给某成员发 markdown 消息（企微 markdown 仅 PC/Mac 端展示）。
func wecomSendMarkdown(ctx context.Context, bot *model.AgentWecomBot, toUser, content string) error {
	app, err := wecomWork(bot)
	if err != nil {
		return err
	}
	resp, err := app.Message.SendMarkdown(ctx, &request.RequestMessageSendMarkdown{
		RequestMessageSend: request.RequestMessageSend{ToUser: toUser, MsgType: "markdown", AgentID: bot.AgentID},
		Markdown:           &request.RequestMarkdown{Content: content},
	})
	if err != nil {
		return err
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("企微发消息失败: errcode=%d errmsg=%s", resp.ErrCode, resp.ErrMsg)
	}
	return nil
}

// wecomTestConnectivity 用 corpid+secret 换 access_token 校验凭证（gettoken 端点免业务权限）。
func wecomTestConnectivity(ctx context.Context, bot *model.AgentWecomBot) error {
	q := url.Values{}
	q.Set("corpid", bot.CorpID)
	q.Set("corpsecret", bot.Secret)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://qyapi.weixin.qq.com/cgi-bin/gettoken?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var out struct {
		Errcode     int    `json:"errcode"`
		Errmsg      string `json:"errmsg"`
		AccessToken string `json:"access_token"`
	}
	if derr := json.NewDecoder(resp.Body).Decode(&out); derr != nil {
		return fmt.Errorf("解析企微响应失败: %v", derr)
	}
	if out.Errcode != 0 || out.AccessToken == "" {
		return fmt.Errorf("凭证校验失败: errcode=%d errmsg=%s", out.Errcode, out.Errmsg)
	}
	global.GVA_LOG.Info("企微机器人连通自测通过", zap.String("corpID", bot.CorpID), zap.Int("agentID", bot.AgentID))
	return nil
}
