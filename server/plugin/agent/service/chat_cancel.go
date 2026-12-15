package service

import (
	"context"
	"sync"
)

// 对话生成「取消」注册表：按会话 ID 保存当前这轮生成的 context.CancelFunc，
// 供「停止生成」端点(CancelChat)调用，实现对话过程中用户主动取消。
//
// 设计：
//   - 一个会话同一时刻只有一轮生成；新一轮 register 会覆盖旧的(旧的已结束并 defer 注销)。
//   - 取消的是「脱离请求生命周期的生成 ctx」(见 runADKChat 的 genCtx)，因此只有用户显式取消
//     才会停，普通客户端断线不受影响(仍按既有策略继续生成+落库)。
//   - 取消后 eino 流以 context.Canceled 结束，流处理器把它当作「优雅停止」(保留已生成的部分)，
//     而不是报错。
var chatCancelRegistry sync.Map // sessionID(string) -> context.CancelFunc

// registerChatCancel 注册某会话本轮生成的取消函数。
func registerChatCancel(sessionID string, cancel context.CancelFunc) {
	if sessionID == "" || cancel == nil {
		return
	}
	chatCancelRegistry.Store(sessionID, cancel)
}

// unregisterChatCancel 本轮生成结束时注销(通常在 runADKChat defer 中调用)。
func unregisterChatCancel(sessionID string) {
	if sessionID == "" {
		return
	}
	chatCancelRegistry.Delete(sessionID)
}

// CancelChat 取消指定会话正在进行的生成；返回是否命中一轮进行中的生成。
func CancelChat(sessionID string) bool {
	if sessionID == "" {
		return false
	}
	v, ok := chatCancelRegistry.Load(sessionID)
	if !ok {
		return false
	}
	cancel, ok := v.(context.CancelFunc)
	if !ok || cancel == nil {
		return false
	}
	cancel()
	chatCancelRegistry.Delete(sessionID)
	return true
}
