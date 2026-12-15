package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type WhiteBgRouter struct{}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	c.Next()
}

func (r *WhiteBgRouter) Init(private *gin.RouterGroup) {
	read := private.Group("whiteBgRetouch")
	read.GET("getConfig", whiteBgAPI.GetConfig)
	read.GET("getTaskDetail", whiteBgAPI.GetTaskDetail)
	read.GET("getTaskList", whiteBgAPI.GetTaskList)
	read.GET("getAsset", whiteBgAPI.GetAsset)
	write := private.Group("whiteBgRetouch").Use(middleware.OperationRecord())
	write.POST("createTask", limitBody, whiteBgAPI.CreateTask)
	write.POST("publishShowcase", limitBody, whiteBgAPI.PublishShowcase)
	// OperationRecord 识别 multipart 后只记元数据，不记文件体。
	write.POST("uploadProducts", whiteBgAPI.UploadProducts)
}
