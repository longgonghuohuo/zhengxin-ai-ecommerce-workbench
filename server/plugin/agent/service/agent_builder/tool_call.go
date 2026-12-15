package agent_builder

// ToolCall 自定义结构体，对应schema.ToolCall
// 由于无法直接查看schema.ToolCall的定义，我们根据使用情况定义符合需求的结构
type ToolCall struct {
	ID        string `json:"id,omitempty"`        // 工具调用ID
	Type      string `json:"type,omitempty"`      // 工具类型
	Name      string `json:"name"`                // 工具名称
	Arguments string `json:"arguments,omitempty"` // 工具参数
	Output    string `json:"output,omitempty"`    // 工具输出
}

// CreateToolCall 创建一个工具调用记录
func CreateToolCall(id, typeName, name, arguments string) *ToolCall {
	return &ToolCall{
		ID:        id,
		Type:      typeName,
		Name:      name,
		Arguments: arguments,
	}
}

// SetOutput 设置工具调用的输出结果
func (tc *ToolCall) SetOutput(output string) {
	tc.Output = output
}
