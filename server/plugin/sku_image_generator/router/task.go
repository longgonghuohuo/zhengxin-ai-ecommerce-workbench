package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type SKURouter struct{}

func (r *SKURouter) Init(private *gin.RouterGroup) {
	read := private.Group("skuImageGenerator")
	read.GET("getConfig", skuAPI.GetConfig)
	read.GET("getTaskDetail", skuAPI.GetTaskDetail)
	read.GET("getTaskList", skuAPI.GetTaskList)
	read.GET("getAsset", skuAPI.GetAsset)
	write := private.Group("skuImageGenerator").Use(middleware.OperationRecord())
	write.POST("createTask", func(c *gin.Context) { c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10); c.Next() }, skuAPI.CreateTask)
	// OperationRecord detects multipart and records metadata without file bodies.
	write.POST("uploadProducts", skuAPI.UploadProducts)
}
