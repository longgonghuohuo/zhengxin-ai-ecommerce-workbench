package router

import "github.com/gin-gonic/gin"

type DefaultRouter struct{}

func (r *DefaultRouter) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	group := private.Group("MM/default")
	{
		group.POST("set", apiDefault.SetDefault)     // 设置默认模型
		group.GET("list", apiDefault.GetDefaults)    // 获取所有默认配置
	}
}
