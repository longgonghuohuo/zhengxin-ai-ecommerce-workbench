package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type ProjectRouter struct{}

var Project = new(ProjectRouter)

// Init 初始化项目路由
func (r *ProjectRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	manageRouter := private.Group("").Use(middleware.OperationRecord())
	{
		manageRouter.POST("createProject", api.Api.Project.CreateProject)
		manageRouter.PUT("updateProject", api.Api.Project.UpdateProject)
		manageRouter.DELETE("deleteProject", api.Api.Project.DeleteProject)
		manageRouter.POST("createProjectMemory", api.Api.Project.CreateProjectMemory)
		manageRouter.PUT("updateProjectMemory", api.Api.Project.UpdateProjectMemory)
		manageRouter.POST("rewriteProjectMemory", orgMiddleware.RequirePositiveAIBalance(), api.Api.Project.RewriteProjectMemory)
		manageRouter.DELETE("deleteProjectMemory", api.Api.Project.DeleteProjectMemory)
	}

	queryRouter := private.Group("")
	{
		queryRouter.GET("getProjectById", api.Api.Project.GetProjectById)
		queryRouter.GET("getProjectList", api.Api.Project.GetProjectList)
		queryRouter.GET("getProjectMemoryList", api.Api.Project.GetProjectMemoryList)
		queryRouter.GET("getProjectSessionList", api.Api.Project.GetProjectSessionList)
	}
}
