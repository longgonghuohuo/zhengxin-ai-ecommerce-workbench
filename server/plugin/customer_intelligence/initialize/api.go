package initialize

import (
	"context"

	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
)

func Api(_ context.Context) {
	utils.RegisterApis(
		model.SysApi{Path: "/customerIntelligence/getCustomerList", Description: "获取只读客户列表", ApiGroup: "客户情报台", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/createCustomer", Description: "新增客户", ApiGroup: "客户情报台-管理", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getCustomerDetail", Description: "获取客户详情与时间线", ApiGroup: "客户情报台", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/getCustomerManagement", Description: "获取客户服务期与负责人设置", ApiGroup: "客户情报台-管理", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/updateCustomerManagement", Description: "保存客户服务期与负责人", ApiGroup: "客户情报台-管理", Method: "PUT"},
		model.SysApi{Path: "/customerIntelligence/createCustomerManager", Description: "新增并分配客户经理", ApiGroup: "客户情报台-管理", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getCustomerEvidence", Description: "获取客户来源证据", ApiGroup: "客户情报台", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/reviewMeetingSummary", Description: "确认或驳回飞书会议摘要", ApiGroup: "客户情报台-会议摘要", Method: "PUT"},
		model.SysApi{Path: "/customerIntelligence/getSourceHealth", Description: "获取数据来源健康度", ApiGroup: "客户情报台", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/getCleaningSummary", Description: "获取清洗与待复核摘要", ApiGroup: "客户情报台", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/createCustomerSession", Description: "创建客户隔离临时会话", ApiGroup: "客户情报台-AI", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/askCustomerSession", Description: "检索客户隔离飞书上下文", ApiGroup: "客户情报台-AI", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getCustomerChatHistory", Description: "获取当前登录用户的客户对谈历史", ApiGroup: "客户情报台-AI", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/getCustomerSessionTranscript", Description: "获取当前登录用户的单次客户对谈", ApiGroup: "客户情报台-AI", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/getCustomerPromptSettings", Description: "获取当前登录用户的客户提示词", ApiGroup: "客户情报台-AI", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/updateCustomerPromptShortcut", Description: "修改当前登录用户的单客户提示词", ApiGroup: "客户情报台-AI", Method: "PUT"},
		model.SysApi{Path: "/customerIntelligence/getCustomerManagers", Description: "获取客户经理名录", ApiGroup: "客户情报台-管理", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/createManagerDirectory", Description: "新增客户经理", ApiGroup: "客户情报台-管理", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/deactivateCustomerManager", Description: "停用客户经理", ApiGroup: "客户情报台-管理", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getManagerPortfolio", Description: "获取经理客户组合", ApiGroup: "客户情报台-管理", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/assignCustomerManager", Description: "转移客户负责人", ApiGroup: "客户情报台-管理", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getPendingMeetingReviews", Description: "获取待匹配会议", ApiGroup: "客户情报台-匹配", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/resolvePendingMeeting", Description: "人工匹配会议客户", ApiGroup: "客户情报台-匹配", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/searchAllEvidence", Description: "跨客户检索飞书原文", ApiGroup: "客户情报台-检索", Method: "POST"},
		model.SysApi{Path: "/customerIntelligence/getWeeklyFollowUps", Description: "获取客户周跟进", ApiGroup: "客户情报台-跟进", Method: "GET"},
		model.SysApi{Path: "/customerIntelligence/updateWeeklyFollowUp", Description: "保存客户周跟进", ApiGroup: "客户情报台-跟进", Method: "PUT"},
		model.SysApi{Path: "/customerIntelligence/getCompanyWeeklyFollowUps", Description: "获取公司周跟进看板", ApiGroup: "客户情报台-跟进", Method: "GET"},
	)
}
