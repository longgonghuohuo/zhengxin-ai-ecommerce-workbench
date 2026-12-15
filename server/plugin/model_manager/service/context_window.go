package service

import (
	"context"
	"strings"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model"
)

// DefaultContextWindow 未知模型的兜底上下文窗口(token)。
const DefaultContextWindow = 32000

// contextWindowByName 按模型名(小写包含匹配)给出兜底上下文窗口；偏保守以避免超长报错。
func contextWindowByName(name string) int {
	n := strings.ToLower(name)
	switch {
	case strings.Contains(n, "gemini"):
		return 1000000
	case strings.Contains(n, "claude"):
		return 200000
	case strings.Contains(n, "gpt-4o"), strings.Contains(n, "gpt-4.1"),
		strings.Contains(n, "gpt-4-turbo"), strings.Contains(n, "gpt-5"),
		strings.Contains(n, "o1"), strings.Contains(n, "o3"):
		return 128000
	case strings.Contains(n, "qwen"), strings.Contains(n, "doubao"),
		strings.Contains(n, "glm"), strings.Contains(n, "moonshot"),
		strings.Contains(n, "kimi"), strings.Contains(n, "ernie"):
		return 131072
	case strings.Contains(n, "deepseek"):
		// V4/V3.1 扩到 128k；其余 deepseek 按 64k 保守
		if strings.Contains(n, "v4") || strings.Contains(n, "v3.1") {
			return 131072
		}
		return 65536
	default:
		return DefaultContextWindow
	}
}

// ResolveContextWindowFor 返回模型有效上下文窗口：DB 值(>0)优先，否则按模型名兜底。
func ResolveContextWindowFor(m model.Model) int {
	if m.ContextWindow > 0 {
		return m.ContextWindow
	}
	return contextWindowByName(m.Name)
}

// ResolveContextWindow 按模型 ID 解析有效上下文窗口；取不到给默认值。
func (s *ModelService) ResolveContextWindow(ctx context.Context, id uint) int {
	if id == 0 {
		return DefaultContextWindow
	}
	var m model.Model
	if err := global.GVA_DB.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		return DefaultContextWindow
	}
	return ResolveContextWindowFor(m)
}
