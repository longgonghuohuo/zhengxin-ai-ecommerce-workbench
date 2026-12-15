package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/mcp/model/request"
	"go.uber.org/zap"
)

var McpServer = new(MCP)

type MCP struct{}

// CreateMcpServer 创建服务配置
// @Tags McpServer
// @Summary 创建服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateMcpServerRequest true "创建服务配置"
// @Success 200 {object} response.Response{msg=string} "创建成功"
// @Router /MCP/createMcpServer [post]
func (a *MCP) CreateMcpServer(c *gin.Context) {

	var req request.CreateMcpServerRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceMcpServer.CreateMcpServer(c, &req)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("创建成功", c)
}

// DeleteMcpServer 删除服务配置
// @Tags McpServer
// @Summary 删除服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param ID query string true "服务配置ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /MCP/deleteMcpServer [delete]
func (a *MCP) DeleteMcpServer(c *gin.Context) {

	ID := c.Query("ID")
	err := serviceMcpServer.DeleteMcpServer(c, ID)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// DeleteMcpServerByIds 批量删除服务配置
// @Tags McpServer
// @Summary 批量删除服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param IDs[] query []string true "服务配置ID数组" collectionFormat(multi)
// @Success 200 {object} response.Response{msg=string} "批量删除成功"
// @Router /MCP/deleteMcpServerByIds [delete]
func (a *MCP) DeleteMcpServerByIds(c *gin.Context) {
	IDs := c.QueryArray("IDs[]")
	err := serviceMcpServer.DeleteMcpServerByIds(c, IDs)
	if err != nil {
		global.GVA_LOG.Error("批量删除失败!", zap.Error(err))
		response.FailWithMessage("批量删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("批量删除成功", c)
}

// UpdateMcpServer 更新服务配置
// @Tags McpServer
// @Summary 更新服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateMcpServerRequest true "更新服务配置"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /MCP/updateMcpServer [put]
func (a *MCP) UpdateMcpServer(c *gin.Context) {
	var req request.UpdateMcpServerRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceMcpServer.UpdateMcpServer(c, req)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// GetMcpServer 用id查询服务配置
// @Tags McpServer
// @Summary 用id查询服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param ID query string true "服务配置ID"
// @Success 200 {object} response.Response{data=model.McpServer,msg=string} "查询成功"
// @Router /MCP/getMcpServer [get]
func (a *MCP) GetMcpServer(c *gin.Context) {

	ID := c.Query("ID")
	reMCP, err := serviceMcpServer.GetMcpServer(c, ID)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(reMCP, c)
}

// GetMcpServerList 分页获取服务配置列表
// @Tags McpServer
// @Summary 分页获取服务配置列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.McpServerSearch true "分页获取服务配置列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /MCP/getMcpServerList [get]
func (a *MCP) GetMcpServerList(c *gin.Context) {
	var pageInfo request.McpServerSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceMcpServer.GetMcpServerInfoList(c, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

// RefreshMcpServer 刷新服务配置
// @Tags McpServer
// @Summary 刷新服务配置
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param ID query string true "服务配置ID"
// @Success 200 {object} response.Response{msg=string} "刷新成功"
// @Router /MCP/refreshMcpServer [post]
func (a *MCP) RefreshMcpServer(c *gin.Context) {
	ID := c.Query("ID")
	err := serviceMcpServer.RefreshMcpServer(c, ID)
	if err != nil {
		global.GVA_LOG.Error("刷新失败!", zap.Error(err))
		response.FailWithMessage("刷新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("刷新成功", c)
}

// GetAllMCPType 获取所有mcp类型
// @Tags McpServer
// @Summary 获取所有mcp类型
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=[]string,msg=string} "获取成功"
// @Router /MCP/getAllMCPType [get]
func (a *MCP) GetAllMCPType(c *gin.Context) {
	toolTypes, err := serviceMcpServer.GetAllMCPType(c)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithData(toolTypes, c)
}
