package api

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	common "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/operations_analysis/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type ShareApi struct{}

// CreateProjectShare 创建整项目分享
// @Tags 运营分析小组
// @Summary 生成项目配置快照，可选择是否包含当前用户的聊天记录（默认包含）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateProjectShare true "项目"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/createProjectShare [post]
func (a *ShareApi) CreateProjectShare(c *gin.Context) {
	var req request.CreateProjectShare
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	can, err := teamService.CanConfigure(utils.GetUserAuthorityId(c))
	if err != nil || !can {
		if err == nil {
			err = errProjectSharePermission
		}
		logShareError(c, "检查项目分享权限失败", req.ProjectID, "", err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	item, err := shareService.CreateProjectShare(c.Request.Context(), utils.GetOrgId(c), utils.GetTenantId(c), utils.GetUserID(c), req)
	if err != nil {
		logShareError(c, "创建项目分享失败", req.ProjectID, "", err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(item, c)
}

// CreateConversationShare 创建单会话分享
// @Tags 运营分析小组
// @Summary 生成归属当前用户的单会话快照链接
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateConversationShare true "会话"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/createConversationShare [post]
func (a *ShareApi) CreateConversationShare(c *gin.Context) {
	var req request.CreateConversationShare
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	item, err := shareService.CreateConversationShare(c.Request.Context(), utils.GetOrgId(c), utils.GetTenantId(c), utils.GetUserID(c), req)
	if err != nil {
		logShareError(c, "创建会话分享失败", req.ProjectID, req.SessionID, err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(item, c)
}

// GetSharePreview 获取分享预览
// @Tags 运营分析小组
// @Summary 登录后根据 token 获取项目或会话快照
// @Security ApiKeyAuth
// @Produce application/json
// @Param token query string true "分享 token"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/getSharePreview [get]
func (a *ShareApi) GetSharePreview(c *gin.Context) {
	var req request.ShareTokenQuery
	if err := c.ShouldBindQuery(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	preview, err := shareService.GetSharePreview(c.Request.Context(), utils.GetUserID(c), req.Token)
	if err != nil {
		logShareError(c, "读取分享预览失败", 0, tokenHint(req.Token), err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(preview, c)
}

// ImportShare 继承分享快照
// @Tags 运营分析小组
// @Summary 幂等地导入为当前用户的新运营分析项目
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ImportShare true "分享 token"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/importShare [post]
func (a *ShareApi) ImportShare(c *gin.Context) {
	var req request.ImportShare
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	result, err := shareService.ImportShare(c.Request.Context(), utils.GetTenantId(c), utils.GetOrgId(c), utils.GetUserID(c), req.Token)
	if err != nil {
		logShareError(c, "继承分享快照失败", 0, tokenHint(req.Token), err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(result, c)
}

// RevokeShare 撤销分享
// @Tags 运营分析小组
// @Summary 撤销当前用户创建的分享链接
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.RevokeShare true "分享 ID"
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/revokeShare [post]
func (a *ShareApi) RevokeShare(c *gin.Context) {
	var req request.RevokeShare
	if err := c.ShouldBindJSON(&req); err != nil {
		common.FailWithMessage(err.Error(), c)
		return
	}
	if err := shareService.RevokeShare(c.Request.Context(), utils.GetTenantId(c), utils.GetUserID(c), req.ID); err != nil {
		logShareError(c, "撤销分享失败", req.ID, "", err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithMessage("分享已撤销", c)
}

// GetMyShareList 获取我的分享
// @Tags 运营分析小组
// @Summary 获取当前用户最近创建的分享链接
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} common.Response
// @Router /operationsAnalysis/getMyShareList [get]
func (a *ShareApi) GetMyShareList(c *gin.Context) {
	rows, err := shareService.GetMyShareList(c.Request.Context(), utils.GetTenantId(c), utils.GetUserID(c))
	if err != nil {
		logShareError(c, "读取我的分享失败", 0, "", err)
		common.FailWithMessage(err.Error(), c)
		return
	}
	common.OkWithData(rows, c)
}

var errProjectSharePermission = &sharePermissionError{}

type sharePermissionError struct{}

func (*sharePermissionError) Error() string { return "无权分享整个项目" }

func logShareError(c *gin.Context, action string, projectID uint, reference string, err error) {
	global.GVA_LOG.Warn(action, zap.Uint("projectOrShareID", projectID), zap.String("reference", reference), zap.Uint("orgID", utils.GetOrgId(c)), zap.Uint("userID", utils.GetUserID(c)), zap.Error(err))
}

func tokenHint(token string) string {
	trimmed := strings.TrimSpace(token)
	if len(trimmed) <= 8 {
		return trimmed
	}
	return trimmed[:8]
}
