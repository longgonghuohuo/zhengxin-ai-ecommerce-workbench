package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type TeamApi struct{}

func fail(c *gin.Context, action string, err error) {
	global.GVA_LOG.Warn(action, zap.Uint("orgID", utils.GetOrgId(c)), zap.Uint("userID", utils.GetUserID(c)), zap.Error(err))
	common.FailWithMessage(err.Error(), c)
}

// GetTeam 获取当前组织分析小组
// @Tags 运营分析小组
// @Summary 获取项目组长、固定分析员与自定义组员及配置状态
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response{data=response.Team}
// @Param projectID query int true "项目ID"
// @Router /operationsAnalysis/getTeam [get]
func (a *TeamApi) GetTeam(c *gin.Context) {
	var req request.ProjectQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	members, err := teamService.GetTeam(c.Request.Context(), utils.GetOrgId(c), req.ProjectID)
	if err != nil {
		fail(c, "获取分析小组失败", err)
		return
	}
	can, err := teamService.CanConfigure(utils.GetUserAuthorityId(c))
	if err != nil {
		fail(c, "检查分析小组权限失败", err)
		return
	}
	common.OkWithData(response.Team{Members: members, CanConfigure: can}, c)
}

// InitializeTeam 初始化当前组织分析小组
// @Tags 运营分析小组
// @Summary 幂等创建五位空指令分析员
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} common.Response{data=response.Team}
// @Router /operationsAnalysis/initializeTeam [post]
func (a *TeamApi) InitializeTeam(c *gin.Context) {
	if err := teamService.Initialize(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c)); err != nil {
		fail(c, "初始化分析小组失败", err)
		return
	}
	a.GetTeam(c)
}

// GetMemberConfig 获取分析员指令
// @Tags 运营分析小组
// @Summary 获取当前组织分析员的指令和模型
// @Security ApiKeyAuth
// @Produce application/json
// @Param projectID query int true "项目ID"
// @Param memberKey query string true "leader/market/main_image/detail/sku/review"
// @Success 200 {object} common.Response{data=response.MemberConfig}
// @Router /operationsAnalysis/getMemberConfig [get]
func (a *TeamApi) GetMemberConfig(c *gin.Context) {
	var req request.MemberQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	cfg, err := teamService.GetConfig(c.Request.Context(), utils.GetOrgId(c), req.MemberKey, req.ProjectID)
	if err != nil {
		fail(c, "读取分析员配置失败", err)
		return
	}
	common.OkWithData(cfg, c)
}

// UpdateMemberConfig 保存分析员指令
// @Tags 运营分析小组
// @Summary 保存指令原文及站内模型，允许空指令草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateMemberConfig true "分析员配置"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/updateMemberConfig [put]
func (a *TeamApi) UpdateMemberConfig(c *gin.Context) {
	var req request.UpdateMemberConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := teamService.UpdateConfig(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req); err != nil {
		fail(c, "保存分析员配置失败", err)
		return
	}
	common.OkWithMessage("配置已保存", c)
}

// CreateMember 添加项目组员
// @Tags 运营分析小组
// @Summary 创建当前项目专属 AI 组员并加入组长专家列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateMember true "组员信息"
// @Success 200 {object} common.Response{data=response.Member}
// @Router /operationsAnalysis/createMember [post]
func (a *TeamApi) CreateMember(c *gin.Context) {
	var req request.CreateMember
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	member, err := teamService.CreateMember(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req)
	if err != nil {
		fail(c, "添加项目组员失败", err)
		return
	}
	common.OkWithData(member, c)
}

// DeleteMember 删除项目成员
// @Tags 运营分析小组
// @Summary 从当前项目和组长派发列表移除非组长成员，保留历史会话
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.DeleteMember true "项目与成员"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/deleteMember [delete]
func (a *TeamApi) DeleteMember(c *gin.Context) {
	var req request.DeleteMember
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := teamService.DeleteMember(c.Request.Context(), utils.GetOrgId(c), utils.GetUserID(c), req); err != nil {
		global.GVA_LOG.Warn("删除项目成员失败",
			zap.Uint("orgID", utils.GetOrgId(c)),
			zap.Uint("userID", utils.GetUserID(c)),
			zap.Uint("projectID", req.ProjectID),
			zap.String("memberKey", req.MemberKey),
			zap.Error(err),
		)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithMessage("成员已删除，历史对话已保留", c)
}

// GetModelOptions 获取站内模型选项
// @Tags 运营分析小组
// @Summary 返回启用的对话模型摘要，不含密钥
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response{data=[]response.ModelOption}
// @Router /operationsAnalysis/getModelOptions [get]
func (a *TeamApi) GetModelOptions(c *gin.Context) {
	options, err := teamService.GetModelOptions(c.Request.Context())
	if err != nil {
		fail(c, "获取模型选项失败", err)
		return
	}
	common.OkWithData(options, c)
}
