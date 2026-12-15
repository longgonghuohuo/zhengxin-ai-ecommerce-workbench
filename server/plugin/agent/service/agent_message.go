package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentuuid "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/uuidutil"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type amsg struct{}

var AgentMessage = new(amsg)

// CreateAgentMessage 创建消息记录
// Author [yourname](https://github.com/yourname)
func (s *amsg) CreateAgentMessage(ctx *gin.Context, msg *model.AgentMessage) (err error) {
	err = global.GVA_DB.Create(msg).Error
	if err != nil {
		return err
	}

	return nil
}

// 定义原始消息数据结构
type MessageWithRawData struct {
	MessageID        string          `json:"message_id"`
	SessionID        string          `json:"session_id"`
	Role             string          `json:"role"`
	AgentName        *string         `json:"agent_name"`
	Content          json.RawMessage `json:"content"`
	ToolCalls        json.RawMessage `json:"tool_calls"`
	ReasoningContent string          `json:"reasoning_content"`
	Steps            json.RawMessage `json:"steps"`
	CreatedAt        string          `json:"created_at"`
}

// GetHistoryRaw 直接从数据库获取原始消息记录
func (s *amsg) GetHistoryRaw(ctx context.Context, sessionID string, limit int) (result []map[string]interface{}, err error) {
	// 直接从数据库中查询所有消息以及工具调用和推理内容
	var messagesWithRaw []MessageWithRawData
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	query := global.GVA_DB.Raw(`
		SELECT message_id::text AS message_id, session_id::text AS session_id, role, agent_name, content, tool_calls, reasoning_content, steps, created_at
		FROM agent_message
		WHERE session_id = ?
		ORDER BY created_at ASC
	`, sessionUUID)

	if limit > 0 {
		query = query.Limit(limit)
	}

	err = query.Scan(&messagesWithRaw).Error
	if err != nil {
		return nil, err
	}

	// 将数据转换为前端需要的格式
	result = make([]map[string]interface{}, 0, len(messagesWithRaw))

	for _, msg := range messagesWithRaw {
		// 创建基本消息结构
		message := map[string]interface{}{
			"messageID": msg.MessageID,
			"sessionID": msg.SessionID,
			"role":      msg.Role,
			"CreatedAt": msg.CreatedAt,
		}

		// 多 agent：透传发言 agent 名（单 agent 时为 NULL，不下发该字段）
		if msg.AgentName != nil && *msg.AgentName != "" {
			message["agentName"] = *msg.AgentName
		}

		// 处理内容
		if len(msg.Content) > 0 {
			var contentParts []map[string]interface{}
			if err := json.Unmarshal(msg.Content, &contentParts); err == nil && len(contentParts) > 0 {
				// 有多部分内容
				message["multi_content"] = contentParts

				// 多 agent：交接标记消息（part.type == "agent_transfer"），
				// 解析出 from/to 平铺到顶层，便于前端历史还原「已交接给 X」交接胶囊。
				for _, part := range contentParts {
					if part["type"] == "agent_transfer" {
						message["isTransferNotice"] = true
						if txt, ok := part["text"].(string); ok && txt != "" {
							var t struct {
								From string `json:"from"`
								To   string `json:"to"`
							}
							if json.Unmarshal([]byte(txt), &t) == nil {
								message["transfer"] = map[string]string{"from": t.From, "to": t.To}
							}
						}
						break
					}
				}

				// 生成式UI(A2UI)消息（part.type == "agent_ui"）：text 是 UI-JSON 字符串，
				// 解析成对象平铺出顶层 isUI:true + ui:<对象>，前端直接据此渲染组件树。
				for _, part := range contentParts {
					if part["type"] == "agent_ui" {
						message["isUI"] = true
						if txt, ok := part["text"].(string); ok && txt != "" {
							var uiObj interface{}
							if json.Unmarshal([]byte(txt), &uiObj) == nil {
								message["ui"] = uiObj
							} else {
								// 解析失败兜底：原样透传字符串
								message["ui"] = txt
							}
						}
						break
					}
				}

				// artifact 指针消息（part.type == "artifact"）：text 是指针 JSON
				// ({artifactId,version,title,type,language})，解析成对象平铺出顶层
				// isArtifact:true + artifact:<对象>，前端据此在消息流里渲染可点击的 artifact 卡片
				// （完整内容由前端按 artifactId 向 agent_artifacts 表取，见 api/artifact）。
				for _, part := range contentParts {
					if part["type"] == "artifact" {
						message["isArtifact"] = true
						if txt, ok := part["text"].(string); ok && txt != "" {
							var artObj interface{}
							if json.Unmarshal([]byte(txt), &artObj) == nil {
								message["artifact"] = artObj
							} else {
								message["artifact"] = txt
							}
						}
						break
					}
				}

				// 同时提取第一个文本部分作为content
				for _, part := range contentParts {
					if part["type"] == "text" {
						message["content"] = part["text"]
						break
					}
				}
			}
		}

		// 处理推理内容
		if len(msg.ReasoningContent) > 0 && msg.ReasoningContent != "null" {
			message["reasoningContent"] = msg.ReasoningContent
		}

		// 处理工具调用 - 直接使用原始JSON
		if len(msg.ToolCalls) > 0 && string(msg.ToolCalls) != "null" && string(msg.ToolCalls) != "[]" {
			// 原始数据就是我们想要的
			var toolCalls []map[string]interface{}
			if err := json.Unmarshal(msg.ToolCalls, &toolCalls); err == nil {
				message["toolCalls"] = toolCalls
			}
		}

		// 处理「执行时间线」有序步骤（推理/工具按发生顺序）——前端时间轴据此还原穿插顺序
		if len(msg.Steps) > 0 && string(msg.Steps) != "null" && string(msg.Steps) != "[]" {
			var stepList []map[string]interface{}
			if err := json.Unmarshal(msg.Steps, &stepList); err == nil && len(stepList) > 0 {
				message["steps"] = stepList
			}
		}

		result = append(result, message)
	}

	return result, nil
}

// 保留原来的GetHistory方法用于兼容性
func (s *amsg) GetHistory(ctx *gin.Context, sessionID string, limit int) (list []*schema.Message, err error) {
	// 从数据库中获取消息记录
	var dbMessages []*model.AgentMessage
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	err = global.GVA_DB.Model(&model.AgentMessage{}).Where("session_id = ?", sessionUUID).Order("created_at DESC").Limit(limit).Find(&dbMessages).Error
	if err != nil {
		return nil, err
	}

	// 然后再升序 根据created_at 排序
	sort.Slice(dbMessages, func(i, j int) bool {
		return dbMessages[i].CreatedAt.Before(dbMessages[j].CreatedAt)
	})

	list = make([]*schema.Message, 0, len(dbMessages)) // Initialize with capacity

	// 将数据库中的消息记录转换为schema.Message
	for _, dbMsg := range dbMessages {
		if m := convertRowToMessage(dbMsg); m != nil {
			list = append(list, m)
		}
	}

	return list, nil
}

// convertRowToMessage 把一条 agent_message 行转成 LLM 能识别的 schema.Message。
// 过滤掉纯展示/指针分片(agent_ui / agent_transfer / artifact)；过滤后无内容则返回 nil(不进 LLM)。
func convertRowToMessage(dbMsg *model.AgentMessage) *schema.Message {
	apiMessage := &schema.Message{
		Role:         schema.RoleType(dbMsg.Role),
		Content:      "",
		MultiContent: nil,
	}

	if dbMsg.Content != nil {
		var contentText string
		filtered := make([]schema.ChatMessagePart, 0, len(*dbMsg.Content))
		for _, part := range *dbMsg.Content {
			switch part.Type {
			case schema.ChatMessagePartTypeText:
				if part.Text != "" {
					if contentText != "" {
						contentText += "\n"
					}
					contentText += part.Text
				}
				filtered = append(filtered, part)
			case schema.ChatMessagePartTypeImageURL,
				schema.ChatMessagePartTypeAudioURL,
				schema.ChatMessagePartTypeVideoURL,
				schema.ChatMessagePartTypeFileURL:
				filtered = append(filtered, part)
			default:
				// agent_ui / agent_transfer / artifact 等纯展示/指针分片：LLM 不需要，丢弃。
			}
		}
		// openai 客户端不允许 Content 与 MultiContent 同时非空，二者互斥。
		hasNonText := false
		for _, part := range filtered {
			if part.Type != schema.ChatMessagePartTypeText {
				hasNonText = true
				break
			}
		}
		if hasNonText {
			apiMessage.MultiContent = filtered
		} else {
			apiMessage.Content = contentText
		}
	}

	// 过滤后既无文本也无多模态分片(纯展示标记消息)，不进 LLM 历史。
	if apiMessage.Content == "" && len(apiMessage.MultiContent) == 0 {
		return nil
	}
	return apiMessage
}

// GetCompactedHistory 返回「按模型上下文窗口做 token 预算 + 溢出摘要压缩」后的历史。
// 取代写死的「末 N 条」：从最新往回装满预算，超出的最旧消息蒸馏成「前情提要」(增量缓存在会话上)。
func (s *amsg) GetCompactedHistory(
	ctx context.Context,
	sessionID string,
	modelID uint,
	maxOutputTokens int,
	systemPrompt string,
) ([]*schema.Message, error) {
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return nil, err
	}

	// 1) 载入全部消息(升序)
	var rows []*model.AgentMessage
	if err := global.GVA_DB.WithContext(ctx).
		Where("session_id = ?", sessionUUID).
		Order("created_at ASC").Find(&rows).Error; err != nil {
		return nil, err
	}

	// 2) 转成 LLM 消息 + 估算 token(跳过纯展示行)
	type histItem struct {
		msg    *schema.Message
		tokens int
	}
	items := make([]histItem, 0, len(rows))
	for _, r := range rows {
		m := convertRowToMessage(r)
		if m == nil {
			continue
		}
		items = append(items, histItem{msg: m, tokens: estimateTokens(r, m)})
	}
	if len(items) == 0 {
		return []*schema.Message{}, nil
	}

	// 3) 预算 = 窗口*0.75 − 预留输出 − 系统提示 − 工具schema/本轮输入余量
	window := mmService.Service.ModelService.ResolveContextWindow(ctx, modelID)
	reservedOut := maxOutputTokens
	if reservedOut <= 0 {
		reservedOut = 4096
	}
	sysTokens := len([]rune(systemPrompt))/2 + 8
	budget := int(float64(window)*0.75) - reservedOut - sysTokens - 3500
	if budget < 2000 {
		budget = 2000
	}

	// 4) 从最新往回装满预算；至少保留最后 2 条
	minKeep := 2
	if minKeep > len(items) {
		minKeep = len(items)
	}
	used := 0
	split := 0 // [split:] = 保留(最近); [:split] = 溢出(最旧)
	for i := len(items) - 1; i >= 0; i-- {
		keptWithoutI := len(items) - 1 - i
		if used+items[i].tokens > budget && keptWithoutI >= minKeep {
			split = i + 1
			break
		}
		used += items[i].tokens
	}
	overflowCount := split

	kept := make([]*schema.Message, 0, len(items)-split)
	for i := split; i < len(items); i++ {
		kept = append(kept, items[i].msg)
	}
	if overflowCount == 0 {
		return kept, nil // 全部装下，无需摘要
	}

	// 5) 读会话缓存的摘要，只增量蒸馏新溢出的部分
	var sess model.AgentSession
	_ = global.GVA_DB.WithContext(ctx).Where("session_id = ?", sessionUUID).First(&sess).Error
	prevSummary := ""
	if sess.SummaryText != nil {
		prevSummary = *sess.SummaryText
	}
	covered := sess.SummaryMsgCount
	if covered > overflowCount {
		covered = overflowCount // 防御：窗口变大导致 overflow 缩小
	}
	if covered < 0 {
		covered = 0
	}

	summary := prevSummary
	if overflowCount > covered {
		newMsgs := make([]*schema.Message, 0, overflowCount-covered)
		for i := covered; i < overflowCount; i++ {
			newMsgs = append(newMsgs, items[i].msg)
		}
		if s2 := s.summarizeConversation(ctx, prevSummary, newMsgs); s2 != "" {
			summary = s2
			global.GVA_DB.WithContext(ctx).Model(&model.AgentSession{}).
				Where("session_id = ?", sessionUUID).
				Updates(map[string]interface{}{"summary_text": summary, "summary_msg_count": overflowCount})
		}
	}

	if strings.TrimSpace(summary) == "" {
		return kept, nil // 摘要失败兜底：至少返回近窗口消息
	}
	summaryMsg := &schema.Message{
		Role:    schema.User,
		Content: "【以下是本次对话更早内容的摘要，供你延续上下文，已完成的不必重复】\n" + summary,
	}
	return append([]*schema.Message{summaryMsg}, kept...), nil
}

// summarizeConversation 用快速模型把(已有前情提要 + 新增对话)蒸馏成简洁的中文「前情提要」要点。
func (s *amsg) summarizeConversation(ctx context.Context, prev string, msgs []*schema.Message) string {
	if len(msgs) == 0 {
		return prev
	}
	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		global.GVA_LOG.Warn("获取快速模型失败，无法压缩对话", zap.Error(err))
		return ""
	}
	var sb strings.Builder
	if strings.TrimSpace(prev) != "" {
		sb.WriteString("已有前情提要：\n")
		sb.WriteString(prev)
		sb.WriteString("\n\n新增对话：\n")
	}
	for _, m := range msgs {
		t := messageText(m)
		if t == "" {
			continue
		}
		if len([]rune(t)) > 1500 {
			t = string([]rune(t)[:1500]) + "…"
		}
		sb.WriteString(string(m.Role))
		sb.WriteString(": ")
		sb.WriteString(t)
		sb.WriteString("\n")
	}
	out, err := chatModel.Generate(ctx, []*schema.Message{
		{
			Role: schema.System,
			Content: "你是对话压缩助手。把下面的内容(含已有前情提要)压实成一段简洁的中文「前情提要」要点：" +
				"保留关键事实、用户偏好、已做的决定与产出、未完成事项与待办；丢弃寒暄与冗余。直接输出要点，不要解释。",
		},
		{Role: schema.User, Content: sb.String()},
	})
	if err != nil {
		global.GVA_LOG.Warn("压缩对话失败", zap.Error(err))
		return ""
	}
	return strings.TrimSpace(out.Content)
}

// messageText 取 schema.Message 的纯文本(含多模态里的文本分片)，用于 token 估算/摘要。
func messageText(m *schema.Message) string {
	if m == nil {
		return ""
	}
	if m.Content != "" {
		return m.Content
	}
	var b strings.Builder
	for _, p := range m.MultiContent {
		if p.Type == schema.ChatMessagePartTypeText && p.Text != "" {
			b.WriteString(p.Text)
			b.WriteString(" ")
		}
	}
	return b.String()
}

// estimateTokens 估算一条消息的 token 数：助手消息有真实 TokenCount 就用它，否则按字符启发式
// (CJK 约 字数/1.7，宁可高估更安全)，再叠加 reasoning/tool_calls 文本与每条固定开销。
func estimateTokens(row *model.AgentMessage, msg *schema.Message) int {
	if row != nil && row.TokenCount != nil && *row.TokenCount > 0 {
		return *row.TokenCount
	}
	text := messageText(msg)
	if row != nil {
		if row.ReasoningContent != nil {
			text += *row.ReasoningContent
		}
		if row.ToolCalls != nil {
			if b, e := json.Marshal(row.ToolCalls); e == nil {
				text += string(b)
			}
		}
	}
	runes := len([]rune(text))
	return runes/2 + 8 // 约每 2 字符 1 token + 每条固定开销
}

// GetAgentMessageHistoryRaw 获取原始消息记录
func (s *amsg) GetAgentMessageHistoryRaw(ctx context.Context, sessionID string) (messages []map[string]interface{}, err error) {
	messages, err = s.GetHistoryRaw(ctx, sessionID, 30)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// GetAgentMessageHistory 获取消息记录（保留旧方法用于兼容性）
func (s *amsg) GetAgentMessageHistory(ctx *gin.Context, sessionID string) (messages []*schema.Message, err error) {
	messages, err = s.GetHistory(ctx, sessionID, 30)
	if err != nil {
		return nil, err
	}
	return messages, nil
}

// DeleteAgentMessage 删除消息记录
// Author [yourname](https://github.com/yourname)
func (s *amsg) DeleteAgentMessage(ctx *gin.Context, messageID string) (err error) {
	if messageID == "" {
		return fmt.Errorf("messageID不能为空")
	}
	messageUUID, err := agentuuid.Parse(messageID, "messageID")
	if err != nil {
		return err
	}

	var message model.AgentMessage
	if err = global.GVA_DB.Where("message_id = ?", messageUUID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("消息不存在")
		}
		return err
	}

	if message.SessionID == nil || *message.SessionID == uuid.Nil {
		return fmt.Errorf("消息会话不存在")
	}

	if err = AgentSession.ValidateSessionAccess(ctx, message.SessionID.String(), ""); err != nil {
		return err
	}

	return global.GVA_DB.Delete(&model.AgentMessage{}, "message_id = ?", messageUUID).Error
}

// DeleteAgentMessageByIds 批量删除消息记录
// Author [yourname](https://github.com/yourname)
func (s *amsg) DeleteAgentMessageByIds(ctx *gin.Context, IDs []string) (err error) {
	if len(IDs) == 0 {
		return nil
	}
	messageUUIDs, err := agentuuid.ParseSlice(IDs, "messageID")
	if err != nil {
		return err
	}

	var messages []model.AgentMessage
	if err = global.GVA_DB.Where("message_id in ?", messageUUIDs).Find(&messages).Error; err != nil {
		return err
	}
	if len(messages) == 0 {
		return fmt.Errorf("消息不存在")
	}

	checkedSessions := make(map[string]struct{}, len(messages))
	for _, message := range messages {
		if message.SessionID == nil || *message.SessionID == uuid.Nil {
			return fmt.Errorf("消息会话不存在")
		}
		sessionID := message.SessionID.String()
		if _, ok := checkedSessions[sessionID]; ok {
			continue
		}
		if err = AgentSession.ValidateSessionAccess(ctx, sessionID, ""); err != nil {
			return err
		}
		checkedSessions[sessionID] = struct{}{}
	}

	return global.GVA_DB.Delete(&[]model.AgentMessage{}, "message_id in ?", messageUUIDs).Error
}

// UpdateAgentMessage 更新消息记录
// Author [yourname](https://github.com/yourname)
func (s *amsg) UpdateAgentMessage(ctx *gin.Context, amsg model.AgentMessage) (err error) {
	err = global.GVA_DB.Model(&model.AgentMessage{}).Where("message_id = ?", amsg.MessageID).Updates(&amsg).Error
	return err
}

// GetAgentMessageInfoList 分页获取消息记录
// Author [yourname](https://github.com/yourname)
func (s *amsg) GetAgentMessageInfoList(ctx *gin.Context, info request.AgentMessageSearch) (list []model.AgentMessage, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	// 创建db
	db := global.GVA_DB.Model(&model.AgentMessage{})
	amsgs := make([]model.AgentMessage, 0)
	// 如果有条件搜索 下方会自动创建搜索语句
	if info.StartCreatedAt != nil && info.EndCreatedAt != nil {
		db = db.Where("created_at BETWEEN ? AND ?", info.StartCreatedAt, info.EndCreatedAt)
	}
	err = db.Count(&total).Error
	if err != nil {
		return
	}

	if limit != 0 {
		db = db.Limit(limit).Offset(offset)
	}
	err = db.Find(&amsgs).Error
	return amsgs, total, err
}

// SaveAgentMessage 保存消息记录
func (s *amsg) SaveAgentMessage(ctx context.Context, sessionID string, msgFromAPI *schema.Message) (err error) {
	messageUUID := uuid.New()
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}

	// 处理消息内容：如果有MultiContent就用MultiContent，否则从Content创建MultiContent
	var contentModel model.ChatMessageParts

	if len(msgFromAPI.MultiContent) > 0 {
		// 有MultiContent，直接使用
		contentModel = model.ChatMessageParts(msgFromAPI.MultiContent)
	} else if msgFromAPI.Content != "" {
		// 只有Content，创建MultiContent
		contentModel = model.ChatMessageParts([]schema.ChatMessagePart{
			{
				Type: "text",
				Text: msgFromAPI.Content,
			},
		})
	} else {
		// 都没有，创建一个空的文本部分
		contentModel = model.ChatMessageParts([]schema.ChatMessagePart{
			{
				Type: "text",
				Text: " ",
			},
		})
	}

	dbMessageToSave := model.AgentMessage{
		MessageID: messageUUID,
		SessionID: &sessionUUID,
		Role:      schema.RoleType(msgFromAPI.Role),
		Content:   &contentModel,
		// 多 agent：用 schema.Message.Name 携带发言 agent 名落库到 agent_name 列。
		// 单 agent 路径历史上把 Name 固定写成 "assistant"（并非真正的 agent 名），
		// 这里显式跳过该哨兵值，保证单 agent 落库行为不变（agent_name 仍为 NULL）。
		AgentName: agentNameFromMessage(msgFromAPI),
	}

	err = global.GVA_DB.Create(&dbMessageToSave).Error
	if err != nil {
		global.GVA_LOG.Error("保存消息到数据库失败", zap.Error(err))
		return err
	}

	return nil
}

// agentNameFromMessage 从 schema.Message.Name 提取真正的发言 agent 名。
// 兼容单 agent 历史行为：Name 为空或等于哨兵 "assistant" 时返回 nil（agent_name 保持 NULL）。
func agentNameFromMessage(msg *schema.Message) *string {
	if msg == nil {
		return nil
	}
	name := msg.Name
	if name == "" || name == "assistant" {
		return nil
	}
	return &name
}

// SaveAgentTransferMarker 保存一条「交接标记」消息（多 agent 主管→专家 handoff）。
//
// 存储契约（给前端历史还原用）：
//   - Role  = schema.Tool（tool）
//   - AgentName = 交接目标专家名（to），便于历史侧渲染「已交接给 X」
//   - Content = 单个 ChatMessagePart：
//     { "type": "agent_transfer", "text": "{\"type\":\"transfer\",\"from\":\"<from>\",\"to\":\"<to>\"}" }
//
// 前端识别：history 接口 multi_content[0].type === "agent_transfer" 即为交接标记，
// 其 text 字段是 JSON，可解析出 from/to 渲染交接胶囊（与 SSE agent_transfer 事件同构）。
func (s *amsg) SaveAgentTransferMarker(ctx context.Context, sessionID string, from, to string) (err error) {
	messageUUID := uuid.New()
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}

	payload, _ := json.Marshal(map[string]string{
		"type": "transfer",
		"from": from,
		"to":   to,
	})

	contentModel := model.ChatMessageParts([]schema.ChatMessagePart{
		{
			Type: "agent_transfer",
			Text: string(payload),
		},
	})

	dest := to
	dbMessageToSave := model.AgentMessage{
		MessageID: messageUUID,
		SessionID: &sessionUUID,
		Role:      schema.Tool,
		Content:   &contentModel,
		AgentName: &dest,
	}

	if err = global.GVA_DB.Create(&dbMessageToSave).Error; err != nil {
		global.GVA_LOG.Error("保存交接标记消息失败", zap.Error(err),
			zap.String("from", from), zap.String("to", to))
		return err
	}
	return nil
}

// SaveAgentMessageWithReasoning 保存包含推理内容的消息记录
func (s *amsg) SaveAgentMessageWithReasoning(ctx context.Context, sessionID string, msgFromAPI *schema.Message, reasoningContent string) (err error) {
	messageUUID := uuid.New()
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}

	// 处理消息内容：如果有MultiContent就用MultiContent，否则从Content创建MultiContent
	var contentModel model.ChatMessageParts

	if len(msgFromAPI.MultiContent) > 0 {
		// 有MultiContent，直接使用
		contentModel = model.ChatMessageParts(msgFromAPI.MultiContent)
	} else if msgFromAPI.Content != "" {
		// 只有Content，创建MultiContent
		contentModel = model.ChatMessageParts([]schema.ChatMessagePart{
			{
				Type: "text",
				Text: msgFromAPI.Content,
			},
		})
	} else {
		// 都没有，创建一个空的文本部分
		contentModel = model.ChatMessageParts([]schema.ChatMessagePart{
			{
				Type: "text",
				Text: " ",
			},
		})
	}

	// 处理推理内容
	var reasoningPtr *string
	if reasoningContent != "" {
		reasoningPtr = &reasoningContent
	}

	dbMessageToSave := model.AgentMessage{
		MessageID:        messageUUID,
		SessionID:        &sessionUUID,
		Role:             schema.RoleType(msgFromAPI.Role),
		Content:          &contentModel,
		ReasoningContent: reasoningPtr,
	}

	err = global.GVA_DB.Create(&dbMessageToSave).Error
	if err != nil {
		global.GVA_LOG.Error("保存消息到数据库失败", zap.Error(err))
		return err
	}

	return nil
}

// UpdateMessageReasoning 更新消息的推理内容
func (s *amsg) UpdateMessageReasoning(ctx context.Context, sessionID string, reasoningContent string) error {
	// 查询最后一条助手消息（同 SaveLastToolCalls：必须扫进 string，不能扫进 uuid.UUID）
	var messageID string
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}

	err = global.GVA_DB.Raw(
		"SELECT message_id::text FROM agent_message WHERE session_id = ? AND role = 'assistant' ORDER BY created_at DESC LIMIT 1",
		sessionUUID,
	).Scan(&messageID).Error

	if err != nil {
		global.GVA_LOG.Error("查询最后一条助手消息失败", zap.Error(err), zap.String("sessionID", sessionID))
		return fmt.Errorf("找不到最新助手消息: %v", err)
	}

	if messageID == "" {
		global.GVA_LOG.Error("未找到助手消息ID", zap.String("sessionID", sessionID))
		return fmt.Errorf("找不到助手消息ID")
	}

	// 更新推理内容字段
	result := global.GVA_DB.Exec(
		"UPDATE agent_message SET reasoning_content = ? WHERE message_id = ?",
		reasoningContent, messageID,
	)

	if result.Error != nil {
		global.GVA_LOG.Error("更新推理内容字段失败", zap.Error(result.Error),
			zap.String("messageID", messageID))
		return result.Error
	}

	return nil
}

// Summary 对第一次对话总结内容，作为标题。
// 防御：内容为空不调用；生成结果做后置过滤——空/过长/像反问或拒绝(如「请提供…」)一律丢弃，
// 返回空字符串则上层保持「无标题」(前端兜底)，避免把模型的澄清回复误当成标题。
func (s *amsg) Summary(ctx context.Context, content string) string {
	content = strings.TrimSpace(content)
	if content == "" {
		return ""
	}

	// 使用快速模型进行总结
	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		global.GVA_LOG.Warn("获取快速模型失败，无法生成摘要", zap.Error(err))
		return ""
	}
	messages := []*schema.Message{
		{
			Role: schema.System,
			Content: "你是会话标题生成器。根据下面的对话内容，直接输出一个不超过12个字的简洁中文标题。" +
				"只输出标题本身：不要引号、不要解释、不要反问，也不要出现「请提供」「抱歉」「我需要」之类的话。",
		},
		{
			Role:    schema.User,
			Content: content,
		},
	}
	result, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return ""
	}

	title := strings.TrimSpace(result.Content)
	// 去掉首尾可能的包裹符号
	title = strings.Trim(title, "「」《》\"'` 　\n\t")
	// 后置过滤：空 / 过长 / 像反问或拒绝 → 视为无效标题，返回空
	if title == "" || len([]rune(title)) > 20 ||
		strings.Contains(title, "请提供") || strings.Contains(title, "抱歉") ||
		strings.Contains(title, "我需要") || strings.Contains(title, "？") ||
		strings.Contains(title, "?") {
		global.GVA_LOG.Warn("标题生成结果无效，已丢弃", zap.String("raw", result.Content))
		return ""
	}
	return title
}

// SaveLastToolCalls 保存最后一条消息的工具调用
func (s *amsg) SaveLastToolCalls(ctx context.Context, sessionID string, toolCalls interface{}) error {
	if toolCalls == nil {
		// 没有工具调用，直接返回成功
		return nil
	}

	// 查询最后一条消息ID
	// 注意：必须扫进 string（用 ::text），不能扫进 uuid.UUID([16]byte)——
	// 否则 database/sql 会把 UUID 字符串按字节往 uint8 数组里塞，报
	// "converting string to uint8: invalid syntax"，整个保存提前失败、工具调用丢失。
	var messageID string
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}

	err = global.GVA_DB.Raw(
		"SELECT message_id::text FROM agent_message WHERE session_id = ? ORDER BY created_at DESC LIMIT 1",
		sessionUUID,
	).Scan(&messageID).Error

	if err != nil {
		global.GVA_LOG.Error("查询最后一条消息失败", zap.Error(err), zap.String("sessionID", sessionID))
		return fmt.Errorf("找不到最新消息: %v", err)
	}

	if messageID == "" {
		global.GVA_LOG.Error("未找到消息ID", zap.String("sessionID", sessionID))
		return fmt.Errorf("找不到消息ID")
	}

	// 将工具调用转换为JSON
	toolCallsJSON, err := json.Marshal(toolCalls)
	if err != nil {
		global.GVA_LOG.Error("序列化工具调用失败", zap.Error(err))
		return err
	}

	// 更新工具调用字段
	// 注意：tool_calls 是 jsonb 列，必须传 string 并显式 ::jsonb 转换；
	// 直接传 []byte 会被 pgx 当 bytea 处理导致类型不匹配，UPDATE 静默失败、工具调用丢失（重载历史看不到工具卡片）。
	result := global.GVA_DB.Exec(
		"UPDATE agent_message SET tool_calls = ?::jsonb WHERE message_id = ?",
		string(toolCallsJSON), messageID,
	)

	if result.Error != nil {
		global.GVA_LOG.Error("更新工具调用字段失败", zap.Error(result.Error),
			zap.String("messageID", messageID), zap.Int("toolCallsCount", len(toolCallsJSON)))
		return result.Error
	}

	return nil
}

// SaveMessageSteps 把「有序执行步骤」(推理/工具按发生顺序)写到最近一条助手消息的 steps 列(jsonb)。
// 供前端渲染「执行时间线」，历史回看也能完美穿插。空步骤直接跳过。
func (s *amsg) SaveMessageSteps(ctx context.Context, sessionID string, steps interface{}) error {
	if steps == nil {
		return nil
	}
	sessionUUID, err := agentuuid.Parse(sessionID, "sessionID")
	if err != nil {
		return err
	}
	var messageID string
	if err := global.GVA_DB.Raw(
		"SELECT message_id::text FROM agent_message WHERE session_id = ? AND role = 'assistant' ORDER BY created_at DESC LIMIT 1",
		sessionUUID,
	).Scan(&messageID).Error; err != nil {
		return fmt.Errorf("找不到最新助手消息: %v", err)
	}
	if messageID == "" {
		return fmt.Errorf("找不到助手消息ID")
	}
	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return err
	}
	// steps 是 jsonb 列，须传 string 并显式 ::jsonb（同 tool_calls）。
	return global.GVA_DB.Exec(
		"UPDATE agent_message SET steps = ?::jsonb WHERE message_id = ?",
		string(stepsJSON), messageID,
	).Error
}
