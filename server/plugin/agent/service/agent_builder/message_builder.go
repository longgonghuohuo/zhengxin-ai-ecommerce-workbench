package agent_builder

import (
	"context"
	"fmt"

	"go.uber.org/zap"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/utils"
)

// cloneExtra 浅拷贝 Extra，避免多个分片副本共享同一个 map。
func cloneExtra(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	c := make(map[string]any, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// clonePartMedia 把源分片的多模态载荷(image / audio / video / file)完整深拷贝进目标分片。
// 本文件里几处「手抄字段」的拷贝曾经只抄 ImageURL/FileURL，漏掉 AudioURL/VideoURL，
// 结果带视频的消息到了协议转换层变成「Type=video_url 但 VideoURL=nil」，
// eino 直接抛 "VideoURL field must not be nil when Type is ChatMessagePartTypeVideoURL"。
// 所有载荷拷贝统一收口到这里：以后新增分片类型只改这一个函数。
func clonePartMedia(dst *schema.ChatMessagePart, src *schema.ChatMessagePart) {
	if src.ImageURL != nil {
		c := *src.ImageURL
		c.Extra = cloneExtra(src.ImageURL.Extra)
		dst.ImageURL = &c
	}
	if src.AudioURL != nil {
		c := *src.AudioURL
		c.Extra = cloneExtra(src.AudioURL.Extra)
		dst.AudioURL = &c
	}
	if src.VideoURL != nil {
		c := *src.VideoURL
		c.Extra = cloneExtra(src.VideoURL.Extra)
		dst.VideoURL = &c
	}
	if src.FileURL != nil {
		c := *src.FileURL
		c.Extra = cloneExtra(src.FileURL.Extra)
		dst.FileURL = &c
	}
}

// mediaPartFallbackText 坏分片降级后的占位文案(必须非空，Anthropic 拒绝空 text block)。
var mediaPartFallbackText = map[schema.ChatMessagePartType]string{
	schema.ChatMessagePartTypeImageURL: "(图片附件已失效，无法读取)",
	schema.ChatMessagePartTypeAudioURL: "(音频附件已失效，无法读取)",
	schema.ChatMessagePartTypeVideoURL: "(视频附件已失效，无法读取)",
	schema.ChatMessagePartTypeFileURL:  "(文件附件已失效，无法读取)",
}

// SanitizeMediaParts 把「Type 是 *_url 但载荷指针为 nil」的坏分片降级成 text 分片。
//
// 早期版本落库时丢掉过 AudioURL/VideoURL，数据库里已经存在一批只有 type 没有 URL 的空壳分片；
// 这类脏历史每轮都会被重新喂给 ChatModel，让整个会话从此永久报错。这里就地降级并告警，
// 保证对话不因一条脏历史断流，同时把问题暴露出来而不是静默吞掉。
func SanitizeMediaParts(parts []schema.ChatMessagePart, scene string) []schema.ChatMessagePart {
	for i := range parts {
		fallback, isMedia := mediaPartFallbackText[parts[i].Type]
		if !isMedia {
			continue
		}
		switch parts[i].Type {
		case schema.ChatMessagePartTypeImageURL:
			if parts[i].ImageURL != nil {
				continue
			}
		case schema.ChatMessagePartTypeAudioURL:
			if parts[i].AudioURL != nil {
				continue
			}
		case schema.ChatMessagePartTypeVideoURL:
			if parts[i].VideoURL != nil {
				continue
			}
		case schema.ChatMessagePartTypeFileURL:
			if parts[i].FileURL != nil {
				continue
			}
		}
		global.GVA_LOG.Warn("多模态分片载荷为空，已降级为文本",
			zap.String("scene", scene),
			zap.String("partType", string(parts[i].Type)),
			zap.Int("index", i))
		parts[i].Type = schema.ChatMessagePartTypeText
		if parts[i].Text == "" {
			parts[i].Text = fallback
		}
	}
	return parts
}

// RequestToMultiContent 将请求中的Content转换为schema.ChatMessagePart
func RequestToMultiContent(content []schema.ChatMessagePart) []schema.ChatMessagePart {
	multiContent := make([]schema.ChatMessagePart, len(content))

	for i, part := range content {
		// 创建基本部分
		multiContent[i] = schema.ChatMessagePart{
			Type: part.Type,
			Text: part.Text,
		}

		// 图片 / 音频 / 视频 / 文件载荷统一深拷贝，漏抄任何一个都会让协议转换层报 nil
		clonePartMedia(&multiContent[i], &part)
	}

	return multiContent
}

// RequestContentToSchema 将请求中的Content转换为schema.ChatMessagePart
func RequestContentToSchema(content []schema.ChatMessagePart) []schema.ChatMessagePart {
	multiContent := make([]schema.ChatMessagePart, len(content))

	for i, part := range content {
		// 创建基本部分
		multiContent[i] = schema.ChatMessagePart{
			Type: schema.ChatMessagePartType(part.Type),
			Text: part.Text,
		}

		// 图片 / 音频 / 视频 / 文件载荷统一深拷贝，漏抄任何一个都会让协议转换层报 nil
		clonePartMedia(&multiContent[i], &part)
	}

	return multiContent
}

// ConvertFileUrlToText 将MultiContent中的文件URL转换为文本内容并返回新的副本
// 这个辅助函数用于在不改变原始结构的情况下，创建一个适合LLM处理的MultiContent副本
func ConvertFileUrlToText(ctx context.Context, parts []schema.ChatMessagePart, sessionID string, responseWriter interface{}) []schema.ChatMessagePart {
	if parts == nil || len(parts) == 0 {
		return nil
	}

	result := make([]schema.ChatMessagePart, len(parts))

	for i, part := range parts {
		// 克隆基本字段
		result[i] = schema.ChatMessagePart{
			Type: part.Type,
			Text: part.Text,
		}

		// 图片 / 音频 / 视频 / 文件载荷统一深拷贝(FileURL 在下面会被降级成文本)
		clonePartMedia(&result[i], &part)

		// 如果是文件URL，将其内容转换到文本字段中
		if part.FileURL != nil {
			// 文件内容已降级为纯文本，必须把 Type 从 file_url 改成 text，
			// 否则原生 Claude/Gemini 协议转换层不认识 file_url，会抛
			// "anthropic message type not supported: file_url"
			result[i].Type = schema.ChatMessagePartTypeText
			result[i].FileURL = nil
			fileURL := part.FileURL.URL
			fileContent, _, err := utils.File2Markdown(ctx, fileURL)
			if err != nil {
				global.GVA_LOG.Error("文件转换失败", zap.Error(err), zap.String("url", fileURL))
				// 保证降级后的 text 分片非空(Anthropic 拒绝空 text block)
				result[i].Text += "\n\n==== 文件内容 ====\n\n(附件内容读取失败，无法解析)"
			} else {
				// 添加文件内容到文本字段
				filePrefix := fmt.Sprintf("\n\n==== 文件内容 ====\n\n")
				result[i].Text += filePrefix + fileContent
			}
			// 暴露原始文件地址：开了代码沙箱时模型可用 code_interpreter/read_document 直接拉取处理(数据分析/转格式)，
			// 未开沙箱时这行只是无害的地址说明。
			if fileURL != "" {
				result[i].Text += "\n\n文件地址: " + fileURL
			}
		}
	}

	// 兜底：历史脏数据或上游漏填导致的「有 type 无载荷」分片，降级成文本而不是让 LLM 调用整体失败
	return SanitizeMediaParts(result, "user:"+sessionID)
}

// ProcessHistoryMessages 处理历史消息，将FileURL转换为文本
func ProcessHistoryMessages(ctx context.Context, messages []*schema.Message) {
	for _, msg := range messages {
		if msg == nil {
			continue
		}

		// 如果没有MultiContent，确保有Content
		if len(msg.MultiContent) == 0 {
			if msg.Content == "" {
				msg.Content = " " // 确保有内容，避免空字符串
			}
			continue
		}

		// 创建新的MultiContent，不包含file_url
		newMultiContent := make([]schema.ChatMessagePart, len(msg.MultiContent))

		// 用于重建内容字段
		var contentText string
		hasOnlyText := true
		hasNonEmptyContent := false

		for i, part := range msg.MultiContent {
			// 复制除了FileURL以外的所有字段
			newMultiContent[i] = schema.ChatMessagePart{
				Type: part.Type,
				Text: part.Text,
			}

			// 检查是否只有文本类型
			if part.Type != "text" {
				hasOnlyText = false
			}

			// 图片 / 音频 / 视频 / 文件载荷统一深拷贝(FileURL 在下面会被降级成文本)
			clonePartMedia(&newMultiContent[i], &part)
			if part.ImageURL != nil || part.AudioURL != nil || part.VideoURL != nil {
				hasOnlyText = false // 有多媒体就不是纯文本
			}

			// 如果有FileURL，将内容转换为文本
			if part.FileURL != nil {
				// 同上：file_url 已降级为纯文本，把 Type 改成 text 并清空 FileURL，
				// 避免原生 Claude/Gemini 协议转换层报 file_url not supported
				newMultiContent[i].Type = schema.ChatMessagePartTypeText
				newMultiContent[i].FileURL = nil
				fileContent, _, err := utils.File2Markdown(ctx, part.FileURL.URL)
				if err == nil && fileContent != "" {
					filePrefix := fmt.Sprintf("\n\n==== 文件内容 ====\n\n")
					newMultiContent[i].Text += filePrefix + fileContent
				} else if newMultiContent[i].Text == "" {
					// 保证降级后的 text 分片非空(Anthropic 拒绝空 text block)
					newMultiContent[i].Text = "(附件内容读取失败，无法解析)"
				}
			}

			// 累积文本内容
			if part.Type == "text" && newMultiContent[i].Text != "" {
				if contentText != "" {
					contentText += "\n"
				}
				contentText += newMultiContent[i].Text
				hasNonEmptyContent = true
			}
		}

		// 兜底：库里存量的「有 type 无载荷」脏分片降级成文本，否则这个会话每轮都会失败
		newMultiContent = SanitizeMediaParts(newMultiContent, "history")

		// 根据内容类型选择使用哪个字段
		if hasOnlyText && len(newMultiContent) == 1 && hasNonEmptyContent {
			// 只有纯文本，使用Content字段
			msg.Content = contentText
			msg.MultiContent = nil
		} else if !hasOnlyText || len(newMultiContent) > 1 {
			// 有多媒体内容或多个部分，使用MultiContent字段
			msg.MultiContent = newMultiContent
			msg.Content = "" // 清空Content字段
		} else {
			// 兜底情况：确保至少有一个字段有内容
			if contentText != "" {
				msg.Content = contentText
				msg.MultiContent = nil
			} else {
				msg.Content = " "
				msg.MultiContent = nil
			}
		}
	}
}

// CreateUserMessage 创建用户消息
func CreateUserMessage(content []schema.ChatMessagePart) *schema.Message {

	return &schema.Message{
		Role:         schema.User,
		Content:      "",
		MultiContent: content,
	}
}

// ProcessUserContent 处理用户请求内容，将请求内容转换为SchemaMessage并处理文件URL
// 返回原始消息(用于保存)和处理过的消息(用于发送给LLM)
func ProcessUserContent(ctx context.Context, content []schema.ChatMessagePart, sessionID string, responseWriter *SSEResponseWriter) (*schema.Message, *schema.Message) {
	// 转换请求内容
	multiContent := RequestToMultiContent(content)

	// 检查是否只有纯文本内容
	hasOnlyText := true
	var contentText string
	hasNonEmptyContent := false

	for _, part := range multiContent {
		if part.Type != "text" {
			hasOnlyText = false
		}
		if part.Type == "text" && part.Text != "" {
			if contentText != "" {
				contentText += "\n"
			}
			contentText += part.Text
			hasNonEmptyContent = true
		}
	}

	// 创建原始消息对象（用于保存）
	originalMessage := &schema.Message{
		Role: schema.User,
	}

	// 根据内容类型选择使用哪个字段
	if hasOnlyText && len(multiContent) == 1 && hasNonEmptyContent {
		originalMessage.Content = contentText
	} else if !hasOnlyText || len(multiContent) > 1 {
		originalMessage.MultiContent = multiContent
	} else {
		// 兜底情况
		if contentText != "" {
			originalMessage.Content = contentText
		} else {
			originalMessage.Content = " "
		}
	}

	// 使用工具函数转换MultiContent，处理FileURL
	processedContent := ConvertFileUrlToText(ctx, multiContent, sessionID, responseWriter)

	// 重新检查处理后的内容
	hasOnlyTextProcessed := true
	var processedContentText string
	hasNonEmptyContentProcessed := false

	for _, part := range processedContent {
		if part.Type != "text" {
			hasOnlyTextProcessed = false
		}
		if part.Type == "text" && part.Text != "" {
			if processedContentText != "" {
				processedContentText += "\n"
			}
			processedContentText += part.Text
			hasNonEmptyContentProcessed = true
		}
	}

	// 创建处理后的消息对象（用于传递给LLM）
	processedMessage := &schema.Message{
		Role: schema.User,
	}

	// 根据内容类型选择使用哪个字段
	if hasOnlyTextProcessed && len(processedContent) == 1 && hasNonEmptyContentProcessed {
		processedMessage.Content = processedContentText
	} else if !hasOnlyTextProcessed || len(processedContent) > 1 {
		processedMessage.MultiContent = processedContent
	} else {
		// 兜底情况
		if processedContentText != "" {
			processedMessage.Content = processedContentText
		} else {
			processedMessage.Content = " "
		}
	}

	return originalMessage, processedMessage
}

// CreateAssistantMessage 创建助手消息
func CreateAssistantMessage(content string) *schema.Message {
	return &schema.Message{
		Role:    schema.Assistant,
		Name:    "assistant",
		Content: content, // 只使用Content字段，因为是纯文本
	}
}

// CombineMessages 组合系统提示词、历史消息和用户输入
func CombineMessages(systemMsg *schema.Message, historyMsgs []*schema.Message, userMsg []*schema.Message) []*schema.Message {
	res := make([]*schema.Message, 0, len(userMsg)+len(historyMsgs)+1)
	// 加入系统提示词
	res = append(res, systemMsg)
	// 加入处理后的历史消息
	res = append(res, historyMsgs...)
	// 加入用户消息
	res = append(res, userMsg...)
	return res
}
