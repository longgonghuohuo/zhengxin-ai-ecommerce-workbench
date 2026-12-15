package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/sse/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

var (
	Api        = new(api)
	sseService = service.Service.SSEService
	sseMessage = service.Service.SSEMessage
	// serviceMessage = service.Service.Message
)

type api struct {
	SSEService Ss
	SSEMessage SSEMsg
	// Message    msg
}

const sseAdminAuthorityID uint = 888

func requireSSEUser(c *gin.Context) (uint, bool) {
	userID := utils.GetUserID(c)
	if userID == 0 {
		response.NoAuth("未登录或非法访问", c)
		return 0, false
	}
	return userID, true
}

func requireSSEAdmin(c *gin.Context) bool {
	if _, ok := requireSSEUser(c); !ok {
		return false
	}
	if utils.GetUserAuthorityId(c) != sseAdminAuthorityID {
		response.FailWithMessage("无权执行该操作", c)
		return false
	}
	return true
}

func isSSEAdmin(c *gin.Context) bool {
	return utils.GetUserAuthorityId(c) == sseAdminAuthorityID
}
