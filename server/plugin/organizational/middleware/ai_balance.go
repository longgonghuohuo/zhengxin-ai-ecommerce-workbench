package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// RequirePositiveAIBalance 阻止零余额组织进入需要外部 AI 成本的 handler。
func RequirePositiveAIBalance() gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID := utils.GetOrgId(c)
		_, err := orgService.RequirePositiveAIBalance(c.Request.Context(), orgID)
		if err == nil {
			c.Next()
			return
		}

		global.GVA_LOG.Warn("AI 调用前组织积分检查未通过",
			zap.Error(err), zap.Uint("orgID", orgID), zap.Uint("userID", utils.GetUserID(c)), zap.String("path", c.Request.URL.Path))
		status := http.StatusServiceUnavailable
		if errors.Is(err, orgService.ErrOrgPointsDepleted) {
			status = http.StatusPaymentRequired
		}
		c.AbortWithStatusJSON(status, commonResponse.Response{Code: commonResponse.ERROR, Data: nil, Msg: err.Error()})
	}
}
