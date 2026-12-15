package agent_builder

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/invopop/jsonschema"
)

// CustomEmptyParamsOneOf 自定义的空参数schema实现，强制包含properties字段
type CustomEmptyParamsOneOf struct{}

func (c *CustomEmptyParamsOneOf) ToJSONSchema() (*jsonschema.Schema, error) {
	// 返回一个包装的schema，它会在序列化时强制包含properties字段
	baseSchema := &jsonschema.Schema{
		Type:       "object",
		Properties: jsonschema.NewProperties(),
	}

	// 这里我们返回原始的schema，但是在其他地方处理序列化问题
	return baseSchema, nil
}

// 实现MarshalJSON方法来确保CustomEmptyParamsOneOf序列化时包含properties
func (c *CustomEmptyParamsOneOf) MarshalJSON() ([]byte, error) {
	// 直接返回包含properties字段的JSON，绕过jsonschema.Schema的omitempty行为
	return []byte(`{"type":"object","properties":{}}`), nil
}

// FixedToolWrapper 包装工具以修复schema问题，但不影响实际参数传递
type FixedToolWrapper struct {
	originalTool tool.BaseTool
	fixedInfo    *schema.ToolInfo
}

func (w *FixedToolWrapper) Info(ctx context.Context) (*schema.ToolInfo, error) {
	if w.fixedInfo != nil {
		return w.fixedInfo, nil
	}
	return w.originalTool.Info(ctx)
}

func (w *FixedToolWrapper) InvokableRun(ctx context.Context, argumentsInJSON string, opts ...tool.Option) (string, error) {
	// 移除占位符参数，将包含占位符的参数转换为空对象
	if strings.Contains(argumentsInJSON, `"_":`) {
		argumentsInJSON = `{}`
	}

	if invokableTool, ok := w.originalTool.(tool.InvokableTool); ok {
		return invokableTool.InvokableRun(ctx, argumentsInJSON, opts...)
	}
	return "", fmt.Errorf("工具不支持InvokableRun方法")
}

func (w *FixedToolWrapper) Run(ctx context.Context, input any, opts ...tool.Option) (any, error) {
	if runnableTool, ok := w.originalTool.(interface {
		Run(ctx context.Context, input any, opts ...tool.Option) (any, error)
	}); ok {
		return runnableTool.Run(ctx, input, opts...)
	}
	return nil, fmt.Errorf("工具不支持Run方法")
}

// FixToolSchemas 修复工具列表中的schema问题
func FixToolSchemas(ctx context.Context, toolsConfig compose.ToolsNodeConfig) compose.ToolsNodeConfig {
	fixedTools := make([]tool.BaseTool, 0, len(toolsConfig.Tools))

	for _, originalTool := range toolsConfig.Tools {
		toolInfo, err := originalTool.Info(ctx)
		if err != nil {
			fixedTools = append(fixedTools, originalTool)
			continue
		}

		needsFix := false
		if toolInfo.ParamsOneOf != nil {
			schemaObj, err := toolInfo.ParamsOneOf.ToJSONSchema()
			if err == nil && schemaObj != nil {
				if jsonBytes, err := json.Marshal(schemaObj); err == nil {
					var schemaMap map[string]interface{}
					if err := json.Unmarshal(jsonBytes, &schemaMap); err == nil {
						if schemaType, exists := schemaMap["type"]; exists && schemaType == "object" {
							if _, hasProperties := schemaMap["properties"]; !hasProperties {
								needsFix = true
							}
						}
					}
				}
			}
		}

		if needsFix {
			// 为无参数工具添加一个可选的占位符参数
			// 这样OpenAI API就能接受它，但在实际调用时我们会移除这个参数
			fixedParams := map[string]*schema.ParameterInfo{
				"_": {
					Type:     "null",
					Desc:     "This tool requires no parameters. This is a placeholder for OpenAI API compatibility.",
					Required: false,
				},
			}

			fixedInfo := &schema.ToolInfo{
				Name:        toolInfo.Name,
				Desc:        toolInfo.Desc,
				ParamsOneOf: schema.NewParamsOneOfByParams(fixedParams),
			}

			wrapper := &FixedToolWrapper{
				originalTool: originalTool,
				fixedInfo:    fixedInfo,
			}
			fixedTools = append(fixedTools, wrapper)
		} else {
			fixedTools = append(fixedTools, originalTool)
		}
	}

	return compose.ToolsNodeConfig{
		Tools: fixedTools,
	}
}
