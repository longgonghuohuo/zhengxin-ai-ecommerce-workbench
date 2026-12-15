package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type artifactApi struct{}

// ListSessionArtifacts 列出会话下所有 artifact 的当前版本
// @Tags     Agent Artifact
// @Summary  列出会话 artifacts
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    sessionID query string true "会话ID"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/listBySession [get]
func (a *artifactApi) ListSessionArtifacts(c *gin.Context) {
	sessionID := c.Query("sessionID")
	if sessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}
	if err := service.AgentSession.ValidateSessionAccess(c, sessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	list, err := service.Artifact.ListSessionArtifacts(c, sessionID)
	if err != nil {
		global.GVA_LOG.Error("获取artifacts失败!", zap.Error(err))
		response.FailWithMessage("获取artifacts失败", c)
		return
	}
	response.OkWithData(list, c)
}

// GetArtifact 获取某 artifact 的当前版本
// @Tags     Agent Artifact
// @Summary  获取 artifact 当前版本
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    artifactID query string true "artifact业务标识"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/getArtifact [get]
func (a *artifactApi) GetArtifact(c *gin.Context) {
	artifactID := c.Query("artifactID")
	if artifactID == "" {
		response.FailWithMessage("artifactID不能为空", c)
		return
	}

	row, err := service.Artifact.GetArtifact(c, artifactID)
	if err != nil {
		global.GVA_LOG.Error("获取artifact失败!", zap.Error(err))
		response.FailWithMessage("获取artifact失败", c)
		return
	}
	// 鉴权：该 artifact 所属会话必须对当前用户可见。
	if row.SessionID != nil {
		if err := service.AgentSession.ValidateSessionAccess(c, row.SessionID.String(), ""); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}
	response.OkWithData(row, c)
}

// GetArtifactVersions 获取某 artifact 的全部版本(升序)
// @Tags     Agent Artifact
// @Summary  获取 artifact 版本列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    artifactID query string true "artifact业务标识"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/getArtifactVersions [get]
func (a *artifactApi) GetArtifactVersions(c *gin.Context) {
	artifactID := c.Query("artifactID")
	if artifactID == "" {
		response.FailWithMessage("artifactID不能为空", c)
		return
	}

	rows, err := service.Artifact.GetArtifactVersions(c, artifactID)
	if err != nil {
		global.GVA_LOG.Error("获取artifact版本失败!", zap.Error(err))
		response.FailWithMessage("获取artifact版本失败", c)
		return
	}
	// 鉴权：用任一版本所属会话校验可见性。
	if len(rows) > 0 && rows[0].SessionID != nil {
		if err := service.AgentSession.ValidateSessionAccess(c, rows[0].SessionID.String(), ""); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}
	response.OkWithData(rows, c)
}

// ListMineArtifacts 列出我的全部 artifacts(画廊)
// @Tags     Agent Artifact
// @Summary  我的 artifacts
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/listMine [get]
func (a *artifactApi) ListMineArtifacts(c *gin.Context) {
	userID := sys_utils.GetUserID(c)
	list, err := service.Artifact.ListMineArtifacts(c, userID, sys_utils.GetTenantId(c))
	if err != nil {
		global.GVA_LOG.Error("获取我的artifacts失败!", zap.Error(err))
		response.FailWithMessage("获取我的artifacts失败", c)
		return
	}
	response.OkWithData(list, c)
}

type artifactIDReq struct {
	ArtifactID string `json:"artifactID"`
}

type saveArtifactByUserReq struct {
	SessionID  string `json:"sessionID"`
	ArtifactID string `json:"artifactID"`
	Content    string `json:"content"`
}

// SaveArtifactByUser 用户手动编辑 artifact 内容(append user_edit 版本)
// @Tags     Agent Artifact
// @Summary  用户编辑 artifact
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body saveArtifactByUserReq true "会话/标识/内容"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/saveByUser [post]
func (a *artifactApi) SaveArtifactByUser(c *gin.Context) {
	var req saveArtifactByUserReq
	if err := c.ShouldBindJSON(&req); err != nil || req.SessionID == "" || req.ArtifactID == "" {
		response.FailWithMessage("sessionID / artifactID 不能为空", c)
		return
	}
	if err := service.AgentSession.ValidateSessionAccess(c, req.SessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	userID := sys_utils.GetUserID(c)
	row, err := service.Artifact.SaveArtifactByUser(c, req.SessionID, req.ArtifactID, req.Content, &userID)
	if err != nil {
		global.GVA_LOG.Error("用户编辑artifact失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}

// PublishArtifact 发布(分享)artifact
// @Tags     Agent Artifact
// @Summary  发布 artifact
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body artifactIDReq true "artifact业务标识"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/publish [post]
func (a *artifactApi) PublishArtifact(c *gin.Context) {
	var req artifactIDReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ArtifactID == "" {
		response.FailWithMessage("artifactID不能为空", c)
		return
	}
	token, err := service.Artifact.PublishArtifact(c, req.ArtifactID, sys_utils.GetUserID(c), sys_utils.GetTenantId(c))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"token": token, "published": true}, c)
}

// UnpublishArtifact 取消分享 artifact
// @Tags     Agent Artifact
// @Summary  取消分享 artifact
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body artifactIDReq true "artifact业务标识"
// @Success  200 {object} response.Response "成功"
// @Router   /agent/artifact/unpublish [post]
func (a *artifactApi) UnpublishArtifact(c *gin.Context) {
	var req artifactIDReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ArtifactID == "" {
		response.FailWithMessage("artifactID不能为空", c)
		return
	}
	if err := service.Artifact.UnpublishArtifact(c, req.ArtifactID, sys_utils.GetUserID(c), sys_utils.GetTenantId(c)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已取消分享", c)
}

type createAnnotationReq struct {
	SessionID     string `json:"sessionID"`
	ArtifactID    string `json:"artifactID"`
	AnchorVersion int    `json:"anchorVersion"`
	Quote         string `json:"quote"`
	Note          string `json:"note"`
}

// CreateArtifactAnnotation 新建 artifact 个人批注
// @Tags     Agent Artifact
// @Summary  新建批注
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body createAnnotationReq true "批注"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/createAnnotation [post]
func (a *artifactApi) CreateArtifactAnnotation(c *gin.Context) {
	var req createAnnotationReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ArtifactID == "" || req.SessionID == "" {
		response.FailWithMessage("sessionID / artifactID 不能为空", c)
		return
	}
	if err := service.AgentSession.ValidateSessionAccess(c, req.SessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	uid := sys_utils.GetUserID(c)
	row, err := service.Artifact.CreateAnnotation(c, &uid, service.CreateAnnotationInput{
		SessionID:     req.SessionID,
		ArtifactID:    req.ArtifactID,
		AnchorVersion: req.AnchorVersion,
		Quote:         req.Quote,
		Note:          req.Note,
	})
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}

// ListArtifactAnnotations 列出某 artifact 的全部批注
// @Tags     Agent Artifact
// @Summary  批注列表
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    artifactID query string true "artifact业务标识"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/listAnnotations [get]
func (a *artifactApi) ListArtifactAnnotations(c *gin.Context) {
	artifactID := c.Query("artifactID")
	if artifactID == "" {
		response.FailWithMessage("artifactID不能为空", c)
		return
	}
	// 鉴权：该 artifact 所属会话必须对当前用户可见。
	row, err := service.Artifact.GetArtifact(c, artifactID)
	if err != nil {
		response.FailWithMessage("获取artifact失败", c)
		return
	}
	if row.SessionID != nil {
		if err := service.AgentSession.ValidateSessionAccess(c, row.SessionID.String(), ""); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}
	list, err := service.Artifact.ListAnnotations(c, artifactID)
	if err != nil {
		global.GVA_LOG.Error("获取批注失败!", zap.Error(err))
		response.FailWithMessage("获取批注失败", c)
		return
	}
	response.OkWithData(list, c)
}

type updateAnnotationReq struct {
	ID     string  `json:"id"`
	Note   *string `json:"note"`
	Status *string `json:"status"`
}

// UpdateArtifactAnnotation 更新批注(内容/状态)
// @Tags     Agent Artifact
// @Summary  更新批注
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body updateAnnotationReq true "批注更新"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/updateAnnotation [post]
func (a *artifactApi) UpdateArtifactAnnotation(c *gin.Context) {
	var req updateAnnotationReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == "" {
		response.FailWithMessage("id不能为空", c)
		return
	}
	if err := a.validateAnnotationAccess(c, req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	row, err := service.Artifact.UpdateAnnotation(c, req.ID, req.Note, req.Status)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}

// DeleteArtifactAnnotation 删除批注
// @Tags     Agent Artifact
// @Summary  删除批注
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body artifactIDReq true "id(复用ArtifactID字段传批注ID)"
// @Success  200 {object} response.Response "成功"
// @Router   /agent/artifact/deleteAnnotation [post]
func (a *artifactApi) DeleteArtifactAnnotation(c *gin.Context) {
	var req struct {
		ID string `json:"id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.ID == "" {
		response.FailWithMessage("id不能为空", c)
		return
	}
	if err := a.validateAnnotationAccess(c, req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.Artifact.DeleteAnnotation(c, req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

// validateAnnotationAccess 取批注 → 用其所属会话校验当前用户可见。
func (a *artifactApi) validateAnnotationAccess(c *gin.Context, id string) error {
	ann, err := service.Artifact.GetAnnotation(c, id)
	if err != nil {
		return err
	}
	if ann.SessionID != nil {
		return service.AgentSession.ValidateSessionAccess(c, ann.SessionID.String(), "")
	}
	return nil
}

// GetPublicArtifact 公开访问已分享的 artifact(免登录)
// @Tags     Agent Artifact
// @Summary  公开获取已分享 artifact
// @Produce  application/json
// @Param    token query string true "公开令牌"
// @Success  200 {object} response.Response{data=object} "成功"
// @Router   /agent/artifact/getPublicArtifact [get]
func (a *artifactApi) GetPublicArtifact(c *gin.Context) {
	token := c.Query("token")
	row, err := service.Artifact.GetPublicArtifact(c, token)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}
