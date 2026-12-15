package agent_builder

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// SSEEvent 定义SSE事件结构
type SSEEvent struct {
	Event string `json:"event"`
	Data  string `json:"data"`
	ID    string `json:"id,omitempty"`
}

// SSEMessage 定义发送给客户端的消息结构
type SSEMessage struct {
	Name   string      `json:"name,omitempty"`
	Output string      `json:"output,omitempty"`
	Error  string      `json:"error,omitempty"`
	Status string      `json:"status,omitempty"`
	Usage  int         `json:"usage,omitempty"`
	Data   interface{} `json:"data,omitempty"` // 添加通用数据字段
}

// SSEResponseWriter 提供SSE响应写入功能
type SSEResponseWriter struct {
	http.ResponseWriter
	Flusher http.Flusher
	Mu      sync.Mutex
}

// NewSSEResponseWriter 创建SSE响应写入器
func NewSSEResponseWriter(w http.ResponseWriter) (*SSEResponseWriter, bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
		return nil, false
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("X-Accel-Buffering", "no")
	w.Header().Set("Content-Encoding", "identity")
	return &SSEResponseWriter{ResponseWriter: w, Flusher: flusher}, true
}

// Send 发送SSE事件
func (srw *SSEResponseWriter) Send(event SSEEvent) error {
	srw.Mu.Lock()
	defer srw.Mu.Unlock()
	if event.Event != "" {
		fmt.Fprintf(srw, "event: %s\n", event.Event)
	}
	if event.ID != "" {
		fmt.Fprintf(srw, "id: %s\n", event.ID)
	}
	fmt.Fprintf(srw, "data: %s\n\n", event.Data)
	srw.Flusher.Flush()
	return nil
}

// SendEventHelper 辅助发送各类型事件
func (srw *SSEResponseWriter) SendEventHelper(ctx context.Context, id string, eventType string, data interface{}) {
	// 检查上下文是否已取消
	if ctx != nil && ctx.Err() != nil {
		if ctx.Err().Error() == "context canceled" {
			// 上下文已取消，客户端可能已断开连接，忽略发送
			return
		}
	}

	var jsonData []byte
	var err error

	switch v := data.(type) {
	case string:
		// 直接发送字符串
		jsonData = []byte(v)
	case SSEMessage:
		// 序列化 SSEMessage 结构体
		jsonData, err = json.Marshal(v)
		if err != nil {
			global.GVA_LOG.Error("序列化SSEMessage失败", zap.Error(err))
			return
		}
	case map[string]interface{}:
		// 序列化 map
		jsonData, err = json.Marshal(v)
		if err != nil {
			global.GVA_LOG.Error("序列化map数据失败", zap.Error(err))
			return
		}
	default:
		// 尝试序列化其他类型
		jsonData, err = json.Marshal(v)
		if err != nil {
			global.GVA_LOG.Error("序列化数据失败", zap.Error(err), zap.Any("dataType", fmt.Sprintf("%T", v)))
			return
		}
	}

	// 发送事件
	err = srw.Send(SSEEvent{
		ID:    id,
		Event: eventType,
		Data:  string(jsonData),
	})
	if err != nil {
		global.GVA_LOG.Error("发送事件失败", zap.Error(err), zap.String("eventType", eventType))
	}
}

// SSEContextKey 用于在context中存储SSE响应器
type SSEContextKey struct{}

// WithSSEContext 在上下文中添加SSE响应器
func WithSSEContext(ctx context.Context, srw *SSEResponseWriter) context.Context {
	return context.WithValue(ctx, SSEContextKey{}, srw)
}

// GetSSEFromContext 从上下文中获取SSE响应器
func GetSSEFromContext(ctx context.Context) (*SSEResponseWriter, bool) {
	srw, ok := ctx.Value(SSEContextKey{}).(*SSEResponseWriter)
	return srw, ok
}
