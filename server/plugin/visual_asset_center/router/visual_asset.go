package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

const maxImportBodyBytes = 6 * 1024 * 1024

type VisualAssetRouter struct{}

func (r *VisualAssetRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("visualAssetCenter")
	{
		read.GET("getProductList", visualAssetAPI.GetProductList)
		read.GET("getProductDetail", visualAssetAPI.GetProductDetail)
		read.GET("getAssetVersionList", visualAssetAPI.GetAssetVersionList)
		read.GET("getPublicationList", visualAssetAPI.GetPublicationList)
		read.GET("downloadMetricTemplate", visualAssetAPI.DownloadMetricTemplate)
		read.GET("getClosedLoop", visualAssetAPI.GetClosedLoop)
		read.GET("getDetailGenerationConfig", visualAssetAPI.GetDetailGenerationConfig)
		read.GET("getDetailGenerationList", visualAssetAPI.GetDetailGenerationList)
	}
	write := private.Group("visualAssetCenter").Use(middleware.OperationRecord())
	{
		write.POST("createProduct", visualAssetAPI.CreateProduct)
		write.PUT("updateProduct", visualAssetAPI.UpdateProduct)
		write.DELETE("deleteProduct", visualAssetAPI.DeleteProduct)
		write.POST("createSKU", visualAssetAPI.CreateSKU)
		write.PUT("updateSKU", visualAssetAPI.UpdateSKU)
		write.DELETE("deleteSKU", visualAssetAPI.DeleteSKU)
		write.POST("createSection", visualAssetAPI.CreateSection)
		write.PUT("updateSection", visualAssetAPI.UpdateSection)
		write.DELETE("deleteSection", visualAssetAPI.DeleteSection)
		write.POST("createAssetVersion", visualAssetAPI.CreateAssetVersion)
		write.POST("setAssetVersionStatus", visualAssetAPI.SetAssetVersionStatus)
		write.DELETE("deleteAssetVersion", visualAssetAPI.DeleteAssetVersion)
		write.POST("createPublication", visualAssetAPI.CreatePublication)
		write.DELETE("deletePublication", visualAssetAPI.DeletePublication)
		write.POST("createDetailGeneration", orgMiddleware.RequirePositiveAIBalance(), visualAssetAPI.CreateDetailGeneration)
		write.POST("retryDetailGeneration", orgMiddleware.RequirePositiveAIBalance(), visualAssetAPI.RetryDetailGeneration)
	}
	imports := private.Group("visualAssetCenter").Use(limitImportBody()).Use(middleware.OperationRecord())
	imports.POST("importMetrics", visualAssetAPI.ImportMetrics)
}

func limitImportBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBodyBytes)
		c.Next()
	}
}
