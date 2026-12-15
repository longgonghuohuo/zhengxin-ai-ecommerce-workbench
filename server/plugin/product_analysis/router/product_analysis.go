package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	productService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/product_analysis/service"
)

type ProductAnalysisRouter struct{}

func (r *ProductAnalysisRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("productAnalysis")
	{
		read.GET("getConfig", productAnalysisAPI.GetConfig)
		read.GET("getKnowledgeBaseOptions", productAnalysisAPI.GetKnowledgeBaseOptions)
		read.GET("downloadUsageGuide", productAnalysisAPI.DownloadUsageGuide)
	}
	// 分析正文和结果包含客户资料，不进入通用 OperationRecord 的正文/响应持久化。
	// 请求体上限必须是第一个中间件，避免任何组件先完整读取正文。
	write := private.Group("productAnalysis").Use(limitRequestBody())
	{
		write.POST("analyze", productAnalysisAPI.Analyze)
		write.POST("analyzeNeigong", productAnalysisAPI.AnalyzeNeigong)
	}
}

func limitRequestBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, productService.MaxAnalyzeRequestBytes)
		c.Next()
	}
}
