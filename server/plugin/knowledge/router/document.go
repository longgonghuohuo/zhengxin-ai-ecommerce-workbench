package router

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/api"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"

	"github.com/gin-gonic/gin"
)

type DocumentRouter struct{}

func (d *DocumentRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	documentRouter := private.Group("document")
	{
		// 文档管理
		documentRouter.GET("getDocumentList", api.ApiGroupApp.DocumentApi.GetDocumentList)                                                // 获取文档列表
		documentRouter.GET("getDocumentDetail", api.ApiGroupApp.DocumentApi.GetDocumentDetail)                                            // 获取文档详情
		documentRouter.GET("getProcessStatus", api.ApiGroupApp.DocumentApi.GetProcessStatus)                                              // 获取文档处理状态
		documentRouter.POST("uploadDocument", orgMiddleware.RequirePositiveAIBalance(), api.ApiGroupApp.DocumentApi.UploadDocument)       // 上传文档
		documentRouter.POST("reprocessDocument", orgMiddleware.RequirePositiveAIBalance(), api.ApiGroupApp.DocumentApi.ReprocessDocument) // 重新处理文档
		documentRouter.DELETE("deleteDocumentByIds", api.ApiGroupApp.DocumentApi.DeleteDocumentByIds)                                     // 批量删除Document
		documentRouter.GET("getSplitterPresets", api.ApiGroupApp.DocumentApi.GetSplitterPresets)                                          // 获取切割器预设配置
	}
}
