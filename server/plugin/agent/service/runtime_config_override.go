package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/agent_builder"
)

// RuntimeConfigOverrideInput is the identity and session context exposed to a runtime override provider.
type RuntimeConfigOverrideInput struct {
	Context   context.Context
	SessionID string
	AgentUUID string
	TenantID  uint
	UserID    uint
	OrgID     uint
	IsProject bool
}

// RuntimeConfigOverrideResult is returned after all registered providers have run.
type RuntimeConfigOverrideResult struct {
	Config             agent_builder.RuntimeConfig
	Matched            bool
	RedactSystemPrompt bool
}

// RuntimeConfigOverrideProvider may override one agent runtime configuration.
type RuntimeConfigOverrideProvider func(RuntimeConfigOverrideInput, agent_builder.RuntimeConfig) (RuntimeConfigOverrideResult, error)

type runtimeConfigOverrideEntry struct {
	name     string
	provider RuntimeConfigOverrideProvider
}

var runtimeConfigOverrides = struct {
	sync.RWMutex
	entries []runtimeConfigOverrideEntry
	names   map[string]struct{}
}{names: make(map[string]struct{})}

// RegisterRuntimeConfigOverride registers one named provider.
func RegisterRuntimeConfigOverride(name string, provider RuntimeConfigOverrideProvider) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("运行时配置覆盖器名称不能为空")
	}
	if provider == nil {
		return fmt.Errorf("运行时配置覆盖器 %s 不能为空", name)
	}

	runtimeConfigOverrides.Lock()
	defer runtimeConfigOverrides.Unlock()
	if _, exists := runtimeConfigOverrides.names[name]; exists {
		return fmt.Errorf("运行时配置覆盖器已注册: %s", name)
	}
	runtimeConfigOverrides.entries = append(runtimeConfigOverrides.entries, runtimeConfigOverrideEntry{name: name, provider: provider})
	runtimeConfigOverrides.names[name] = struct{}{}
	return nil
}

// ApplyRuntimeConfigOverrides applies registered providers in registration order.
func ApplyRuntimeConfigOverrides(input RuntimeConfigOverrideInput, config agent_builder.RuntimeConfig) (RuntimeConfigOverrideResult, error) {
	runtimeConfigOverrides.RLock()
	entries := append([]runtimeConfigOverrideEntry(nil), runtimeConfigOverrides.entries...)
	runtimeConfigOverrides.RUnlock()

	for _, entry := range entries {
		result, err := entry.provider(input, config)
		if err != nil {
			return RuntimeConfigOverrideResult{}, fmt.Errorf("运行时配置覆盖器 %s 执行失败: %w", entry.name, err)
		}
		if result.Matched {
			return result, nil
		}
	}
	return RuntimeConfigOverrideResult{Config: config}, nil
}

func resetRuntimeConfigOverridesForTest() {
	runtimeConfigOverrides.Lock()
	defer runtimeConfigOverrides.Unlock()
	runtimeConfigOverrides.entries = nil
	runtimeConfigOverrides.names = make(map[string]struct{})
}
