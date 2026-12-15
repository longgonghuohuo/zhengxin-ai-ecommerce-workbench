package router

import (
	"github.com/gin-gonic/gin"
	orgMiddleware "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/middleware"
)

type OcrRouter struct{}

// Init 初始化图片识别(OCR)路由。
// 不挂 OperationRecord：识别请求体可能内嵌 MB 级 base64 图片，写操作日志会把表撑爆。
func (r *OcrRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	group := private.Group("MM/ocr")
	group.POST("recognizeImage", orgMiddleware.RequirePositiveAIBalance(), apiOcr.RecognizeImage) // 图片识别：转文本 / Markdown / 带坐标版面
}
