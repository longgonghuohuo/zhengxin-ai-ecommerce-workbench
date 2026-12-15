package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/knowledge/api"
)

type QaRouter struct{}

func (r *QaRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	manageRouter := private.Group("qa").Use(middleware.OperationRecord())
	{
		manageRouter.POST("createQaItem", api.ApiGroupApp.QaApi.CreateQaItem)
		manageRouter.PUT("updateQaItem", api.ApiGroupApp.QaApi.UpdateQaItem)
		manageRouter.DELETE("deleteQaItem", api.ApiGroupApp.QaApi.DeleteQaItem)
		manageRouter.POST("importQaCsv", api.ApiGroupApp.QaApi.ImportQaCsv)
	}

	readRouter := private.Group("qa")
	{
		readRouter.GET("getQaItem", api.ApiGroupApp.QaApi.GetQaItem)
		readRouter.GET("getQaItemList", api.ApiGroupApp.QaApi.GetQaItemList)
		readRouter.GET("downloadQaTemplate", api.ApiGroupApp.QaApi.DownloadQaTemplate)
		readRouter.GET("exportQaCsv", api.ApiGroupApp.QaApi.ExportQaCsv)
	}
}
