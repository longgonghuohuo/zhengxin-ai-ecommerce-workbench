package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var SysSSE = new(Ss)

type Ss struct{}

// SSEClient 一个 SSE 客户端连接（同一用户多标签页对应多个 client）
type SSEClient struct {
	ID      uuid.UUID
	UserID  uint
	Channel chan model.SSEMessageEvent
	Cancel  context.CancelFunc
}

// SSEHub 管理所有 SSE 连接。
// clients 按 userID 建索引，BroadcastToUser 无需全量扫描；
// 心跳由 Hub 统一的 ticker 发送（不再每个连接起一个 goroutine），
// 通道发不进去即视为死连接直接摘除，无需单独的超时扫描。
type SSEHub struct {
	mutex   sync.RWMutex
	clients map[uint]map[uuid.UUID]*SSEClient // userID -> clientID -> client
	count   int
}

var (
	sseHub     *SSEHub
	sseHubOnce sync.Once
)

// GetSSEHub 获取 SSE Hub 单例
func GetSSEHub() *SSEHub {
	sseHubOnce.Do(func() {
		sseHub = &SSEHub{clients: make(map[uint]map[uuid.UUID]*SSEClient)}
		go sseHub.heartbeatLoop()
	})
	return sseHub
}

// RegisterClient 注册新的 SSE 客户端
func (h *SSEHub) RegisterClient(client *SSEClient) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	userClients, ok := h.clients[client.UserID]
	if !ok {
		userClients = make(map[uuid.UUID]*SSEClient)
		h.clients[client.UserID] = userClients
	}
	userClients[client.ID] = client
	h.count++
}

// UnregisterClient 注销 SSE 客户端（幂等：已被 Hub 摘除的连接再次注销是空操作）
func (h *SSEHub) UnregisterClient(client *SSEClient) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.removeLocked(client)
}

// removeLocked 摘除连接并关闭其通道（须持有写锁）。close 会让 handler 的接收循环退出。
func (h *SSEHub) removeLocked(client *SSEClient) {
	userClients, ok := h.clients[client.UserID]
	if !ok {
		return
	}
	if _, ok := userClients[client.ID]; !ok {
		return
	}
	delete(userClients, client.ID)
	if len(userClients) == 0 {
		delete(h.clients, client.UserID)
	}
	h.count--
	close(client.Channel)
	client.Cancel()
}

// sendLocked 非阻塞投递；通道满视为死连接直接摘除（须持有写锁）。
func (h *SSEHub) sendLocked(client *SSEClient, message model.SSEMessageEvent) {
	select {
	case client.Channel <- message:
	default:
		global.GVA_LOG.Warn("SSE 客户端通道已满，摘除连接",
			zap.String("clientID", client.ID.String()), zap.Uint("userID", client.UserID))
		h.removeLocked(client)
	}
}

// BroadcastToAll 向所有客户端广播消息
func (h *SSEHub) BroadcastToAll(message model.SSEMessageEvent) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	for _, userClients := range h.clients {
		for _, client := range userClients {
			h.sendLocked(client, message)
		}
	}
}

// BroadcastToUser 向特定用户的所有连接（多标签页）广播消息
func (h *SSEHub) BroadcastToUser(userID uint, message model.SSEMessageEvent) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	for _, client := range h.clients[userID] {
		h.sendLocked(client, message)
	}
}

// GetConnectedClients 获取连接的客户端数量
func (h *SSEHub) GetConnectedClients() int {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return h.count
}

// heartbeatLoop Hub 统一心跳：每 30s 向所有连接发一次 ping，
// 既保活中间代理链路，也顺带把发不进去的死连接摘掉。
func (h *SSEHub) heartbeatLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		h.BroadcastToAll(model.SSEMessageEvent{
			ClientID: "heartbeat",
			Event:    "ping",
			Data:     map[string]any{"timestamp": time.Now().Unix()},
		})
	}
}

// SSEHandler 处理 SSE 连接
func (s *Ss) SSEHandler(c *gin.Context) {
	// 先鉴权再进入流式响应
	userID := utils.GetUserID(c)
	if userID == 0 {
		response.NoAuth("未登录或非法访问", c)
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()

	// 每次连接生成独立ID，避免同一用户多标签页互相覆盖
	client := &SSEClient{
		ID:      uuid.New(),
		UserID:  userID,
		Channel: make(chan model.SSEMessageEvent, 32),
		Cancel:  cancel,
	}

	hub := GetSSEHub()
	hub.RegisterClient(client)
	defer hub.UnregisterClient(client)

	// 立即发送连接成功消息
	if err := writeSSEMessage(c, model.SSEMessageEvent{
		ClientID: "welcome",
		Event:    "connected",
		Data:     map[string]any{"message": "SSE连接成功", "clientID": client.ID.String()},
	}); err != nil {
		global.GVA_LOG.Error("SSE 欢迎消息写入失败", zap.Error(err))
		return
	}

	for {
		select {
		case message, ok := <-client.Channel:
			if !ok {
				// 已被 Hub 摘除（通道满等），结束响应
				return
			}
			if err := writeSSEMessage(c, message); err != nil {
				// 客户端断开导致写失败属正常路径，交给 defer 注销
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// writeSSEMessage 按 SSE 帧格式写出一条消息（一次性写入 + flush）
func writeSSEMessage(c *gin.Context, message model.SSEMessageEvent) error {
	dataBytes, err := json.Marshal(message.Data)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if message.ClientID != "" {
		fmt.Fprintf(&buf, "id: %s\n", message.ClientID)
	}
	if message.Event != "" {
		fmt.Fprintf(&buf, "event: %s\n", message.Event)
	}
	if message.Retry > 0 {
		fmt.Fprintf(&buf, "retry: %d\n", message.Retry)
	}
	fmt.Fprintf(&buf, "data: %s\n\n", dataBytes)

	if _, err := c.Writer.Write(buf.Bytes()); err != nil {
		return err
	}
	c.Writer.Flush()
	return nil
}

// SendNotification 发送持久化通知：落库进通知中心 + 实时推送（userID=0 广播给所有在线用户）。
// link 为点击通知后跳转的站内路由（如 /agent/conversations?sessionId=x），空 = 前端弹详情框。
func (s *Ss) SendNotification(userID uint, title, content, messageType, link string) {
	msg := model.SSEMessage{
		SenderId:   0, // 系统发送
		Title:      title,
		Content:    content,
		Type:       messageType,
		Link:       link,
		ReceiverId: userID,
	}
	if err := Service.SSEMessage.CreateSSEMessage(&msg); err != nil {
		global.GVA_LOG.Error("通知落库失败", zap.Error(err))
	}

	// 广播时携带数据库生成的ID，前端据此拉详情/标记已读
	notification := model.SSEMessageEvent{
		Event: "notification",
		Data:  map[string]any{"id": msg.ID, "title": title, "content": content, "type": messageType, "link": link},
	}
	if userID == 0 {
		GetSSEHub().BroadcastToAll(notification)
		return
	}
	GetSSEHub().BroadcastToUser(userID, notification)
}

// PushBizEvent 向指定用户推送业务事件（不落库，纯实时通道，供各插件推送轻量状态更新）。
// scope 标识业务域（如 dy_transcribe），前端统一监听 biz_event 后按 scope 分发；userID=0 时广播给所有在线用户。
func (s *Ss) PushBizEvent(userID uint, scope string, data map[string]any) {
	payload := map[string]any{"scope": scope}
	maps.Copy(payload, data)
	evt := model.SSEMessageEvent{Event: "biz_event", Data: payload}
	if userID == 0 {
		GetSSEHub().BroadcastToAll(evt)
		return
	}
	GetSSEHub().BroadcastToUser(userID, evt)
}

// SendTaskProgress 发送任务进度更新（完成或每 25% 顺带落一条通知记录）
func (s *Ss) SendTaskProgress(userID uint, taskID string, progress int, status string) {
	progressUpdate := model.SSEMessageEvent{
		Event: "task_progress",
		Data: map[string]any{
			"userID":   userID,
			"taskID":   taskID,
			"task_id":  taskID,
			"progress": progress,
			"status":   status,
			"message":  status,
		},
	}

	if progress == 100 || progress%25 == 0 {
		msg := model.SSEMessage{
			SenderId:   0,
			Title:      fmt.Sprintf("任务 '%s' 进度更新", taskID),
			Content:    fmt.Sprintf("当前进度: %d%%, %s", progress, status),
			Type:       "task_progress",
			ReceiverId: userID,
		}
		if err := Service.SSEMessage.CreateSSEMessage(&msg); err != nil {
			global.GVA_LOG.Error("任务进度落库失败", zap.Error(err))
		}
	}

	GetSSEHub().BroadcastToUser(userID, progressUpdate)
}

// GetConnectedClients 获取连接的客户端数量
func (s *Ss) GetConnectedClients() int {
	return GetSSEHub().GetConnectedClients()
}
