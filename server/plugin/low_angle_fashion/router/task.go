package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type LowAngleRouter struct{}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	c.Next()
}

func (r *LowAngleRouter) Init(private *gin.RouterGroup) {
	read := private.Group("lowAngleFashion")
	read.GET("getConfig", lowAngleAPI.GetConfig)
	read.GET("getTaskDetail", lowAngleAPI.GetTaskDetail)
	read.GET("getTaskList", lowAngleAPI.GetTaskList)
	read.GET("getAsset", lowAngleAPI.GetAsset)
	write := private.Group("lowAngleFashion").Use(middleware.OperationRecord())
	write.POST("createTask", limitBody, lowAngleAPI.CreateTask)
	write.POST("publishShowcase", limitBody, lowAngleAPI.PublishShowcase)
	// OperationRecord 识别 multipart 后只记元数据，不记文件体。
	write.POST("uploadProducts", lowAngleAPI.UploadProducts)
}
