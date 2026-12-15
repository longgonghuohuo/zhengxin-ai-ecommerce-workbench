package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type WorkspaceRouter struct{}

func (r *WorkspaceRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("enterpriseWorkspace")
	{
		read.GET("getWorkspaceToday", apiToday.GetWorkspaceToday)
		read.GET("getWorkspaceRoleTaskList", apiRoleTask.GetWorkspaceRoleTaskList)
	}
	write := private.Group("enterpriseWorkspace").Use(middleware.OperationRecord())
	{
		write.POST("createWorkspaceRoleTask", apiRoleTask.CreateWorkspaceRoleTask)
		write.PUT("updateWorkspaceRoleTask", apiRoleTask.UpdateWorkspaceRoleTask)
		write.DELETE("deleteWorkspaceRoleTask", apiRoleTask.DeleteWorkspaceRoleTask)
	}
}
