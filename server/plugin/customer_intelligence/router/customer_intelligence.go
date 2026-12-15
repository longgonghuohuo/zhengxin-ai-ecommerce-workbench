package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type CustomerIntelligenceRouter struct{}

// Init 初始化客户情报台路由。所有接口都必须经过 JWT 与 Casbin。
func (r *CustomerIntelligenceRouter) Init(private *gin.RouterGroup) {
	group := private.Group("customerIntelligence")
	{
		group.GET("getCustomerList", apiCustomerIntel.GetCustomerList)
		group.GET("getCustomerDetail", apiCustomerIntel.GetCustomerDetail)
		group.GET("getCustomerManagement", apiCustomerIntel.GetCustomerManagement)
		group.GET("getCustomerEvidence", apiCustomerIntel.GetCustomerEvidence)
		group.GET("getSourceHealth", apiCustomerIntel.GetSourceHealth)
		group.GET("getCleaningSummary", apiCustomerIntel.GetCleaningSummary)
		group.GET("getCustomerManagers", apiCustomerIntel.GetCustomerManagers)
		group.GET("getManagerPortfolio", apiCustomerIntel.GetManagerPortfolio)
		group.GET("getPendingMeetingReviews", apiCustomerIntel.GetPendingMeetingReviews)
		group.GET("getWeeklyFollowUps", apiCustomerIntel.GetWeeklyFollowUps)
		group.GET("getCompanyWeeklyFollowUps", apiCustomerIntel.GetCompanyWeeklyFollowUps)
		group.GET("getCustomerChatHistory", apiCustomerIntel.GetCustomerChatHistory)
		group.GET("getCustomerSessionTranscript", apiCustomerIntel.GetCustomerSessionTranscript)
		group.GET("getCustomerPromptSettings", apiCustomerIntel.GetCustomerPromptSettings)
		group.POST("searchAllEvidence", apiCustomerIntel.SearchAllEvidence)

		// 会话仅写进程内存，不写客户正本，也不挂 OperationRecord，避免问题正文进入操作日志。
		group.POST("createCustomerSession", apiCustomerIntel.CreateCustomerSession)
		group.POST("askCustomerSession", apiCustomerIntel.AskCustomerSession)
	}

	// 写接口除插件自己的业务审计外，再接入女娲统一操作记录。
	write := private.Group("customerIntelligence").Use(middleware.OperationRecord())
	{
		write.POST("createCustomer", apiCustomerIntel.CreateCustomer)
		write.PUT("reviewMeetingSummary", apiCustomerIntel.ReviewMeetingSummary)
		write.PUT("updateCustomerManagement", apiCustomerIntel.UpdateCustomerManagement)
		write.POST("createCustomerManager", apiCustomerIntel.CreateCustomerManager)
		write.POST("createManagerDirectory", apiCustomerIntel.CreateManagerDirectory)
		write.POST("deactivateCustomerManager", apiCustomerIntel.DeactivateCustomerManager)
		write.POST("assignCustomerManager", apiCustomerIntel.AssignCustomerManager)
		write.POST("resolvePendingMeeting", apiCustomerIntel.ResolvePendingMeeting)
		write.PUT("updateWeeklyFollowUp", apiCustomerIntel.UpdateWeeklyFollowUp)
		write.PUT("updateCustomerPromptShortcut", apiCustomerIntel.UpdateCustomerPromptShortcut)
	}
}
