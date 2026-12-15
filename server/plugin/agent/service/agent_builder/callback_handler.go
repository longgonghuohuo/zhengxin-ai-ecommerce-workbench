package agent_builder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// LoggerCallback 扩展回调处理，增加工具调用信息收集
type LoggerCallback struct {
	callbacks.HandlerBuilder                    // 可以用 callbacks.HandlerBuilder 来辅助实现 callback
	srw                      *SSEResponseWriter // 添加字段存储 srw
	sessionID                string             // 添加会话ID字段
	toolCalls                []ToolCall         // 添加字段收集工具调用
	toolCallMu               sync.Mutex         // 保护工具调用列表的互斥锁
	totalTokens              float64            // 存储总token数量
	tokenMu                  sync.Mutex         // 保护token计数的互斥锁
	reasoningContent         string             // 累积的推理内容
	reasoningMu              sync.Mutex         // 保护推理内容的互斥锁
	reasoningBuffer          string             // 推理内容缓冲区
	lastReasoningSent        int                // 上次发送的推理内容长度
}

// NewLoggerCallback 创建新的日志回调处理器
func NewLoggerCallback(srw *SSEResponseWriter, sessionID string) *LoggerCallback {
	global.GVA_LOG.Debug("创建LoggerCallback",
		zap.String("sessionID", sessionID))

	return &LoggerCallback{
		srw:              srw,
		sessionID:        sessionID,
		toolCalls:        make([]ToolCall, 0, 10), // 预分配容量
		totalTokens:      0,                       // 初始化token计数为0
		reasoningContent: "",                      // 初始化推理内容为空
	}
}

// OnStart 处理组件开始执行的回调
func (cb *LoggerCallback) OnStart(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
	if info.Component == components.ComponentOfTool {
		// 格式化输入参数为可读性更好的JSON
		inputStr, err := json.MarshalIndent(input, "", "  ")
		if err != nil {
			global.GVA_LOG.Error("序列化工具输入失败", zap.Error(err), zap.String("tool", info.Name))
			inputStr = []byte(fmt.Sprintf("{\"error\": \"序列化失败: %v\"}", err))
		}
		cb.toolCallMu.Lock()
		callID := fmt.Sprintf("call_%d", len(cb.toolCalls)+1)
		cb.toolCalls = append(cb.toolCalls, ToolCall{
			ID:        callID,
			Type:      "function",
			Name:      info.Name,
			Arguments: string(inputStr),
		})
		cb.toolCallMu.Unlock()

		// 发送工具调用开始通知到前端，使用统一的事件类型
		callInfo := map[string]interface{}{
			"id":        callID,
			"type":      "function",
			"name":      info.Name,
			"arguments": string(inputStr),
			"status":    "start",
		}
		callInfoJSON, err := json.Marshal(callInfo)
		if err != nil {
			global.GVA_LOG.Error("序列化工具调用信息失败", zap.Error(err))
		} else {
			cb.srw.SendEventHelper(ctx, "", "tool_start", string(callInfoJSON))
		}
	}
	return ctx
}

// OnEnd 处理组件结束执行的回调
func (cb *LoggerCallback) OnEnd(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
	// 检查是否是消息输出，并尝试提取推理内容（使用通用的 ReasoningContent 字段）
	if msg, ok := output.(*schema.Message); ok {
		// 检查是否有推理内容 - 使用 eino 通用字段
		if msg.ReasoningContent != "" {
			// 累积推理内容
			cb.reasoningMu.Lock()
			cb.reasoningContent += msg.ReasoningContent
			cb.reasoningMu.Unlock()

			// 发送推理内容到前端
			reasoningInfo := map[string]interface{}{
				"type":    "reasoning",
				"content": msg.ReasoningContent,
			}
			reasoningJSON, err := json.Marshal(reasoningInfo)
			if err == nil {
				cb.srw.SendEventHelper(ctx, cb.sessionID, "reasoning", string(reasoningJSON))
			} else {
				global.GVA_LOG.Error("推理内容序列化失败", zap.Error(err))
			}
		}
	}

	switch info.Component {
	case components.ComponentOfEmbedding:
		// 如果输出包含Embeddings，则跳过转换
		return ctx
	case components.ComponentOfTool:

		// 格式化输出为可读性更好的JSON
		outputStr, err := json.MarshalIndent(output, "", "  ")
		if err != nil {
			global.GVA_LOG.Error("序列化工具输出失败", zap.Error(err), zap.String("tool", info.Name))
			outputStr = []byte(fmt.Sprintf("{\"error\": \"序列化失败: %v\"}", err))
		}

		// 从后向前搜索，找到最新添加的相同名称的工具调用
		var callID string
		cb.toolCallMu.Lock()
		for i := len(cb.toolCalls) - 1; i >= 0; i-- {
			if cb.toolCalls[i].Name == info.Name && cb.toolCalls[i].Output == "" {
				// 匹配未完成的调用
				cb.toolCalls[i].Output = string(outputStr)
				callID = cb.toolCalls[i].ID
				break
			}
		}
		cb.toolCallMu.Unlock()

		// 发送完整的工具调用结果到前端，使用统一的事件类型
		callInfo := map[string]interface{}{
			"id":     callID,
			"name":   info.Name,
			"output": string(outputStr),
			"status": "complete",
		}
		callInfoJSON, err := json.Marshal(callInfo)
		if err != nil {
			global.GVA_LOG.Error("序列化工具调用完成信息失败", zap.Error(err))
		} else {
			cb.srw.SendEventHelper(ctx, "", "tool_end", string(callInfoJSON))
		}

		return ctx
	}
	return ctx
}

// GetToolCalls 获取已收集的工具调用
func (cb *LoggerCallback) GetToolCalls() []ToolCall {
	cb.toolCallMu.Lock()
	defer cb.toolCallMu.Unlock()
	// 跳过 name = "Tools"的工具调用
	result := make([]ToolCall, 0, len(cb.toolCalls))
	for _, call := range cb.toolCalls {
		if call.Name != "Tools" {
			result = append(result, call)
		}
	}
	// 返回工具调用的副本
	return result
}

// OnError 处理执行过程中出现的错误
func (cb *LoggerCallback) OnError(ctx context.Context, info *callbacks.RunInfo, err error) context.Context {
	global.GVA_LOG.Info("OnError 被调用",
		zap.String("component", string(info.Component)),
		zap.String("name", info.Name),
		zap.Error(err))

	// 如果错误存在且是上下文超时或包含exceeds max steps，则向客户端发送错误信息
	if err != nil {
		errMsg := err.Error()

		// 忽略context.Canceled错误，这通常表示客户端断开连接
		if errMsg == "context canceled" {
			return ctx
		}

		if strings.Contains(errMsg, imageReadUserMessage) {
			global.GVA_LOG.Error("模型调用前读取图片失败", zap.Error(err), zap.String("sessionID", cb.sessionID))
			cb.srw.SendEventHelper(ctx, "", "tool_error", SSEMessage{
				Error:  imageReadUserMessage,
				Status: "error",
			})
			return ctx
		}

		// 处理LLM API错误
		if strings.Contains(errMsg, "status code: 400") || strings.Contains(errMsg, "Missing required parameter") {
			global.GVA_LOG.Error("LLM API调用错误", zap.Error(err))

			// 提取错误信息
			errorContent := "API调用出错"
			if strings.Contains(errMsg, "message:") {
				// 尝试提取API具体错误信息
				startIdx := strings.Index(errMsg, "message:")
				if startIdx >= 0 {
					errorContent = errMsg[startIdx:]
					// 如果太长就截断
					if len(errorContent) > 100 {
						errorContent = errorContent[:100] + "..."
					}
				}
			}

			// 向前端发送错误
			cb.srw.SendEventHelper(ctx, "", "api_error", SSEMessage{
				Error:  fmt.Sprintf("AI服务调用失败: %s", errorContent),
				Status: "error",
			})

			// 不阻断流程
			return ctx
		}

		// 处理工具调用错误，将其作为流的一部分发送而不中断
		if strings.Contains(errMsg, "failed to call mcp tool") || strings.Contains(errMsg, "NodeRunError") {
			global.GVA_LOG.Error("工具调用错误", zap.Error(err))

			// 提取更有用的错误信息
			errorContent := "工具调用出错"
			if strings.Contains(errMsg, "API response error") {
				// 尝试提取API具体错误
				startIdx := strings.Index(errMsg, "API response error:")
				if startIdx >= 0 {
					errorContent = errMsg[startIdx:]
					// 如果太长就截断
					if len(errorContent) > 100 {
						errorContent = errorContent[:100] + "..."
					}
				}
			}

			// 发送工具调用错误到前端，使用统一的事件类型
			cb.srw.SendEventHelper(ctx, "", "tool_error", SSEMessage{
				Error:  fmt.Sprintf("工具调用失败: %s", errorContent),
				Status: "error",
			})

			// 不阻断流程，返回上下文继续执行
			return ctx
		}

		if strings.Contains(errMsg, "exceeds max steps") {
			// 记录步数超限错误
			global.GVA_LOG.Warn("AI思考步数超限", zap.Error(err))
			// 不使用error事件类型，避免前端立即中断显示
			// 改为warning类型的通知，让用户知道但不中断显示
			cb.srw.SendEventHelper(ctx, "", "warning", SSEMessage{
				Error: "AI思考超出了最大决策步数限制，将返回部分结果。请考虑简化问题或拆分成多个问题。",
			})
		} else {
			// 其他错误照常处理，但不会阻断流程
			global.GVA_LOG.Error("AI处理过程中发生错误", zap.Error(err))
			cb.srw.SendEventHelper(ctx, "", "error", SSEMessage{Error: fmt.Sprintf("AI处理遇到问题: %v", err)})
		}
	}
	return ctx
}

// GetTotalTokens 获取处理过程中使用的总token数
func (cb *LoggerCallback) GetTotalTokens() int {
	cb.tokenMu.Lock()
	defer cb.tokenMu.Unlock()
	return int(cb.totalTokens)
}

// GetReasoningContent 获取累积的推理内容
func (cb *LoggerCallback) GetReasoningContent() string {
	cb.reasoningMu.Lock()
	defer cb.reasoningMu.Unlock()
	return cb.reasoningContent
}

// OnEndWithStreamOutput 处理流输出结束的回调
func (cb *LoggerCallback) OnEndWithStreamOutput(ctx context.Context, info *callbacks.RunInfo,
	output *schema.StreamReader[callbacks.CallbackOutput]) context.Context {

	var graphInfoName = react.GraphName

	global.GVA_LOG.Info("OnEndWithStreamOutput 被调用",
		zap.String("component", string(info.Component)),
		zap.String("name", info.Name))

	go func() {
		defer func() {
			if err := recover(); err != nil {
				global.GVA_LOG.Error("流处理过程中发生panic", zap.Any("error", err))
			}
		}()

		defer output.Close() // remember to close the stream in defer
		frameCount := 0
		var totalContent string // 追踪接收到的总内容

		for {
			frame, err := output.Recv()
			frameCount++
			if errors.Is(err, io.EOF) {
				global.GVA_LOG.Info("OnEndWithStreamOutput goroutine 收到EOF",
					zap.Int("frameCount", frameCount),
					zap.Int("totalContentLen", len(totalContent)),
					zap.String("component", string(info.Component)))
				// finish
				break
			}
			if err != nil {
				global.GVA_LOG.Error("流接收错误", zap.Error(err))
				return
			}

			// 记录每个 frame 的详细信息
			global.GVA_LOG.Info("OnEndWithStreamOutput 收到frame",
				zap.Int("frameCount", frameCount),
				zap.String("frameType", fmt.Sprintf("%T", frame)),
				zap.String("component", string(info.Component)))

			s, err := json.Marshal(frame)
			if err != nil {
				global.GVA_LOG.Error("frame序列化错误", zap.Error(err))
				return
			}

			// 只处理推理内容，不发送普通消息内容
			if msg, ok := frame.(*schema.Message); ok {
				// 追踪消息内容
				if msg.Content != "" {
					totalContent += msg.Content
				}

				contentPreview := msg.Content
				if len(contentPreview) > 100 {
					contentPreview = contentPreview[:100]
				}
				global.GVA_LOG.Debug("收到 Message frame",
					zap.String("content", contentPreview),
					zap.Int("contentLen", len(msg.Content)),
					zap.Int("multiContentLen", len(msg.MultiContent)))
				// 检查是否有推理内容
				// 使用 eino 通用字段
				if msg.ReasoningContent != "" {
					reasoningContent := msg.ReasoningContent
					// 累积推理内容
					cb.reasoningMu.Lock()
					cb.reasoningContent += reasoningContent
					cb.reasoningMu.Unlock()

					// 发送推理内容到前端
					reasoningInfo := map[string]interface{}{
						"type":    "reasoning",
						"content": reasoningContent,
					}
					reasoningJSON, err := json.Marshal(reasoningInfo)
					if err == nil {
						cb.srw.SendEventHelper(ctx, cb.sessionID, "reasoning", string(reasoningJSON))
					} else {
						global.GVA_LOG.Error("推理内容序列化失败", zap.Error(err))
					}
				}
				// 不再发送普通消息内容，这由ProcessMessageStream统一处理
			} else if callbackOutput, ok := frame.(*model.CallbackOutput); ok {
				// 处理 *model.CallbackOutput 类型的frame
				if callbackOutput.Message != nil {
					// 检查是否有推理内容
					// 使用 eino 通用字段
					if callbackOutput.Message.ReasoningContent != "" {
						reasoningContent := callbackOutput.Message.ReasoningContent
						// 累积推理内容
						cb.reasoningMu.Lock()
						cb.reasoningContent += reasoningContent
						cb.reasoningMu.Unlock()

						// 发送推理内容
						reasoningInfo := map[string]interface{}{
							"type":    "reasoning",
							"content": reasoningContent,
						}
						reasoningJSON, err := json.Marshal(reasoningInfo)
						if err == nil {
							cb.srw.SendEventHelper(ctx, cb.sessionID, "reasoning", string(reasoningJSON))
						} else {
							global.GVA_LOG.Error("CallbackOutput推理内容序列化失败", zap.Error(err))
						}
					}
				}
			}

			// 处理token统计
			if info.Name == graphInfoName { // 仅打印 graph 的输出, 否则每个 stream 节点的输出都会打印一遍
				// 这里就获取了token，解析s，如果发现response_meta有usage这个键，那就获取usage的total_tokens的值
				var responseMeta map[string]interface{}
				err = json.Unmarshal(s, &responseMeta)
				if err != nil {
					return
				}
				if responseMeta["response_meta"] != nil {
					responseMeta = responseMeta["response_meta"].(map[string]interface{})
				}
				if responseMeta["usage"] != nil {
					usage := responseMeta["usage"].(map[string]interface{})
					if usage["total_tokens"] != nil {
						totalTokens := usage["total_tokens"].(float64)

						// 存储token数量用于后续处理
						cb.tokenMu.Lock()
						cb.totalTokens = totalTokens
						cb.tokenMu.Unlock()

						// 可以通过SSE发送token使用信息到前端
						tokenInfo := map[string]interface{}{
							"total_tokens": totalTokens,
						}
						tokenInfoJSON, _ := json.Marshal(tokenInfo)
						cb.srw.SendEventHelper(ctx, "", "token_usage", string(tokenInfoJSON))
					}
				}
			}
		}

	}()
	return ctx
}

// OnStartWithStreamInput 处理流输入开始的回调
func (cb *LoggerCallback) OnStartWithStreamInput(ctx context.Context, info *callbacks.RunInfo,
	input *schema.StreamReader[callbacks.CallbackInput]) context.Context {
	defer input.Close()
	return ctx
}
