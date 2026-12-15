package agent_builder

import "strings"

// artifactEmittingTools 业务插件注册的「artifact 产出型工具」名集合。
//
// 背景：通用 artifact 工具由模型直接写内容；但业务插件的工具（如内容拆解类）是先跑一段重活，
// 再把结构化产物落成造物——它有自己的工具名，桥侧原先只认死名 "artifact"，导致这类工具产出的
// 造物收不到 "artifact" SSE 事件，右侧面板不会自动打开。
//
// 注册后，桥侧在工具结果阶段会按造物处理：发 "artifact" 事件 + 时间线内联一步 artifact，
// 同时【保留】普通 tool_start/tool_end——这类工具耗时长，工具卡片是必要的进度反馈。
// 工具结果 JSON 必须是 artifactToolOutput 形状（ApplyArtifactFromJSON 的返回即是），多余字段无害。
//
// 依赖方向：业务插件 → agent，与 RegisterAgentToolProvider 同源。init 期写入、运行期只读。
var artifactEmittingTools = map[string]struct{}{}

// RegisterArtifactEmittingTool 注册一个「工具结果为 artifact JSON」的工具名。
// 由业务插件在 initialize 阶段调用（需保证 agent 插件先于调用方，plugin_biz 顺序）。
func RegisterArtifactEmittingTool(toolName string) {
	name := strings.TrimSpace(toolName)
	if name == "" {
		return
	}
	artifactEmittingTools[name] = struct{}{}
}

// isArtifactEmittingTool 该工具名是否已注册为 artifact 产出型。
func isArtifactEmittingTool(toolName string) bool {
	_, ok := artifactEmittingTools[strings.TrimSpace(toolName)]
	return ok
}
