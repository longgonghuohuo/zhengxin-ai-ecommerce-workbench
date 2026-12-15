package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// GetProjectList 获取分析项目
// @Tags 运营分析小组
// @Summary 获取当前组织分析项目列表
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/getProjectList [get]
func (a *TeamApi) GetProjectList(c *gin.Context) {
	projects, err := teamService.GetProjectList(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c))
	if err != nil {
		fail(c, "读取项目失败", err)
		return
	}
	can, err := teamService.CanConfigure(utils.GetUserAuthorityId(c))
	if err != nil {
		fail(c, "读取权限失败", err)
		return
	}
	common.OkWithData(gin.H{"projects": projects, "canConfigure": can}, c)
}

// CreateProject 新建分析项目
// @Tags 运营分析小组
// @Summary 创建项目、组长及所选分析员
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateProject true "项目"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/createProject [post]
func (a *TeamApi) CreateProject(c *gin.Context) {
	var req request.CreateProject
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	project, err := teamService.CreateProject(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req)
	if err != nil {
		fail(c, "创建项目失败", err)
		return
	}
	common.OkWithData(project, c)
}

// CopyProject 创建分析项目副本
// @Tags 运营分析小组
// @Summary 复制项目及全部成员配置，不复制聊天记录
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CopyProject true "项目副本"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/copyProject [post]
func (a *TeamApi) CopyProject(c *gin.Context) {
	var req request.CopyProject
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	project, err := teamService.CopyProject(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req)
	if err != nil {
		global.GVA_LOG.Warn("复制运营分析项目失败",
			zap.Uint("orgID", utils.GetOrgId(c)),
			zap.Uint("userID", utils.GetUserID(c)),
			zap.Uint("sourceProjectID", req.SourceProjectID),
			zap.Error(err),
		)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(project, c)
}

// UpdateProject 编辑或归档分析项目
// @Tags 运营分析小组
// @Summary 更新项目名称说明与归档状态
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateProject true "项目"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/updateProject [put]
func (a *TeamApi) UpdateProject(c *gin.Context) {
	var req request.UpdateProject
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := teamService.UpdateProject(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req); err != nil {
		fail(c, "更新项目失败", err)
		return
	}
	common.OkWithMessage("项目已更新", c)
}

// CreateConversation 创建项目会话
// @Tags 运营分析小组
// @Summary 根据成员身份创建组长或独立成员会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.MemberQuery true "项目和成员"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/createConversation [post]
func (a *TeamApi) CreateConversation(c *gin.Context) {
	var req request.MemberQuery
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	sid, err := teamService.CreateConversation(c.Request.Context(), utils.GetOrgId(c), utils.GetTenantId(c), utils.GetUserID(c), req)
	if err != nil {
		fail(c, "创建项目会话失败", err)
		return
	}
	common.OkWithData(gin.H{"sessionID": sid}, c)
}

// GetConversations 获取项目成员会话
// @Tags 运营分析小组
// @Summary 只读取当前用户在指定项目成员下的会话
// @Security ApiKeyAuth
// @Produce application/json
// @Param projectID query int true "项目ID"
// @Param memberKey query string true "leader/market/main_image/detail/sku/review"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/getConversations [get]
func (a *TeamApi) GetConversations(c *gin.Context) {
	var req request.MemberQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	rows, err := teamService.GetConversations(c.Request.Context(), utils.GetOrgId(c), utils.GetTenantId(c), utils.GetUserID(c), req)
	if err != nil {
		fail(c, "读取项目会话失败", err)
		return
	}
	common.OkWithData(rows, c)
}
