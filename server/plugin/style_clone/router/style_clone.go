package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type StyleCloneRouter struct{}

func (r *StyleCloneRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("styleClone")
	{
		read.GET("getStylePresetList", styleCloneAPI.GetStylePresetList)
		read.GET("getStyleTableList", styleCloneAPI.GetStyleTableList)
		read.GET("getStyleTable", styleCloneAPI.GetStyleTable)
		// 出图进度是轮询接口：放读组、不挂 OperationRecord，否则每次轮询都写一条操作日志
		read.POST("getTaskStatus", styleCloneAPI.GetTaskStatus)
	}
	write := private.Group("styleClone").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("analyzeReference", styleCloneAPI.AnalyzeReference)
		write.POST("analyzeProduct", styleCloneAPI.AnalyzeProduct)
		write.POST("createStyleTable", styleCloneAPI.CreateStyleTable)
		write.POST("batchGenerate", styleCloneAPI.BatchGenerate)
		write.DELETE("deleteStyleTable", styleCloneAPI.DeleteStyleTable)
	}
}

// limitJSONBody 拆解结果是 60 个维度的中文短句，比普通表单大得多，
// 但图片一律走 URL 不走 base64，所以 1MB 足够，同时挡住超大体积请求。
func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1024*1024)
		c.Next()
	}
}
