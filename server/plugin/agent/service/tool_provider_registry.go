package service

import (
	"context"
	"strings"

	"github.com/cloudwego/eino/components/tool"
)

// AgentToolProvider 为「绑定到某个固定 agent 的会话」按需构造一批业务工具。
//
// 用途：让业务插件给自己的固定 UUID 挂专属工具
// (配方召回 / 信息点 / 语气受众列表…)，而**无需 agent 插件反向 import 该业务插件**——
// 业务插件在自己的 initialize 里调用 RegisterAgentToolProvider 注册，chat.go 按 agentUUID
// 命中后调用。依赖方向保持 业务插件 → agent 单向(与 CLAUDE.md 分层约定一致)。
//
// 与 artifact 工具的「注入函数」范式同源：tools 包不 import 上层 service，行为由调用方注入。
type AgentToolProvider func(ctx context.Context, sessionID string, userID, orgID uint) []tool.BaseTool

// agentToolProviders agentUUID(小写) → 工具构造器。进程内注册表，init 期写入、运行期只读。
var agentToolProviders = map[string]AgentToolProvider{}

// RegisterAgentToolProvider 注册某固定 agent 的专属工具构造器。重复注册以最后一次为准。
// 由业务插件在 initialize 阶段调用(需保证 agent 插件先于调用方注册，plugin_biz 顺序)。
func RegisterAgentToolProvider(agentUUID string, provider AgentToolProvider) {
	if agentUUID == "" || provider == nil {
		return
	}
	agentToolProviders[strings.ToLower(strings.TrimSpace(agentUUID))] = provider
}

// AgentToolProviderFor 返回该 agentUUID 注册的工具构造器(无则 nil)。
func AgentToolProviderFor(agentUUID string) AgentToolProvider {
	return agentToolProviders[strings.ToLower(strings.TrimSpace(agentUUID))]
}
