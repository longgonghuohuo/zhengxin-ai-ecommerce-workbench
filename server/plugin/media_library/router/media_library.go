package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

// maxUploadBodyBytes 上传请求体上限:10 文件 × 单文件 10MB(前端约束)+ 表单余量。
// OperationRecord 会把非 GET 请求体整个读进内存,必须先限体积再进审计中间件。
const maxUploadBodyBytes = 10*10*1024*1024 + 4*1024*1024

type MediaLibraryRouter struct{}

func (r *MediaLibraryRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("mediaLibrary")
	{
		read.GET("getAssetList", mediaLibraryAPI.GetAssetList)
		// 预览也走 JWT+Casbin:前端用带 token 的 fetch 取 blob,不再用裸 img src
		read.GET("previewAsset", mediaLibraryAPI.PreviewAsset)
	}
	write := private.Group("mediaLibrary").Use(limitUploadBody()).Use(middleware.OperationRecord())
	{
		write.POST("uploadAssets", mediaLibraryAPI.UploadAssets)
	}
}

func limitUploadBody() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBodyBytes)
		c.Next()
	}
}
