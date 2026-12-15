package service

import (
	"fmt"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/model"
)

// 对外门面：其他插件无需 GetNotificationService()，直接调这些包级函数发通知。
//
// 用法（在别的插件里）：
//
//	import notify "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/notification/service"
//
//	notify.Notify("订单已完成", "订单 #123 已发货")              // info，发给所有启用渠道
//	notify.Error("拉单失败", "京东 token 过期")                  // error 级
//	notify.Send(notify.SendInput{                              // 完整控制
//	    Title:        "库存预警",
//	    Content:      "SKU xxx 仅剩 3 件",
//	    Level:        notify.LevelWarning,
//	    DedupKey:     "stock:xxx",   // 10 分钟内同 key 只发一次
//	    DedupWindowSec: 600,
//	    ChannelTypes: []string{notify.ChannelTypeFeishu}, // 只发飞书；不填=所有渠道
//	})
//
// 说明：
//   - 全部 best-effort，返回成功发送的渠道数；不要让通知失败阻断你的业务（必要时丢 goroutine）。
//   - 渠道由管理员在「通知中心」后台配置；调用方不关心是飞书/企微/邮箱。
//   - 不传 ChannelTypes/ChannelNames 时发给所有启用渠道；要定向就传。
//   - 每次发送都会在「通知记录」留痕（sent/partial/failed/skipped）。
const (
	LevelInfo    = model.LevelInfo
	LevelWarning = model.LevelWarning
	LevelError   = model.LevelError

	ChannelTypeFeishu   = model.ChannelTypeFeishu
	ChannelTypeWecom    = model.ChannelTypeWecom
	ChannelTypeDingtalk = model.ChannelTypeDingtalk
	ChannelTypeEmail    = model.ChannelTypeEmail
)

// Push 最简一键调用：一个参数发一条通知（默认标题「系统通知」、info 级，发所有启用渠道）。
//
//	notify.Push("订单 #123 已发货")
func Push(text string) (int, error) {
	return Send(SendInput{Title: "系统通知", Content: text, Level: LevelInfo})
}

// Pushf 同 Push，支持格式化。
//
//	notify.Pushf("订单 #%d 已发货", orderID)
func Pushf(format string, a ...any) (int, error) {
	return Push(fmt.Sprintf(format, a...))
}

// Send 完整控制的发送入口（包级，封装单例）。
func Send(in SendInput) (int, error) { return GetNotificationService().Send(in) }

// Notify 发一条 info 级通知到所有启用渠道。
func Notify(title, content string) (int, error) {
	return Send(SendInput{Title: title, Content: content, Level: LevelInfo})
}

// Warn 发一条 warning 级通知到所有启用渠道。
func Warn(title, content string) (int, error) {
	return Send(SendInput{Title: title, Content: content, Level: LevelWarning})
}

// Alert 发一条 error 级通知到所有启用渠道（用 Alert 而非 Error，避免与 error 类型混淆）。
func Alert(title, content string) (int, error) {
	return Send(SendInput{Title: title, Content: content, Level: LevelError})
}
