package service

import (
	"context"
	"errors"
	"strings"

	"github.com/cloudwego/eino/schema"
)

// capabilityPromptMaxRunes 送给快速模型的系统提示词截断上限（能力声明只需要抓主旨，全文没必要）。
const capabilityPromptMaxRunes = 6000

// GenerateCapability 用快速模型把系统提示词蒸馏成 1-2 句「能力声明」——
// 多智能体编排时组长按它判断任务该派给谁（编辑页系统提示词变更后自动调用）。
func (s *agt) GenerateCapability(ctx context.Context, systemPrompt string) (string, error) {
	prompt := strings.TrimSpace(systemPrompt)
	if prompt == "" {
		return "", errors.New("系统提示词为空")
	}
	if r := []rune(prompt); len(r) > capabilityPromptMaxRunes {
		prompt = string(r[:capabilityPromptMaxRunes])
	}

	chatModel, err := buildFastChatModel(ctx)
	if err != nil {
		return "", err
	}
	out, err := chatModel.Generate(ctx, []*schema.Message{
		{
			Role: schema.System,
			Content: "根据下面这个 AI 助理的系统提示词，用 1-2 句简体中文概括它的能力声明：它擅长什么、什么样的任务应该派给它。" +
				"写给「多智能体编排的组长」看，用于按能力分派任务。直接输出声明本身，不要前缀、引号或解释。",
		},
		{Role: schema.User, Content: prompt},
	})
	if err != nil {
		return "", err
	}
	capability := strings.TrimSpace(out.Content)
	if capability == "" {
		return "", errors.New("生成结果为空")
	}
	return capability, nil
}
