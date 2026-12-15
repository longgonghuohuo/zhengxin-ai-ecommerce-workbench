package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/ai_image_gen/model/request"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
	"go.uber.org/zap"
)

// ============================================================================
// agent 对话内联生图工具（image_generator）
// ----------------------------------------------------------------------------
// 通过 agent 插件的注册点挂到固定 agent（通用助手/创作助手）和配置了图片模型的自定义智能体上，
// 依赖方向保持 ai_image_gen → agent 单向。固定 agent 使用 model_manager 的默认图片模型；
// 自定义智能体使用编辑页所选模型，均不暴露给对话模型临时选择。
//
// 结果 JSON 形状与前端图卡合同对齐（thought-timeline.tsx ImageGenResult）：
// {success, image_urls[], prompt, model, aspect_ratio, error}。
// 复用 CreateAiImage 的任务落库/异步生成/积分扣费/SSE 通知，工具内轮询任务行拿结果，
// 因此生成历史照常出现在「AI 生图」页面，计费口径与页面生图一致。
// ============================================================================

// agentImageToolTimeout 单次生图轮询上限。gpt-image-2 通常 1~2 分钟出图。
const agentImageToolTimeout = 4 * time.Minute

// AgentImageTool 会话感知的 image_generator 工具。
type AgentImageTool struct {
	sessionID string
	userID    uint
	orgID     uint
	modelID   *uint
}

// BuildAgentImageTools agent 工具构造器（签名对齐 agentService.AgentToolProvider）。
func BuildAgentImageTools(ctx context.Context, sessionID string, userID, orgID uint) []tool.BaseTool {
	return []tool.BaseTool{&AgentImageTool{sessionID: sessionID, userID: userID, orgID: orgID}}
}

// BuildConfiguredAgentImageTools 为自定义智能体构造使用其所选图片模型的工具。
func BuildConfiguredAgentImageTools(ctx context.Context, sessionID string, userID, orgID, modelID uint) []tool.BaseTool {
	return []tool.BaseTool{&AgentImageTool{
		sessionID: sessionID,
		userID:    userID,
		orgID:     orgID,
		modelID:   &modelID,
	}}
}

// agentImageParams image_generator 入参。
type agentImageParams struct {
	Prompt      string   `json:"prompt"`
	AspectRatio string   `json:"aspect_ratio"`
	ImageUrls   []string `json:"image_urls"`
}

// agentImageResult 工具输出（前端图卡按此形状渲染）。
type agentImageResult struct {
	Success     bool     `json:"success"`
	ImageUrls   []string `json:"image_urls,omitempty"`
	Prompt      string   `json:"prompt,omitempty"`
	Model       string   `json:"model,omitempty"`
	AspectRatio string   `json:"aspect_ratio,omitempty"`
	Error       string   `json:"error,omitempty"`
}

// Info 返回工具信息。
func (t *AgentImageTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "image_generator",
		Desc: "根据文字描述生成图片，或在用户提供的图片基础上修改（image_urls 传参考图/待改图）。" +
			"用户要求画图/生成图片/改图时调用本工具，把画面描述整理成具体、细节丰富的 prompt。" +
			"生成需要一到两分钟，调用后耐心等待结果，不要重复调用。",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"prompt": {Type: schema.String, Desc: "画面描述（主体、动作、风格、构图、光线等，越具体越好）", Required: true},
			"aspect_ratio": {
				Type:     schema.String,
				Desc:     "宽高比：1:1 / 16:9 / 9:16 / 4:3 / 3:4，默认 1:1",
				Required: false,
			},
			"image_urls": {
				Type:     schema.Array,
				ElemInfo: &schema.ParameterInfo{Type: schema.String},
				Desc:     "参考图/待修改图片的 URL 列表（改图时必传，纯文生图省略）",
				Required: false,
			},
		}),
	}, nil
}

// InvokableRun 执行生图。始终返回结果 JSON（success=false 携带 error），
// 不返回 Go error——工具报错会让整轮对话 NodeRunError 断流，而生图失败应作为可见结果反馈。
func (t *AgentImageTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	var p agentImageParams
	if err := json.Unmarshal([]byte(params), &p); err != nil {
		return agentImageFail("", "", "参数解析失败: "+err.Error()), nil
	}
	if p.Prompt == "" {
		return agentImageFail("", "", "缺少画面描述 prompt"), nil
	}
	if p.AspectRatio == "" {
		p.AspectRatio = "1:1"
	}

	// 模型：固定通用助手使用默认图片模型；自定义智能体可指定自己的图片模型。
	m, err := resolveAgentImageModel(ctx, t.modelID)
	if err != nil {
		if t.modelID == nil {
			return agentImageFail(p.Prompt, p.AspectRatio, "未配置可用的默认图片模型，请在「模型管理」设置: "+err.Error()), nil
		}
		return agentImageFail(p.Prompt, p.AspectRatio, "智能体配置的图片模型不可用，请重新选择并发布: "+err.Error()), nil
	}

	action := "generate"
	if len(p.ImageUrls) > 0 {
		action = "edit"
	}
	req := &request.CreateAiImageRequest{
		ModelID:     m.ID,
		Model:       m.Name,
		Action:      action,
		Prompt:      p.Prompt,
		ImageUrls:   p.ImageUrls,
		AspectRatio: p.AspectRatio,
		BizRef:      "agent:" + t.sessionID,
	}

	resp, err := ServiceGroupApp.AiImageService.CreateAiImage(req, t.userID, t.orgID)
	if err != nil {
		global.GVA_LOG.Error("agent 生图任务创建失败",
			zap.Error(err), zap.String("sessionID", t.sessionID), zap.String("model", m.Name))
		return agentImageFail(p.Prompt, p.AspectRatio, "创建生图任务失败: "+err.Error()), nil
	}

	// 轮询任务行直到终态：生成/落库/扣费在异步链路里完成，这里只等结果。
	deadline := time.Now().Add(agentImageToolTimeout)
	for {
		select {
		case <-ctx.Done():
			return agentImageFail(p.Prompt, p.AspectRatio,
				"会话已中断，生成仍在后台进行，完成后可在「AI 生图」页面查看"), nil
		case <-time.After(2 * time.Second):
		}

		var row model.AiImage
		if err := global.GVA_DB.First(&row, resp.ID).Error; err != nil {
			global.GVA_LOG.Warn("agent 生图任务查询失败",
				zap.Error(err), zap.Uint("aiImageID", resp.ID), zap.String("sessionID", t.sessionID))
			continue
		}
		switch row.Status {
		case model.StatusCompleted:
			var urls []string
			if row.ResultImages != "" {
				if err := json.Unmarshal([]byte(row.ResultImages), &urls); err != nil {
					return agentImageFail(p.Prompt, p.AspectRatio, "解析生成结果失败: "+err.Error()), nil
				}
			}
			out, _ := json.Marshal(agentImageResult{
				Success:     true,
				ImageUrls:   urls,
				Prompt:      p.Prompt,
				Model:       m.Name,
				AspectRatio: p.AspectRatio,
			})
			return string(out), nil
		case model.StatusFailed:
			msg := row.ErrorMessage
			if msg == "" {
				msg = "图片生成失败"
			}
			return agentImageFail(p.Prompt, p.AspectRatio, msg), nil
		}

		if time.Now().After(deadline) {
			return agentImageFail(p.Prompt, p.AspectRatio,
				fmt.Sprintf("生成超时（%.0f 分钟），任务仍在后台进行，完成后可在「AI 生图」页面查看", agentImageToolTimeout.Minutes())), nil
		}
	}
}

// resolveAgentImageModel 解析 agent 对话实际使用的图片模型。
// modelID 为空时保持通用对话现有行为，使用 model_manager 的默认图片模型。
func resolveAgentImageModel(ctx context.Context, modelID *uint) (mmModel.Model, error) {
	return resolveAgentImageModelWith(
		ctx,
		modelID,
		func(ctx context.Context) (mmModel.Model, error) {
			return mmService.Service.DefaultService.GetDefault(ctx, mmModel.DefaultKeyImage)
		},
		mmService.Service.ModelService.GetModel,
	)
}

func resolveAgentImageModelWith(
	ctx context.Context,
	modelID *uint,
	defaultLookup func(context.Context) (mmModel.Model, error),
	configuredLookup func(context.Context, uint) (mmModel.Model, error),
) (mmModel.Model, error) {
	if modelID == nil || *modelID == 0 {
		return defaultLookup(ctx)
	}

	m, err := configuredLookup(ctx, *modelID)
	if err != nil {
		return mmModel.Model{}, fmt.Errorf("查询模型 %d 失败: %w", *modelID, err)
	}
	if m.ModelType != "image" {
		return mmModel.Model{}, fmt.Errorf("模型 %d 类型为 %q，不是图片生成模型", *modelID, m.ModelType)
	}
	if m.Status == nil || !*m.Status {
		return mmModel.Model{}, fmt.Errorf("图片模型 %d 未启用", *modelID)
	}
	if m.Provider.Status == nil || !*m.Provider.Status {
		return mmModel.Model{}, fmt.Errorf("图片模型 %d 的服务商未启用", *modelID)
	}
	return m, nil
}

// BuildChatImagePrompt 聊天生图系统提示（经 agent 的 RegisterChatImageSupport 注入）：
// 基础引导（要图必须调工具、禁止拿 UI 卡片冒充）+ 本会话最近生成图列表（跨轮改图引用——
// 工具结果 ReturnDirectly 不回流文本历史，不注入的话模型下一轮不知道上一张图的 URL）。
func BuildChatImagePrompt(sessionID string, userID uint) string {
	var b strings.Builder
	b.WriteString("\n\n【生图能力】用户要求生成/画/修改图片时，必须调用 image_generator 工具真正出图；" +
		"禁止用 artifact/render_ui 做 UI 卡片或用文字描述冒充图片，也不要只口头答应「我来画」而不调工具。" +
		"需求含糊时用合理默认补全直接生成，不要反复追问。")
	urls := ServiceGroupApp.AiImageService.RecentResultImagesByBizRef("agent:"+sessionID, userID, 5)
	if len(urls) > 0 {
		b.WriteString("\n【本会话已生成的图片（从新到旧）】用户要求“在原图/上一张的基础上修改、换风格、加元素”时，" +
			"必须把要修改的那张图的 URL 传入 image_generator 的 image_urls（用户未指明时用第 1 张=最新）；" +
			"要求全新图片时不要传 image_urls：\n")
		for i, u := range urls {
			b.WriteString(fmt.Sprintf("%d. %s\n", i+1, u))
		}
	}
	return b.String()
}

// agentImageFail 组装失败结果 JSON。
func agentImageFail(prompt, aspectRatio, errMsg string) string {
	out, _ := json.Marshal(agentImageResult{
		Success:     false,
		Prompt:      prompt,
		AspectRatio: aspectRatio,
		Error:       errMsg,
	})
	return string(out)
}
