package initialize

import (
	"context"
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	agentPermission "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/permission"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

var enterpriseAgentExclusions = []string{
	"/agent/feishu/bot/",
	"/agent/wecom/bot/",
	"/agent/promptOptimize/createTemplate",
	"/agent/promptOptimize/updateTemplate",
	"/agent/promptOptimize/deleteTemplate",
	"/agent/category/assignAgentCategory",
	"/agent/category/createAgentCategory",
	"/agent/category/updateAgentCategory",
	"/agent/category/deleteAgentCategory",
	"/agent/category/reorderAgentCategories",
}

var agentCategoryManagerAPIPrefixes = []string{
	"/agent/category/",
}

var agentCategoryManagerAPIPaths = []string{
	"/agent/getAgentList",
	"/agent/getAgentCategoryGroups",
}

// Casbin grants all Agent APIs to platform operators and a filtered set to
// enterprise roles. Global bot credentials and template administration remain
// platform-only.
func Casbin(_ context.Context) {
	if err := utils.RegisterCasbinForAPIPrefixes("888", "/agent/", "/MCP/"); err != nil {
		global.GVA_LOG.Error("Agent Casbin 权限注册失败", zap.String("authorityID", "888"), zap.Error(err))
	}
	for _, authorityID := range []string{"8881", "9527"} {
		if err := utils.RegisterCasbinForAPIPrefixesExcept(
			authorityID,
			[]string{"/agent/", "/MCP/"},
			enterpriseAgentExclusions,
		); err != nil {
			global.GVA_LOG.Error("企业 Agent Casbin 权限注册失败", zap.String("authorityID", authorityID), zap.Error(err))
		}
	}
	for _, authorityID := range agentPermission.AgentCategoryManagerAuthorityIDs() {
		authorityKey := strconv.FormatUint(uint64(authorityID), 10)
		if err := utils.RegisterCasbinForAPIPrefixes(authorityKey, agentCategoryManagerAPIPrefixes...); err != nil {
			global.GVA_LOG.Error("Agent 分类管理 Casbin 权限注册失败", zap.String("authorityID", authorityKey), zap.Error(err))
		}
		if err := utils.RegisterCasbinForAPIPaths(authorityKey, agentCategoryManagerAPIPaths...); err != nil {
			global.GVA_LOG.Error("Agent 分类管理只读权限注册失败", zap.String("authorityID", authorityKey), zap.Error(err))
		}
	}
}
