package service

import (
	"context"

	"github.com/cloudwego/eino/components/tool"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model"
	tools "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/tools"
	"gorm.io/datatypes"
)

// buildSaveVariablesTool 构造 save_variables 工具(闭包捕获 sessionID)：模型从对话中推断出
// 变量值后调用，合并落库到会话，下一轮提示词 {{key}} 即按真实值渲染。只接受已定义的变量名。
func buildSaveVariablesTool(sessionID string, defs []model.AgentVariable) tool.BaseTool {
	keys := make([]string, 0, len(defs))
	for _, d := range defs {
		keys = append(keys, d.Key)
	}
	return tools.CreateSaveVariablesTool(keys, func(ctx context.Context, values map[string]string) error {
		return mergeSessionVariables(ctx, sessionID, values)
	})
}

// mergeSessionVariables 把变量值合并写入会话(保留已有其他键，不整体覆盖)。
// 与 resolveSessionVariables 的整体覆盖不同：那是开场表单的一次性提交，这里是模型的增量推断。
func mergeSessionVariables(ctx context.Context, sessionID string, values map[string]string) error {
	if sessionID == "" || len(values) == 0 {
		return nil
	}
	var sess model.AgentSession
	if err := global.GVA_DB.WithContext(ctx).Select("session_id, variables").
		Where("session_id = ?", sessionID).First(&sess).Error; err != nil {
		return err
	}
	merged := sess.Variables
	if merged == nil {
		merged = datatypes.JSONMap{}
	}
	for k, v := range values {
		merged[k] = v
	}
	return global.GVA_DB.WithContext(ctx).Model(&model.AgentSession{}).
		Where("session_id = ?", sessionID).Update("variables", merged).Error
}
