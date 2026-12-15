package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	sysUtils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

func requirePlatformAdmin(c *gin.Context) bool {
	if sysUtils.GetUserAuthorityId(c) == 888 {
		return true
	}
	response.FailWithMessage("仅平台超级管理员可执行此操作", c)
	return false
}
