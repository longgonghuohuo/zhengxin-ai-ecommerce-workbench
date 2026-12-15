package system

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AutoCodePluginApi struct{}

// Install
//	@Tags		AutoCodePlugin
//	@Summary	安装插件
//	@Security	ApiKeyAuth
//	@accept		multipart/form-data
//	@Produce	application/json
//	@Param		plug				formData	file																true	"this is a test file"
//	@Param		installMode			formData	string																false	"安装模式"
//	@Param		conflictStrategy	formData	string																false	"冲突处理策略"
//	@Param		autoActivate		formData	bool																false	"自动激活"
//	@Param		createBackup		formData	bool																false	"创建备份"
//	@Param		skipDependencyCheck	formData	bool																false	"跳过依赖检查"
//	@Param		force				formData	bool																false	"强制安装"
//	@Success	200					{object}	response.Response{data=request.PluginInstallResponse,msg=string}	"安装插件成功"
//	@Router		/autoCode/installPlugin [post]
func (a *AutoCodePluginApi) Install(c *gin.Context) {
	header, err := c.FormFile("plug")
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 解析安装选项
	installReq := request.PluginInstallRequest{
		InstallMode:            request.PluginInstallMode(c.DefaultPostForm("installMode", "install")),
		ConflictStrategy:       request.PluginConflictStrategy(c.DefaultPostForm("conflictStrategy", "ask")),
		AutoActivate:           c.DefaultPostForm("autoActivate", "true") == "true",
		CreateBackup:           c.DefaultPostForm("createBackup", "true") == "true",
		SkipDependencyCheck:    c.DefaultPostForm("skipDependencyCheck", "false") == "true",
		Force:                  c.DefaultPostForm("force", "false") == "true",
	}

	installResponse, err := autoCodePluginService.InstallWithOptions(header, installReq)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(installResponse, c)
}

// InstallFromURL
//	@Tags		AutoCodePlugin
//	@Summary	从URL安装插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.PluginInstallRequest										true	"插件安装请求"
//	@Success	200		{object}	response.Response{data=request.PluginInstallResponse,msg=string}	"安装插件成功"
//	@Router		/autoCode/installPluginFromURL [post]
func (a *AutoCodePluginApi) InstallFromURL(c *gin.Context) {
	var req request.PluginInstallRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if req.URL == "" {
		response.FailWithMessage("URL不能为空", c)
		return
	}

	installResponse, err := autoCodePluginService.InstallFromURL(req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(installResponse, c)
}

// GetInstalledPlugins
//	@Tags		AutoCodePlugin
//	@Summary	获取已安装插件列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=[]interface{},msg=string}	"获取已安装插件列表成功"
//	@Router		/plugin/installed [get]
func (a *AutoCodePluginApi) GetInstalledPlugins(c *gin.Context) {
	plugins, err := autoCodePluginService.GetInstalledPlugins()
	if err != nil {
		global.GVA_LOG.Error("获取已安装插件列表失败!", zap.Error(err))
		response.FailWithMessage("获取已安装插件列表失败"+err.Error(), c)
		return
	}
	response.OkWithData(plugins, c)
}

// GetPluginStats
//	@Tags		AutoCodePlugin
//	@Summary	获取插件统计信息
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=map[string]interface{},msg=string}	"获取插件统计信息成功"
//	@Router		/plugin/stats [get]
func (a *AutoCodePluginApi) GetPluginStats(c *gin.Context) {
	stats, err := autoCodePluginService.GetPluginStats()
	if err != nil {
		global.GVA_LOG.Error("获取插件统计信息失败!", zap.Error(err))
		response.FailWithMessage("获取插件统计信息失败"+err.Error(), c)
		return
	}
	response.OkWithData(stats, c)
}

// ActivatePlugin
//	@Tags		AutoCodePlugin
//	@Summary	激活插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.PluginAction										true	"插件操作请求"
//	@Success	200		{object}	response.Response{data=map[string]interface{},msg=string}	"激活插件成功"
//	@Router		/plugin/activate [post]
func (a *AutoCodePluginApi) ActivatePlugin(c *gin.Context) {
	var req request.PluginAction
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	
	err = autoCodePluginService.ActivatePlugin(req.PluginId)
	if err != nil {
		global.GVA_LOG.Error("激活插件失败!", zap.Error(err))
		response.FailWithMessage("激活插件失败"+err.Error(), c)
		return
	}
	response.OkWithMessage("插件激活成功", c)
}

// DeactivatePlugin
//	@Tags		AutoCodePlugin
//	@Summary	停用插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.PluginAction										true	"插件操作请求"
//	@Success	200		{object}	response.Response{data=map[string]interface{},msg=string}	"停用插件成功"
//	@Router		/plugin/deactivate [post]
func (a *AutoCodePluginApi) DeactivatePlugin(c *gin.Context) {
	var req request.PluginAction
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	
	err = autoCodePluginService.DeactivatePlugin(req.PluginId)
	if err != nil {
		global.GVA_LOG.Error("停用插件失败!", zap.Error(err))
		response.FailWithMessage("停用插件失败"+err.Error(), c)
		return
	}
	response.OkWithMessage("插件停用成功", c)
}

// UninstallPlugin
//	@Tags		AutoCodePlugin
//	@Summary	卸载插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.PluginAction										true	"插件操作请求"
//	@Success	200		{object}	response.Response{data=map[string]interface{},msg=string}	"卸载插件成功"
//	@Router		/plugin/uninstall [post]
func (a *AutoCodePluginApi) UninstallPlugin(c *gin.Context) {
	var req request.PluginAction
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	
	err = autoCodePluginService.UninstallPlugin(req.PluginId)
	if err != nil {
		global.GVA_LOG.Error("卸载插件失败!", zap.Error(err))
		response.FailWithMessage("卸载插件失败"+err.Error(), c)
		return
	}
	response.OkWithMessage("插件卸载成功", c)
}

// Packaged
//	@Tags		AutoCodePlugin
//	@Summary	打包插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		request.PluginPackageRequest										true	"插件打包请求"
//	@Success	200		{object}	response.Response{data=request.PluginPackageResponse,msg=string}	"打包插件成功"
//	@Router		/autoCode/pubPlug [post]
func (a *AutoCodePluginApi) Packaged(c *gin.Context) {
	var req request.PluginPackageRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	
	// 如果仍然支持旧的query参数方式（向后兼容）
	if req.PlugName == "" {
		plugName := c.Query("plugName")
		if plugName != "" {
			req.PlugName = plugName
			// 设置默认值
			req.Version = "1.0.0"
			req.License = "MIT"
			req.PackageSettings = request.PluginPackageSettings{
				PublicRelease: true,
				AllowComments: true,
			}
			req.BuildOptions = request.PluginBuildOptions{
				IncludeWeb:     true,
				IncludeServer:  true,
				WebFramework:   "react",
				ServerLanguage: "go",
				BuildMode:      "production",
				OutputFormat:   "zip",
			}
		}
	}
	
	if req.PlugName == "" {
		response.FailWithMessage("插件名称不能为空", c)
		return
	}
	
	packageResponse, err := autoCodePluginService.PackagePlugin(req)
	if err != nil {
		global.GVA_LOG.Error("打包失败!", zap.Error(err))
		response.FailWithMessage("打包失败: "+err.Error(), c)
		return
	}
	
	response.OkWithData(packageResponse, c)
}

// InitMenu
//	@Tags		AutoCodePlugin
//	@Summary	打包插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=map[string]interface{},msg=string}	"打包插件成功"
//	@Router		/autoCode/initMenu [post]
func (a *AutoCodePluginApi) InitMenu(c *gin.Context) {
	var menuInfo request.InitMenu
	err := c.ShouldBindJSON(&menuInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = autoCodePluginService.InitMenu(menuInfo)
	if err != nil {
		global.GVA_LOG.Error("创建初始化Menu失败!", zap.Error(err))
		response.FailWithMessage("创建初始化Menu失败"+err.Error(), c)
		return
	}
	response.OkWithMessage("文件变更成功", c)
}

// InitAPI
//	@Tags		AutoCodePlugin
//	@Summary	打包插件
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=map[string]interface{},msg=string}	"打包插件成功"
//	@Router		/autoCode/initAPI [post]
func (a *AutoCodePluginApi) InitAPI(c *gin.Context) {
	var apiInfo request.InitApi
	err := c.ShouldBindJSON(&apiInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = autoCodePluginService.InitAPI(apiInfo)
	if err != nil {
		global.GVA_LOG.Error("创建初始化API失败!", zap.Error(err))
		response.FailWithMessage("创建初始化API失败"+err.Error(), c)
		return
	}
	response.OkWithMessage("文件变更成功", c)
}
