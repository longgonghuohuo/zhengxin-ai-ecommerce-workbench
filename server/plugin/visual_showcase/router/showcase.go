package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type ShowcaseRouter struct{}

func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	c.Next()
}

func (r *ShowcaseRouter) Init(private *gin.RouterGroup) {
	read := private.Group("visualShowcase")
	read.GET("getShowcaseList", showcaseAPI.GetShowcaseList)
	read.GET("getShowcaseAsset", showcaseAPI.GetShowcaseAsset)
	write := private.Group("visualShowcase").Use(middleware.OperationRecord())
	write.POST("createShowcase", limitBody, showcaseAPI.CreateShowcase)
	write.POST("updateShowcase", limitBody, showcaseAPI.UpdateShowcase)
	write.POST("deleteShowcase", limitBody, showcaseAPI.DeleteShowcase)
}
