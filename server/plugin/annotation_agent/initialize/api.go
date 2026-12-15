package initialize

import (
	"context"

	systemModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

var annotationAgentAPIs = []systemModel.SysApi{
	{Path: "/annotationAgent/getEntryContext", Description: "获取批注式智能体对话入口", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getProfile", Description: "获取批注式智能体配置", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getWorkspaceAgents", Description: "获取工作台智能体列表", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getSourceAgents", Description: "获取脱敏来源智能体摘要", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getWorkspaceSessions", Description: "获取智能体二级会话列表", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getPublishedSession", Description: "读取内部公开会话", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/createProfile", Description: "创建批注式智能体", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/getMaintainers", Description: "获取提示词维护者", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/setMaintainers", Description: "设置提示词维护者", ApiGroup: "批注式智能体", Method: "PUT"},
	{Path: "/annotationAgent/setMemberAccess", Description: "设置员工使用权限", ApiGroup: "批注式智能体", Method: "PUT"},
	{Path: "/annotationAgent/getMemberAccess", Description: "获取员工使用范围", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getPromptVersions", Description: "获取提示词版本", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/createPromptDraft", Description: "创建提示词草稿", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/updatePromptDraft", Description: "更新提示词草稿", ApiGroup: "批注式智能体", Method: "PUT"},
	{Path: "/annotationAgent/startPromptGray", Description: "开始提示词灰度", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/publishPromptVersion", Description: "发布提示词版本", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/stopPromptGray", Description: "停止提示词灰度", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/rollbackPromptVersion", Description: "回滚提示词版本", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/retirePromptVersion", Description: "停用提示词版本", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/getSessionContext", Description: "获取会话批注上下文", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/updateSessionVisibility", Description: "更新本人会话可见范围", ApiGroup: "批注式智能体", Method: "PUT"},
	{Path: "/annotationAgent/createMessageAnnotation", Description: "提交消息批注", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/updateMessageAnnotation", Description: "更新本人批注", ApiGroup: "批注式智能体", Method: "PUT"},
	{Path: "/annotationAgent/deleteMessageAnnotation", Description: "删除本人批注", ApiGroup: "批注式智能体", Method: "DELETE"},
	{Path: "/annotationAgent/getOwnMessageAnnotations", Description: "获取本人批注", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getVersionFeedback", Description: "获取同提示词版本反馈", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/getAnnotationList", Description: "管理范围内查询批注", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/exportAnnotations", Description: "导出批注及对应对话", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/requestProfileDeletion", Description: "申请删除智能体", ApiGroup: "批注式智能体", Method: "POST"},
	{Path: "/annotationAgent/getDeletionRequests", Description: "获取删除审核列表", ApiGroup: "批注式智能体", Method: "GET"},
	{Path: "/annotationAgent/reviewProfileDeletion", Description: "审核删除智能体", ApiGroup: "批注式智能体", Method: "POST"},
}

func Api(_ context.Context) { utils.RegisterApis(annotationAgentAPIs...) }
