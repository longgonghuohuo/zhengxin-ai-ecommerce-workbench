package agent_builder

import (
	"context"
	"strings"

	"github.com/cloudwego/eino/schema"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	mmservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// SummarizeReasoning 用模型管理里配置的「快速模型」(DefaultKeyFast)为思考片段生成一句
// 动作名摘要（类 Claude 的 thinking summary，显示在思考块折叠态的标签行）。
// 未配置快速模型或调用失败时返回空串——前端回退到首句启发式，不影响主流程。
// 同步阻塞（一次小模型调用），调用方应放在 goroutine 里，别挡住主事件流。
func SummarizeReasoning(ctx context.Context, text string) string {
	fast, err := mmservice.Service.DefaultService.GetDefaultFast(ctx)
	if err != nil || fast.ID == 0 {
		return ""
	}
	runes := []rune(text)
	if len(runes) > 600 {
		runes = runes[:600]
	}
	cm := NewChatModelWithConfig(ctx, fast.ID, agentModel.AgentModelConfig{}, ReasoningModeOff)
	if cm == nil {
		return ""
	}
	out, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("你是AI思考过程的旁白。用一句不超过16个字的中文短语概括这段思考正在做什么，动词开头；只输出这个短语本身，不要引号、句号或任何解释。"),
		schema.UserMessage(string(runes)),
	})
	if err != nil || out == nil {
		return ""
	}
	s := strings.Trim(strings.TrimSpace(out.Content), "\"「」'『』。 ")
	if s == "" {
		return ""
	}
	if r := []rune(s); len(r) > 30 {
		s = string(r[:30]) + "…"
	}
	return s
}
