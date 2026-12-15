package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

var Project = new(projectApi)

type projectApi struct{}

// CreateProject 创建项目
// @Tags AgentProject
// @Summary 创建项目
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateProject true "创建项目"
// @Success 200 {object} response.Response{data=model.Project,msg=string} "创建成功"
// @Router /agent/createProject [post]
func (a *projectApi) CreateProject(c *gin.Context) {
	var info request.CreateProject
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	project, err := serviceProject.CreateProject(c, &info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithData(project, c)
}

// UpdateProject 更新项目
// @Tags AgentProject
// @Summary 更新项目
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateProject true "更新项目"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/updateProject [put]
func (a *projectApi) UpdateProject(c *gin.Context) {
	var info request.UpdateProject
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceProject.UpdateProject(c, info); err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteProject 删除项目
// @Tags AgentProject
// @Summary 删除项目
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GetUUID true "项目UUID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/deleteProject [delete]
func (a *projectApi) DeleteProject(c *gin.Context) {
	var req request.GetUUID
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceProject.DeleteProject(c, req.UUID); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// GetProjectById 根据UUID获取项目
// @Tags AgentProject
// @Summary 根据UUID获取项目
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param uuid query string true "项目UUID"
// @Success 200 {object} response.Response{data=model.Project,msg=string} "查询成功"
// @Router /agent/getProjectById [get]
func (a *projectApi) GetProjectById(c *gin.Context) {
	uuid := c.Query("uuid")
	if uuid == "" {
		response.FailWithMessage("查询失败:uuid不能为空", c)
		return
	}
	project, err := serviceProject.GetProjectByUUID(c, uuid)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(project, c)
}

// GetProjectList 分页获取项目列表
// @Tags AgentProject
// @Summary 分页获取项目列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.ProjectSearch true "分页获取项目列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /agent/getProjectList [get]
func (a *projectApi) GetProjectList(c *gin.Context) {
	var pageInfo request.ProjectSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceProject.GetProjectList(c, pageInfo)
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

// CreateProjectMemory 创建项目记忆
// @Tags AgentProject
// @Summary 创建项目记忆
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateProjectMemory true "创建项目记忆"
// @Success 200 {object} response.Response{data=model.ProjectMemory,msg=string} "创建成功"
// @Router /agent/createProjectMemory [post]
func (a *projectApi) CreateProjectMemory(c *gin.Context) {
	var info request.CreateProjectMemory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	memory, err := serviceProject.CreateProjectMemory(c, &info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithData(memory, c)
}

// UpdateProjectMemory 更新项目记忆
// @Tags AgentProject
// @Summary 更新项目记忆
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateProjectMemory true "更新项目记忆"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/updateProjectMemory [put]
func (a *projectApi) UpdateProjectMemory(c *gin.Context) {
	var info request.UpdateProjectMemory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceProject.UpdateProjectMemory(c, info); err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// DeleteProjectMemory 删除项目记忆
// @Tags AgentProject
// @Summary 删除项目记忆
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ProjectMemoryDelete true "项目记忆ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/deleteProjectMemory [delete]
func (a *projectApi) DeleteProjectMemory(c *gin.Context) {
	var req request.ProjectMemoryDelete
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceProject.DeleteProjectMemory(c, req.ID); err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// RewriteProjectMemory 用快速模型按指令改写/补充项目记忆
// @Tags AgentProject
// @Summary 按指令改写项目记忆
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.RewriteProjectMemory true "改写指令"
// @Success 200 {object} response.Response{data=object,msg=string} "改写成功"
// @Router /agent/rewriteProjectMemory [post]
func (a *projectApi) RewriteProjectMemory(c *gin.Context) {
	var info request.RewriteProjectMemory
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	memory, err := serviceProject.RewriteProjectMemory(c, info)
	if err != nil {
		global.GVA_LOG.Error("改写项目记忆失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(memory, c)
}

// GetProjectMemoryList 分页获取项目记忆列表
// @Tags AgentProject
// @Summary 分页获取项目记忆列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.ProjectMemorySearch true "分页获取项目记忆列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /agent/getProjectMemoryList [get]
func (a *projectApi) GetProjectMemoryList(c *gin.Context) {
	var pageInfo request.ProjectMemorySearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceProject.GetProjectMemoryList(c, pageInfo)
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

// GetProjectSessionList 分页获取项目下的会话列表
// @Tags AgentProject
// @Summary 分页获取项目下的会话列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.ProjectSessionSearch true "分页获取项目会话列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /agent/getProjectSessionList [get]
func (a *projectApi) GetProjectSessionList(c *gin.Context) {
	var pageInfo request.ProjectSessionSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := serviceProject.GetProjectSessionList(c, pageInfo)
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
