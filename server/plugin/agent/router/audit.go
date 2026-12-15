package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
)

type AuditRouter struct{}

func (r *AuditRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	auditRouter := private.Group("audit").Use(middleware.OperationRecord())
	{
		auditAPI := api.Api.Audit
		auditRouter.GET("getSessionAuditList", auditAPI.GetSessionAuditList)
		auditRouter.GET("getSessionAuditDetail", auditAPI.GetSessionAuditDetail)
		auditRouter.POST("createSessionShare", auditAPI.CreateSessionShare)
		auditRouter.GET("getSessionShareList", auditAPI.GetSessionShareList)
		auditRouter.GET("getMySessionShareList", auditAPI.GetMySessionShareList)
		auditRouter.GET("getAgentSessionShareList", auditAPI.GetAgentSessionShareList)
		auditRouter.POST("revokeSessionShare", auditAPI.RevokeSessionShare)
		auditRouter.POST("revokeMySessionShare", auditAPI.RevokeMySessionShare)
		auditRouter.POST("revokeAgentSessionShare", auditAPI.RevokeAgentSessionShare)
	}
}
