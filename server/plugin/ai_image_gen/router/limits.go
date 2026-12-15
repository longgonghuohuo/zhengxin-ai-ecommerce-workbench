package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const maxJSONRequestBytes int64 = 16 << 20

// limitRequestBody 必须排在 OperationRecord 前，避免审计中间件无上限读取大 JSON。
func limitRequestBody(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}
