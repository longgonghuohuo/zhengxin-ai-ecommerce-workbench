package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type AnnotationAgentRouter struct{}

func (r *AnnotationAgentRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("annotationAgent")
	{
		read.GET("getEntryContext", annotationAgentAPI.GetEntryContext)
		read.GET("getProfile", annotationAgentAPI.GetProfile)
		read.GET("getWorkspaceAgents", annotationAgentAPI.ListWorkspaceAgents)
		read.GET("getSourceAgents", annotationAgentAPI.ListSourceAgents)
		read.GET("getWorkspaceSessions", annotationAgentAPI.ListWorkspaceSessions)
		read.GET("getPublishedSession", annotationAgentAPI.GetPublishedSession)
		read.GET("getMaintainers", annotationAgentAPI.ListMaintainers)
		read.GET("getMemberAccess", annotationAgentAPI.GetMemberAccess)
		read.GET("getPromptVersions", annotationAgentAPI.ListVersions)
		read.GET("getSessionContext", annotationAgentAPI.GetSessionContext)
		read.GET("getOwnMessageAnnotations", annotationAgentAPI.ListOwnAnnotations)
		read.GET("getVersionFeedback", annotationAgentAPI.ListVersionFeedback)
		read.GET("getAnnotationList", annotationAgentAPI.ListAdminAnnotations)
		read.GET("getDeletionRequests", annotationAgentAPI.ListDeletionRequests)
	}
	write := private.Group("annotationAgent").Use(limitJSONBody()).Use(middleware.OperationRecord())
	{
		write.POST("createProfile", annotationAgentAPI.CreateProfile)
		write.PUT("setMaintainers", annotationAgentAPI.SetMaintainers)
		write.PUT("setMemberAccess", annotationAgentAPI.SetMemberAccess)
		write.PUT("updateSessionVisibility", annotationAgentAPI.UpdateSessionVisibility)
		write.POST("startPromptGray", annotationAgentAPI.StartGray)
		write.POST("publishPromptVersion", annotationAgentAPI.Publish)
		write.POST("stopPromptGray", annotationAgentAPI.StopGray)
		write.POST("rollbackPromptVersion", annotationAgentAPI.Rollback)
		write.POST("retirePromptVersion", annotationAgentAPI.Retire)
		write.POST("requestProfileDeletion", annotationAgentAPI.RequestProfileDeletion)
		write.POST("reviewProfileDeletion", annotationAgentAPI.ReviewProfileDeletion)
	}
	// 批注正文及其对话快照只保存在批注业务表中，避免通用 OperationRecord
	// 再复制一份员工主动反馈；业务表本身保留创建、修改和软删除时间。
	annotationWrite := private.Group("annotationAgent").Use(limitJSONBody())
	{
		annotationWrite.POST("createMessageAnnotation", annotationAgentAPI.CreateAnnotation)
		annotationWrite.PUT("updateMessageAnnotation", annotationAgentAPI.UpdateAnnotation)
		annotationWrite.DELETE("deleteMessageAnnotation", annotationAgentAPI.DeleteAnnotation)
	}
	// 提示词正文不能进入通用 OperationRecord 的请求/响应快照；创建和修改
	// 已由 append-only VersionEvent 留下操作人、时间、版本与原因。
	promptWrite := private.Group("annotationAgent").Use(limitJSONBody())
	{
		promptWrite.POST("createPromptDraft", annotationAgentAPI.CreateDraft)
		promptWrite.PUT("updatePromptDraft", annotationAgentAPI.UpdateDraft)
	}
	// 文件响应不能进入通用 OperationRecord（该中间件会缓存响应正文）。
	// 导出成功后由 ExportService 写入不含正文的专用审计事件。
	exportWrite := private.Group("annotationAgent").Use(limitJSONBody())
	{
		exportWrite.POST("exportAnnotations", annotationAgentAPI.ExportAnnotations)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2*1024*1024)
		c.Next()
	}
}
