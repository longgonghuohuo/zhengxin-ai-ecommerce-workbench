package service

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino/schema"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

var PromptGenerator = new(promptGenerator)

type promptGenerator struct{}

// 提示词生成模板 (参考 Dify)
const PROMPT_GENERATE_TEMPLATE = `Here is a task description for which I would like you to create a high-quality prompt template:
<task_description>
%s
</task_description>

%s

Based on task description, please create a well-structured prompt template that another AI could use to consistently complete the task. The prompt template should include:
- Clear instructions demarcated with <instruction> tags
- Relevant examples with <example> tags (include at least 2-3 pairs)
- Use the same language as task description (if the task is in Chinese, respond in Chinese)
- The prompt should be detailed and comprehensive

Please generate the full prompt template with at least 300 words. Output the prompt directly without any wrapper or explanation.`

// GeneratePrompt 生成提示词
func (s *promptGenerator) GeneratePrompt(ctx context.Context, req *request.GeneratePromptRequest) (*response.GeneratePromptResponse, error) {
	// 获取模型信息（需要预加载 Provider）
	var model mmModel.Model
	if err := global.GVA_DB.Preload("Provider").Where("id = ?", req.ModelId).First(&model).Error; err != nil {
		return nil, fmt.Errorf("模型不存在: %v", err)
	}
	if err := mmModel.RequireModel(&model, mmModel.DefaultKeyLLM); err != nil {
		return nil, err
	}

	// 构建理想输出部分
	idealOutputPart := ""
	if req.IdealOutput != "" {
		idealOutputPart = fmt.Sprintf(`
The ideal output format/style should be like:
<ideal_output>
%s
</ideal_output>
`, req.IdealOutput)
	}

	// 构建最终的提示词
	finalPrompt := fmt.Sprintf(PROMPT_GENERATE_TEMPLATE, req.Instruction, idealOutputPart)

	// 如果有当前提示词，使用修改模式
	if req.CurrentPrompt != "" {
		finalPrompt = fmt.Sprintf(`You are a prompt optimization expert. Please modify the following prompt based on the user's instruction.

<current_prompt>
%s
</current_prompt>

<modification_instruction>
%s
</modification_instruction>

%s

Please output the modified prompt directly without any wrapper or explanation. Keep the same language as the original prompt.`, req.CurrentPrompt, req.Instruction, idealOutputPart)
	}

	// 通过统一工厂创建模型客户端（按 provider.type 选 OpenAI兼容/Claude/Gemini 适配器）
	chatModel, err := agent_builder.BuildChatModel(ctx, model, agentModel.AgentModelConfig{}, "off")
	if err != nil {
		return nil, fmt.Errorf("创建模型客户端失败: %v", err)
	}

	// 构建消息
	messages := []*schema.Message{
		{
			Role:    schema.System,
			Content: "You are an expert prompt engineer. Your task is to create high-quality, well-structured prompts that help AI assistants perform tasks effectively. Always respond in the same language as the user's input.",
		},
		{
			Role:    schema.User,
			Content: finalPrompt,
		},
	}

	// 调用模型生成
	resp, err := chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("生成提示词失败: %v", err)
	}

	// 提取生成的内容
	generatedPrompt := ""
	if resp != nil && resp.Content != "" {
		generatedPrompt = resp.Content
	}

	return &response.GeneratePromptResponse{
		Prompt: generatedPrompt,
	}, nil
}
