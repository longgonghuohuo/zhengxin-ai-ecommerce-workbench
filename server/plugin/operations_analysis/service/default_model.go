package service

import (
	"context"
	"errors"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
	mmRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/model/request"
	mmService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/model_manager/service"
)

// DefaultModelName is this plugin's requested model, not the global Nuwa default.
const DefaultModelName = "claude-opus-4-7"

func defaultAnalysisModel(ctx context.Context) (*uint, error) {
	candidates, err := mmService.Service.ModelService.GetAllModels(ctx, mmRequest.AllModelSearch{ModelType: "llm"})
	if err != nil {
		return nil, err
	}
	var selected *uint
	for _, candidate := range candidates {
		if candidate.Name != DefaultModelName {
			continue
		}
		if selected != nil {
			return nil, errors.New("存在多个 Claude Opus 4.7 配置，请在项目中明确选择模型")
		}
		m, err := mmService.Service.ModelService.GetModel(ctx, candidate.ID)
		if err != nil {
			return nil, err
		}
		if err := agent_builder.ValidateManagedModel(m, true); err != nil {
			return nil, err
		}
		if m.FunctionCall == nil || !*m.FunctionCall {
			return nil, errors.New("Claude Opus 4.7 必须支持工具调用才能进行小组交接")
		}
		id := m.ID
		selected = &id
	}
	if selected == nil {
		return nil, errors.New("请先在模型管理启用 Claude Opus 4.7，再为成员选择该模型")
	}
	return selected, nil
}
