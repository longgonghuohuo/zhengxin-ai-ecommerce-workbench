package tools

import (
	"context"

	"github.com/cloudwego/eino-ext/components/tool/sequentialthinking"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"go.uber.org/zap"
)

// GetAgentTools 根据 AgentID 获取其可用的工具列表 (BaseTool)
//
// enableUI（可选变参，默认 false）为 true 时把 render_ui(生成式UI)工具加入工具集，不影响既有 agent。
// 设为变参是为了兼容历史 5 参调用方（如 music_manager），避免跨插件改动。
func GetAgentTools(ctx context.Context, kbIDs []uint, mcpIDs []uint, skillNames []string, imageGenLLMID *uint, workflowIDs []uint, enableUIOpt ...bool) (toolList compose.ToolsNodeConfig, err error) {
	enableUI := false
	if len(enableUIOpt) > 0 {
		enableUI = enableUIOpt[0]
	}
	// --- 1. 尝试创建知识库工具 ---
	toollist := []tool.BaseTool{}
	if len(kbIDs) > 0 {
		kbTool := getKnowledgeBaseTool(kbIDs)
		// 判断知识库是否存在
		if kbTool != nil {
			toollist = append(toollist, kbTool) // 添加到列表
		}
	}
	if len(mcpIDs) > 0 {
		// --- 2. 尝试创建MCP工具 ---
		mcpTools, err := CreateMCPTools(ctx, mcpIDs)
		if err != nil {
			// MCP工具创建失败，记录错误但不中断整个流程
			global.GVA_LOG.Warn("创建MCP工具失败", zap.Error(err), zap.Any("mcpIDs", mcpIDs))
		} else if mcpTools != nil {
			toollist = append(toollist, mcpTools...) // 添加到列表
		}
	}

	// --- 3. 尝试创建Skills工具 ---
	if len(skillNames) > 0 {
		skillTool, err := CreateSkillsTool(ctx, skillNames)
		if err != nil {
			global.GVA_LOG.Warn("创建Skills工具失败", zap.Error(err), zap.Any("skillNames", skillNames))
		} else if skillTool != nil {
			toollist = append(toollist, skillTool)
		}
	}

	// --- 4/5. 图像生成与工作流工具 ---
	// 纯净版不含 ai_image_gen / workflow 插件，这两个挂载点被移除。
	// 参数 imageGenLLMID / workflowIDs 保留在签名里（数据库字段还在，历史配置不报错），
	// 配置了也只是安静地不生效。要接回：参照 git 历史恢复本段，并引入对应插件。
	_ = imageGenLLMID
	_ = workflowIDs

	// --- 6. 生成式UI(render_ui)工具 + 终结型提问工具(ask_question) ---
	if enableUI {
		uiTool, err := CreateRenderUITool(ctx)
		if err != nil {
			global.GVA_LOG.Warn("创建生成式UI工具失败", zap.Error(err))
		} else if uiTool != nil {
			toollist = append(toollist, uiTool)
		}
		// ask_question：向用户提问的终结型工具(调用即结束本轮，等待回答)。
		// 与 render_ui 分离是因为 ReturnDirectly 按工具名生效——提问要终结、造物要继续，不能共用一个名字。
		toollist = append(toollist, CreateAskQuestionTool())
		// 再以 Claude 原生名 AskUserQuestion 别名注册一份：Claude 开思考时常按训练先验
		// 调用该名，ToolNode 未索引会 NodeRunError 致整轮无正文返回(见桥侧 IsAskQuestionTool)。
		toollist = append(toollist, CreateAskQuestionAliasTools()...)
	}

	// --- 7. 全网搜索(知乎 global_search) + 网页阅读(web_fetch)：默认常备，组成「搜索+读全文」两段式 ---
	//     用户可在输入框「+」菜单关闭联网搜索(chat.go 经 WithWebSearch 写入 ctx)；未显式关闭 = 保持开启。
	//     公开页/机器人等未设置该 ctx 的链路默认开启，行为不变。
	if webSearchEnabledFromCtx(ctx) {
		toollist = append(toollist, CreateWebSearchTool(), CreateWebFetchTool())
	}

	// --- 8. 语义查询工具：纯净版不含 semantic 插件，挂载点已移除 ---

	// 工具数量护栏：业界经验 3-5 个工具时模型选对率最高，超过 10 个开始系统性选错/漏用。
	// 不硬拦（可能是 MCP/技能堆出来的合理配置），但打点告警提醒运营侧收敛 agent 配置。
	if len(toollist) > 8 {
		names := make([]string, 0, len(toollist))
		for _, t := range toollist {
			if ti, ierr := t.Info(ctx); ierr == nil && ti != nil {
				names = append(names, ti.Name)
			}
		}
		global.GVA_LOG.Warn("agent 工具数量过多，模型工具选择准确率会下降，建议收敛配置",
			zap.Int("toolCount", len(toollist)), zap.Any("tools", names))
	}

	toolList = compose.ToolsNodeConfig{
		Tools: toollist,
	}

	if len(toolList.Tools) == 0 {
		tool, err := sequentialthinking.NewTool()
		if err != nil {
			panic(err)
		}

		toolList.Tools = append(toolList.Tools, tool)
	}

	return toolList, nil // 返回收集到的所有工具
}
