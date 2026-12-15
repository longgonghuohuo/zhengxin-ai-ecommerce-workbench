package service

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
)

// A2UIArtifactType 生成式 UI 作为「造物」落库的类型标识。
const A2UIArtifactType = "application/vnd.a2ui"

// renderUIArtifactTool 会话感知的 render_ui：
//   - question 提问组件 → 走提问面板通道(桥在调用阶段已发 "ui" 事件+落 ui 消息)，工具只回一句确认；
//   - 其余 UI(卡片/表格等大块产物) → 作为「造物」(artifact, type=application/vnd.a2ui)落库并返回
//     artifact 结果 JSON，桥按造物处理：消息流指针卡片 + 右侧造物面板 + 思考时间线内联一步。
type renderUIArtifactTool struct {
	sessionID string
}

// Info 复用通用 render_ui 的工具契约（名称/参数/描述一致，模型无感）。
func (t *renderUIArtifactTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return (&tools.RenderUITool{}).Info(ctx)
}

// InvokableRun 按组件类型分流：question 直接确认；其余落库为 a2ui 造物。
// 嵌在树里的 question 节点会被摘除(桥侧已单独下发到提问面板)，剩余内容才进造物；
// 摘空后无实质内容则不建造物。
// 【重要】任何失败都以描述文本 + nil error 返回让模型自纠——hard error 会被 ADK 升级为
// NodeRunError 中断整轮(踩过：超长参数 JSON 写坏直接把对话打断)。坏 JSON 先尝试截尾修复挽救。
func (t *renderUIArtifactTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	tree, _, isQuestion, title := agent_builder.SplitRenderUIArguments(params)
	if tree == nil {
		// 尝试修复尾部截断/未闭合的 JSON（超长卡片参数常被模型写断）
		if fixed, ok := agent_builder.RepairPartialJSON(params); ok {
			tree, _, isQuestion, title = agent_builder.SplitRenderUIArguments(fixed)
		}
	}
	if tree == nil {
		return "render_ui 调用失败：ui 参数不是合法JSON。请重新调用一次，参数形如 {\"ui\":{\"type\":\"card\",...}}；注意字符串内的引号要转义、整棵树必须闭合。", nil
	}
	if isQuestion {
		return "已向用户展示问题选项，等待用户选择后继续", nil
	}
	if agent_builder.IsEmptyUITree(tree) {
		return "已向用户展示问题选项，等待用户选择后继续", nil
	}
	if title == "" {
		title = "界面卡片"
	}
	cmd := ArtifactCommand{
		Command: "create",
		Type:    A2UIArtifactType,
		Title:   title,
		Content: string(tree),
	}
	b, err := json.Marshal(cmd)
	if err != nil {
		return "", fmt.Errorf("构造造物命令失败: %w", err)
	}
	return Service.Artifact.ApplyArtifactFromJSON(ctx, t.sessionID, nil, string(b))
}

// replaceRenderUITool 把工具集中的通用 render_ui 替换为会话感知版本(非 question UI 走造物)。
// 未找到 render_ui(如 enableUI 关闭)时不做任何事。
func replaceRenderUITool(ctx context.Context, list []tool.BaseTool, sessionID string) {
	for i, tl := range list {
		info, err := tl.Info(ctx)
		if err != nil || info == nil {
			continue
		}
		if info.Name == "render_ui" {
			list[i] = &renderUIArtifactTool{sessionID: sessionID}
			return
		}
	}
}
