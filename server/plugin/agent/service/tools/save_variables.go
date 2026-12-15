package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

// SaveVariablesFunc 由 service 层注入：把变量值合并写入当前会话(agent_sessions.variables)。
type SaveVariablesFunc func(ctx context.Context, values map[string]string) error

// SaveVariablesTool 会话变量保存工具。
//
// 配合「会话变量协议」提示词块使用：模型从对话中推断出变量值（或用户明确给出）后调用本工具，
// 值落库到会话，下一轮 {{key}} 占位即按真实值渲染。只接受该 agent 定义过的变量名，其余忽略。
type SaveVariablesTool struct {
	allowedKeys map[string]struct{}
	keyList     string
	save        SaveVariablesFunc
}

// Info 返回工具信息。
func (t *SaveVariablesTool) Info(ctx context.Context) (*schema.ToolInfo, error) {
	return &schema.ToolInfo{
		Name: "save_variables",
		Desc: "保存/更新本会话的变量值。当你从对话中推断出某个会话变量的值、或用户明确给出时立即调用；" +
			"可一次保存多个。可用变量名：" + t.keyList + "。" +
			"示例参数：{\"variables\":{\"audience\":\"宝妈\"}}",
		ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
			"variables": {
				Type:     "object",
				Desc:     "变量名→值 的映射，只接受已定义的变量名",
				Required: true,
			},
		}),
	}, nil
}

// InvokableRun 解析参数并过滤到已定义的变量名后落库。
func (t *SaveVariablesTool) InvokableRun(ctx context.Context, params string, opts ...tool.Option) (string, error) {
	if t.save == nil {
		return "save_variables 暂不可用（未正确初始化），请继续对话不必重试。", nil
	}
	// 允许 {"variables":{...}} 或直接 {...} 两种形态
	var wrapper struct {
		Variables map[string]any `json:"variables"`
	}
	if err := json.Unmarshal([]byte(params), &wrapper); err != nil {
		return "save_variables 调用失败：参数不是合法JSON，请以 {\"variables\":{\"键\":\"值\"}} 形式重新调用。", nil
	}
	raw := wrapper.Variables
	if raw == nil {
		if err := json.Unmarshal([]byte(params), &raw); err != nil || raw == nil {
			return "参数为空，未保存任何变量", nil
		}
	}
	values := make(map[string]string, len(raw))
	skipped := make([]string, 0)
	for k, v := range raw {
		if _, ok := t.allowedKeys[k]; !ok {
			skipped = append(skipped, k)
			continue
		}
		values[k] = fmt.Sprintf("%v", v)
	}
	if len(values) == 0 {
		return "没有可保存的已定义变量（未定义的键：" + strings.Join(skipped, ",") + "）", nil
	}
	if err := t.save(ctx, values); err != nil {
		return "", fmt.Errorf("保存会话变量失败: %w", err)
	}
	saved := make([]string, 0, len(values))
	for k := range values {
		saved = append(saved, k)
	}
	msg := "已保存变量: " + strings.Join(saved, ",")
	if len(skipped) > 0 {
		msg += "（忽略未定义的键: " + strings.Join(skipped, ",") + "）"
	}
	return msg, nil
}

// CreateSaveVariablesTool 用允许的变量名与注入的落库函数构造 save_variables 工具。
func CreateSaveVariablesTool(keys []string, save SaveVariablesFunc) tool.BaseTool {
	allowed := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		allowed[k] = struct{}{}
	}
	return &SaveVariablesTool{
		allowedKeys: allowed,
		keyList:     strings.Join(keys, ", "),
		save:        save,
	}
}
