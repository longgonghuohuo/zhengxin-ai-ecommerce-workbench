package service

import (
	"strings"
	"sync"
)

// 内建 agent 注册表：登记「由某个工作台/画布固定绑定、不该出现在通用智能体列表里」的 agent UUID。
//
// 这些 agent 是页面的运行时载体(如通用助手兜底、AI 创作台、各业务插件的专属创作画布)，
// 用户不通过智能体列表挑选它们，列进去只会污染列表。业务插件在自己的 initialize 里登记自己的，
// agent 插件不需要知道有哪些业务插件——与工具/观察者一致的「谁用谁注册」方向。
var (
	builtinAgentMu    sync.RWMutex
	builtinAgentUUIDs = map[string]struct{}{}
)

// RegisterBuiltinAgentUUID 登记一个内建 agent UUID(列表默认不展示)。init 期调用，重复登记无副作用。
func RegisterBuiltinAgentUUID(agentUUID string) {
	u := strings.ToLower(strings.TrimSpace(agentUUID))
	if u == "" {
		return
	}
	builtinAgentMu.Lock()
	builtinAgentUUIDs[u] = struct{}{}
	builtinAgentMu.Unlock()
}

// BuiltinAgentUUIDs 返回全部已登记的内建 agent UUID(供列表查询排除)。
func BuiltinAgentUUIDs() []string {
	builtinAgentMu.RLock()
	defer builtinAgentMu.RUnlock()
	out := make([]string, 0, len(builtinAgentUUIDs))
	for u := range builtinAgentUUIDs {
		out = append(out, u)
	}
	return out
}

// init 登记 agent 插件自带的内建 agent(通用助手兜底 / AI 创作台)。
// 其它插件在各自 initialize 里登记自己的内建 agent。
func init() {
	RegisterBuiltinAgentUUID(DefaultAgentUUID)
	RegisterBuiltinAgentUUID(CreationAgentUUID)
}
