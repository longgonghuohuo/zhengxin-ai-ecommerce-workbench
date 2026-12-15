package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// ============================================================================
// 图像/视频生成能力的占位实现（纯净版）
// ----------------------------------------------------------------------------
// 完整版里这个文件叫 image_gen_artifact.go，依赖 ai_image_gen 插件：
// 把 image_generator 工具替换成「生成→存七牛→登记 artifact 版本栈」的会话感知版本，
// 并给创作助手追加视频等多模态工具。
//
// 纯净版不含 ai_image_gen 插件，以下函数保持原签名但退化为无操作——
// chat.go / adk_subagents.go / feishu_bot_runner.go / openai_chat.go 的调用点无需改动。
// 要接回完整能力：引入 ai_image_gen 插件后，用 git 历史里的 image_gen_artifact.go 覆盖本文件。
// ============================================================================

// replaceImageGeneratorTool 完整版会把工具列表里的 image_generator 替换成会话感知版。纯净版不动。
func replaceImageGeneratorTool(ctx context.Context, list []tool.BaseTool, sessionID string, userID, orgID uint) {
	_, _, _, _, _ = ctx, list, sessionID, userID, orgID
}

// replaceImageGeneratorToolBilling 同上，机器人链路的计费版。纯净版不动。
func replaceImageGeneratorToolBilling(ctx context.Context, list []tool.BaseTool, userID, orgID uint) {
	_, _, _, _ = ctx, list, userID, orgID
}

// appendCreationMediaTools 完整版给创作助手追加视频等多模态工具。纯净版原样返回。
func appendCreationMediaTools(ctx context.Context, list []tool.BaseTool, sessionID string, userID, orgID uint) []tool.BaseTool {
	_, _, _, _ = ctx, sessionID, userID, orgID
	return list
}

// ============================================================================
// 聊天生图支持注册表：由 ai_image_gen 在 initialize 阶段注册（方向保持 业务插件 → agent 单向，
// 与 RegisterAgentToolProvider 同范式）。声明哪些固定 agent 挂了聊天生图工具（image_generator），
// 并注入「生图引导 + 本会话已生成图片」系统提示的构造函数——跨轮改图靠它把上一版图的 URL
// 告诉模型（工具结果 ReturnDirectly 不回流文本历史，模型自己看不到）。
// ============================================================================

var chatImageAgents = map[string]bool{}
var chatImagePromptFunc func(sessionID string, userID uint) string

// ConfiguredImageToolProvider 按智能体配置的图片模型构造会话感知的生图工具。
// 由 ai_image_gen 在初始化阶段注入，避免 agent 反向依赖业务插件。
type ConfiguredImageToolProvider func(ctx context.Context, sessionID string, userID, orgID, modelID uint) []tool.BaseTool

var configuredImageToolProvider ConfiguredImageToolProvider

// RegisterConfiguredImageToolProvider 注册自定义智能体的生图工具构造器。
func RegisterConfiguredImageToolProvider(provider ConfiguredImageToolProvider) {
	configuredImageToolProvider = provider
}

// appendConfiguredImageTools 给选择了图片模型的自定义智能体追加生图工具。
// fixedImageEnabled 表示该固定智能体已经通过 AgentToolProvider 挂载，需避免同名工具重复。
func appendConfiguredImageTools(
	ctx context.Context,
	list []tool.BaseTool,
	sessionID string,
	userID, orgID uint,
	modelID *uint,
	fixedImageEnabled bool,
) []tool.BaseTool {
	if configuredImageToolProvider == nil || modelID == nil || *modelID == 0 || fixedImageEnabled {
		return list
	}
	list = append(list, configuredImageToolProvider(ctx, sessionID, userID, orgID, *modelID)...)
	return list
}

// RegisterChatImageSupport 注册聊天生图支持：agentUUIDs 为挂了 image_generator 的固定 agent，
// promptFunc 构造生图系统提示（基础引导 + 会话近期生成图列表）。init 期写入、运行期只读。
func RegisterChatImageSupport(agentUUIDs []string, promptFunc func(sessionID string, userID uint) string) {
	for _, u := range agentUUIDs {
		if u = strings.ToLower(strings.TrimSpace(u)); u != "" {
			chatImageAgents[u] = true
		}
	}
	chatImagePromptFunc = promptFunc
}

// ChatImageEnabled 该 agent 是否挂了聊天生图工具（注册表命中）。
func ChatImageEnabled(agentUUID string) bool {
	return chatImageAgents[strings.ToLower(strings.TrimSpace(agentUUID))]
}

// buildRecentImagesPrompt 生图系统提示：注册了聊天生图支持时由业务插件构造（含本会话最近生成图，
// 供跨轮改图引用）；未注册（真·纯净版）时无图可注入。
func buildRecentImagesPrompt(sessionID string, userID uint) string {
	if chatImagePromptFunc == nil {
		return ""
	}
	return chatImagePromptFunc(sessionID, userID)
}

// agentBillingIdentity 完整版按 agent 归属解析计费身份。纯净版无按次计费，返回 0 值。
func agentBillingIdentity(agentUUID string) (userID, orgID uint) {
	_ = agentUUID
	return 0, 0
}

// —— 以下两个是纯函数，与 ai_image_gen 无关，从原文件原样保留 ——

// userMessageImageURLs 从本轮用户消息里取出图片附件 URL(用户「引用」某张生成图 或 上传图片)。
func userMessageImageURLs(content []schema.ChatMessagePart) []string {
	urls := make([]string, 0, 2)
	for _, p := range content {
		if p.Type == schema.ChatMessagePartTypeImageURL && p.ImageURL != nil && p.ImageURL.URL != "" {
			urls = append(urls, p.ImageURL.URL)
		}
	}
	return urls
}

// buildQuotedImagesPrompt 把用户本轮引用/上传的图片作为"优先改图基准"注入系统提示。
func buildQuotedImagesPrompt(urls []string) string {
	if len(urls) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n【用户本轮引用/上传的图片=改图基准，最高优先级】用户要在以下这张(些)图基础上修改，" +
		"生成图片时【必须】把它们作为参考图（优先于上面的「本会话已生成的图片」列表）：\n")
	for i, u := range urls {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, u))
	}
	return b.String()
}
