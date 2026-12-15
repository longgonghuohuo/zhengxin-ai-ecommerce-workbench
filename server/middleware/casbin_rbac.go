package middleware

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

// CasbinHandler 拦截器
func CasbinHandler() gin.HandlerFunc {
	return casbinHandler(http.StatusOK, enforceCasbin)
}

// CasbinHandlerWithStatus preserves the legacy business response body while
// allowing security-sensitive routes to expose a real HTTP authorization
// status. Existing callers keep the historical HTTP 200 contract.
func CasbinHandlerWithStatus(deniedStatus int) gin.HandlerFunc {
	if deniedStatus < http.StatusBadRequest {
		deniedStatus = http.StatusForbidden
	}
	return casbinHandler(deniedStatus, enforceCasbin)
}

type casbinEnforceFunc func(sub, obj, act string) (bool, error)

func enforceCasbin(sub, obj, act string) (bool, error) {
	e := utils.GetCasbin()
	if e == nil {
		return false, errors.New("casbin enforcer is unavailable")
	}
	return e.Enforce(sub, obj, act)
}

func casbinHandler(deniedStatus int, enforce casbinEnforceFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		waitUse, err := utils.GetClaims(c)
		if err != nil || waitUse == nil {
			writeCasbinFailure(c, deniedStatus, "权限不足")
			return
		}
		//获取请求的PATH
		path := c.Request.URL.Path
		obj := strings.TrimPrefix(path, global.GVA_CONFIG.System.RouterPrefix)
		// 获取请求方法
		act := c.Request.Method
		// 获取用户的角色
		sub := strconv.Itoa(int(waitUse.AuthorityId))
		success, err := enforce(sub, obj, act)
		if err != nil {
			global.GVA_LOG.Error("Casbin 权限检查失败")
			writeCasbinFailure(c, deniedStatus, "权限系统不可用")
			return
		}
		if !success {
			writeCasbinFailure(c, deniedStatus, "权限不足")
			return
		}
		c.Next()
	}
}

func writeCasbinFailure(c *gin.Context, status int, message string) {
	payload := response.Response{Code: response.ERROR, Data: gin.H{}, Msg: message}
	if status == http.StatusOK {
		c.JSON(http.StatusOK, payload)
		c.Abort()
		return
	}
	c.AbortWithStatusJSON(status, payload)
}
