package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

type CapabilityLibraryRouter struct{}

func (r *CapabilityLibraryRouter) Init(public, private *gin.RouterGroup) {
	_ = public
	read := private.Group("capabilityLibrary")
	{
		read.GET("findCapabilityAsset", apiCapabilityAsset.FindCapabilityAsset)
		read.GET("getCapabilityAssetList", apiCapabilityAsset.GetCapabilityAssetList)
		read.GET("getCapabilityFilters", apiCapabilityAsset.GetCapabilityFilters)
		read.GET("findClientPlan", apiClientPlan.FindClientPlan)
		read.GET("getClientPlanList", apiClientPlan.GetClientPlanList)
		read.GET("getCapabilityInstallCatalog", apiCapabilityInstall.GetCapabilityInstallCatalog) // 脱敏安装目录
		read.GET("getCapabilityInstallModules", apiCapabilityInstall.GetCapabilityInstallModules) // 货架模块筛选项
	}
	write := private.Group("capabilityLibrary").Use(middleware.OperationRecord())
	{
		write.POST("createCapabilityAsset", apiCapabilityAsset.CreateCapabilityAsset)
		write.PUT("updateCapabilityAsset", apiCapabilityAsset.UpdateCapabilityAsset)
		write.DELETE("deleteCapabilityAsset", apiCapabilityAsset.DeleteCapabilityAsset)
		write.POST("importCapabilityAssets", apiCapabilityAsset.ImportCapabilityAssets)
		write.POST("createClientPlan", apiClientPlan.CreateClientPlan)
		write.PUT("updateClientPlan", apiClientPlan.UpdateClientPlan)
		write.DELETE("deleteClientPlan", apiClientPlan.DeleteClientPlan)
		write.POST("installCapabilityAsset", apiCapabilityInstall.InstallCapabilityAsset) // 安装到当前组织
	}
}
