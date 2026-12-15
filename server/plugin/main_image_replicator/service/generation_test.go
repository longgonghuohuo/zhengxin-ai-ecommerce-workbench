package service

import (
	"strings"
	"testing"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/main_image_replicator/model"
)

func TestGenerationPromptForOutputOverridesLegacyFixedSize(t *testing.T) {
	legacy := model.Result{Prompt: "输出单张 1024x1536 竖版高质感电商主图"}
	prompt := generationPromptForOutput(legacy, 800, 800, 1024, 1024)
	for _, required := range []string{"V1 历史任务重试", "参考图 800x800（1:1）", "输出 1024x1024", "忽略下方旧提示词"} {
		if !strings.Contains(prompt, required) {
			t.Fatalf("generationPromptForOutput() missing %q", required)
		}
	}
}

func TestGenerationPromptForOutputKeepsV2Prompt(t *testing.T) {
	result := model.Result{Prompt: "V2 prompt", OutputWidth: 1024, OutputHeight: 1024}
	if prompt := generationPromptForOutput(result, 800, 800, 1024, 1024); prompt != result.Prompt {
		t.Fatalf("generationPromptForOutput() = %q, want unchanged V2 prompt", prompt)
	}
}
