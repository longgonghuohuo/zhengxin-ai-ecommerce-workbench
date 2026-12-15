package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type TeamRouter struct{}

func (r *TeamRouter) Init(private *gin.RouterGroup) {
	group := private.Group("operationsAnalysis")
	group.GET("getTeam", teamApi.GetTeam)
	group.GET("getProjectList", teamApi.GetProjectList)
	group.GET("getConversations", teamApi.GetConversations)
	group.GET("getMemberConfig", teamApi.GetMemberConfig)
	group.GET("getModelOptions", teamApi.GetModelOptions)
	group.GET("getSharePreview", shareApi.GetSharePreview)
	group.GET("getMyShareList", shareApi.GetMyShareList)
	writes := group.Group("").Use(middleware.OperationRecord())
	writes.POST("initializeTeam", teamApi.InitializeTeam)
	writes.PUT("updateMemberConfig", teamApi.UpdateMemberConfig)
	writes.POST("createProject", teamApi.CreateProject)
	writes.POST("copyProject", teamApi.CopyProject)
	writes.PUT("updateProject", teamApi.UpdateProject)
	writes.POST("createConversation", teamApi.CreateConversation)
	writes.POST("createMember", teamApi.CreateMember)
	writes.DELETE("deleteMember", teamApi.DeleteMember)
	writes.POST("createProjectShare", shareApi.CreateProjectShare)
	writes.POST("createConversationShare", shareApi.CreateConversationShare)
	writes.POST("importShare", shareApi.ImportShare)
	writes.POST("revokeShare", shareApi.RevokeShare)
}
