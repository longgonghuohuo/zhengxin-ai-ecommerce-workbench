package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

// maxJSONBody 普通 JSON 接口的请求体上限。
// 进料接口走 multipart 上传，不受这个限制，见 createIntake 的单独分组。
const maxJSONBody = 2 << 20

type PromoImageExperimentRouter struct{}

func (r *PromoImageExperimentRouter) Init(public, private *gin.RouterGroup) {
	_ = public

	read := private.Group("promoImageExperiment")
	{
		read.GET("findProduct", promoImageExperimentAPI.FindProduct)
		read.GET("getProductList", promoImageExperimentAPI.GetProductList)
		read.GET("findIntake", promoImageExperimentAPI.FindIntake)
		read.GET("getIntakeList", promoImageExperimentAPI.GetIntakeList)
		read.GET("findExperiment", promoImageExperimentAPI.FindExperiment)
		read.GET("getExperimentList", promoImageExperimentAPI.GetExperimentList)
		read.GET("getVariantList", promoImageExperimentAPI.GetVariantList)
		read.GET("getFissionTaskOptions", promoImageExperimentAPI.GetFissionTaskOptions)
		read.GET("getFissionPlanOptions", promoImageExperimentAPI.GetFissionPlanOptions)
	}

	write := private.Group("promoImageExperiment").Use(middleware.OperationRecord()).Use(limitJSONBody())
	{
		write.POST("createProduct", promoImageExperimentAPI.CreateProduct)
		write.POST("updateProduct", promoImageExperimentAPI.UpdateProduct)
		write.POST("confirmIntake", promoImageExperimentAPI.ConfirmIntake)
		write.POST("createExperiment", promoImageExperimentAPI.CreateExperiment)
		write.POST("updateExperiment", promoImageExperimentAPI.UpdateExperiment)
		write.DELETE("deleteExperiment", promoImageExperimentAPI.DeleteExperiment)
		write.POST("checkExperimentPower", promoImageExperimentAPI.CheckExperimentPower)
		write.POST("settleExperiment", promoImageExperimentAPI.SettleExperiment)
		write.POST("createVariant", promoImageExperimentAPI.CreateVariant)
		write.DELETE("deleteVariant", promoImageExperimentAPI.DeleteVariant)
		write.POST("fillVariantMetrics", promoImageExperimentAPI.FillVariantMetrics)
		write.POST("importFissionPlans", promoImageExperimentAPI.ImportFissionPlans)
	}

	// 带内嵌图片的工作簿使用独立的上传大小限制。
	upload := private.Group("promoImageExperiment").Use(middleware.OperationRecord())
	{
		upload.POST("createIntake", promoImageExperimentAPI.CreateIntake)
	}
}

func limitJSONBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxJSONBody)
		c.Next()
	}
}
