package api

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	agentRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	annotationRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/request"
	annotationResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/model/response"
	annotationService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/annotation_agent/service"
	orgService "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type AnnotationAgentAPI struct{}

func requestScope(c *gin.Context) annotationService.RequestScope {
	authorityID := utils.GetUserAuthorityId(c)
	accessibleOrgIDs, ok := orgService.Service.Organizational.GetAccessibleOrgIDs(c)
	if ok && len(accessibleOrgIDs) == 0 {
		// ALL is represented by nil in the organizational permission cache. The
		// annotation plugin intentionally narrows it back to the current company.
		accessibleOrgIDs = orgService.Service.Organizational.GetOrgCompanyScopeIDs(c)
	}
	if !ok {
		accessibleOrgIDs = nil
	}
	return annotationService.RequestScope{
		TenantID: utils.GetTenantId(c), UserID: utils.GetUserID(c), OrgID: utils.GetOrgId(c), AuthorityID: authorityID,
		IsSuperAdmin: authorityID == 888, CanManageProfile: authorityID == 888 || authorityID == 8881,
		CanManageAnnotations: orgService.Service.Organizational.CanAuditConversations(c), AccessibleOrgIDs: accessibleOrgIDs,
	}
}

// GetProfile 获取批注式智能体配置
// @Tags 批注式智能体
// @Summary 获取不含提示词正文的托管配置
// @Security ApiKeyAuth
// @Produce application/json
// @Param profileID query int true "批注式智能体ID"
// @Success 200 {object} response.Response "配置"
// @Router /annotationAgent/getProfile [get]
func (a *AnnotationAgentAPI) GetProfile(c *gin.Context) {
	profileID, err := strconv.ParseUint(c.Query("profileID"), 10, 64)
	if err != nil || profileID == 0 {
		commonResponse.FailWithMessage("profileID非法", c)
		return
	}
	result, err := serviceGroup.Profile.GetSummary(c.Request.Context(), requestScope(c), uint(profileID))
	if err != nil {
		if errors.Is(err, annotationService.ErrProfileNotFound) {
			commonResponse.OkWithData(nil, c)
			return
		}
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// GetEntryContext 获取批注式智能体对话入口
// @Tags 批注式智能体
// @Summary 获取不含提示词和来源信息的对话入口权限
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response "入口上下文"
// @Router /annotationAgent/getEntryContext [get]
func (a *AnnotationAgentAPI) GetEntryContext(c *gin.Context) {
	result, err := serviceGroup.Profile.GetEntryContext(c.Request.Context(), requestScope(c))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// CreateProfile 创建批注式智能体
// @Tags 批注式智能体
// @Summary 从可访问来源智能体创建独立托管副本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateProfileRequest true "来源智能体"
// @Success 200 {object} response.Response "创建结果"
// @Router /annotationAgent/createProfile [post]
func (a *AnnotationAgentAPI) CreateProfile(c *gin.Context) {
	var req annotationRequest.CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	source, err := sourceAgentStore.GetAgent(c, req.SourceAgentUUID)
	if err != nil {
		commonResponse.FailWithMessage("来源智能体不可访问: "+err.Error(), c)
		return
	}
	profile, version, err := serviceGroup.Profile.CreateProfile(c.Request.Context(), annotationService.CreateProfileInput{
		Scope: requestScope(c), Source: &source, Name: req.Name, Description: req.Description,
		PromptContent: req.PromptContent, VisibilityScope: req.VisibilityScope, OrgNodeID: req.OrgNodeID, UserIDs: req.UserIDs,
	})
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(gin.H{
		"profileID":        profile.ID,
		"managedAgentUUID": profile.ManagedAgentUUID,
		"versionID":        version.ID,
		"versionNo":        version.VersionNo,
	}, "批注式智能体已创建", c)
}

// ListMaintainers 获取提示词维护者
// @Tags 批注式智能体
// @Summary 获取当前企业的提示词维护者
// @Security ApiKeyAuth
// @Produce application/json
// @Param profileID query int true "批注式智能体ID"
// @Success 200 {object} response.Response "维护者列表"
// @Router /annotationAgent/getMaintainers [get]
func (a *AnnotationAgentAPI) ListMaintainers(c *gin.Context) {
	profileID, err := strconv.ParseUint(c.Query("profileID"), 10, 64)
	if err != nil || profileID == 0 {
		commonResponse.FailWithMessage("profileID非法", c)
		return
	}
	items, err := serviceGroup.Profile.ListMaintainers(c.Request.Context(), requestScope(c), uint(profileID))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(items, c)
}

// SetMaintainers 设置提示词维护者
// @Tags 批注式智能体
// @Summary 全量设置当前企业的提示词维护者
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SetMaintainersRequest true "维护者用户ID"
// @Success 200 {object} response.Response "设置成功"
// @Router /annotationAgent/setMaintainers [put]
func (a *AnnotationAgentAPI) SetMaintainers(c *gin.Context) {
	var req annotationRequest.SetMaintainersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.Profile.SetMaintainers(c.Request.Context(), requestScope(c), req.ProfileID, req.UserIDs); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("提示词维护者已更新", c)
}

// SetMemberAccess 设置员工使用权限
// @Tags 批注式智能体
// @Summary 原子完成组织获配和员工白名单收窄
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SetMemberAccessRequest true "组织和勾选员工"
// @Success 200 {object} response.Response "设置成功"
// @Router /annotationAgent/setMemberAccess [put]
func (a *AnnotationAgentAPI) SetMemberAccess(c *gin.Context) {
	var req annotationRequest.SetMemberAccessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.Access.SetMembers(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("员工使用权限已更新", c)
}

// GetMemberAccess 获取智能体可见范围
// @Tags 批注式智能体
// @Summary 获取全员或指定成员两态权限
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.ProfileAccessRequest true "智能体和组织"
// @Success 200 {object} response.Response "可见范围"
// @Router /annotationAgent/getMemberAccess [get]
func (a *AnnotationAgentAPI) GetMemberAccess(c *gin.Context) {
	var req annotationRequest.ProfileAccessRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	result, err := serviceGroup.Access.GetAccess(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// ListWorkspaceAgents 获取当前可用智能体
// @Tags 批注式智能体
// @Summary 获取工作台一级智能体列表
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response "智能体列表"
// @Router /annotationAgent/getWorkspaceAgents [get]
func (a *AnnotationAgentAPI) ListWorkspaceAgents(c *gin.Context) {
	items, err := serviceGroup.Workspace.ListAgents(c.Request.Context(), requestScope(c))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(items, c)
}

// ListSourceAgents 获取可复用的来源智能体摘要
// @Tags 批注式智能体
// @Summary 获取不含提示词和运行配置的可访问来源智能体
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response "来源智能体摘要"
// @Router /annotationAgent/getSourceAgents [get]
func (a *AnnotationAgentAPI) ListSourceAgents(c *gin.Context) {
	search := agentRequest.AgentSearch{WorkbenchOnly: true}
	search.Page = 1
	search.PageSize = 100
	agents, _, err := sourceAgentStore.GetAgentInfoList(c, search)
	if err != nil {
		commonResponse.FailWithMessage("读取可复用智能体失败: "+err.Error(), c)
		return
	}
	items := make([]annotationResponse.SourceAgentSummary, 0, len(agents))
	for _, agent := range agents {
		if agent.UUID == uuid.Nil || agent.LlmID == nil || *agent.LlmID == 0 {
			continue
		}
		items = append(items, annotationResponse.SourceAgentSummary{
			UUID: agent.UUID, Name: stringValue(agent.Name),
			Description: stringValue(agent.Description), Avatar: stringValue(agent.Avatar),
		})
	}
	commonResponse.OkWithData(items, c)
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ListWorkspaceSessions 获取本人对话
// @Tags 批注式智能体
// @Summary 获取工作台二级会话列表及提示词版本
// @Security ApiKeyAuth
// @Produce application/json
// @Param profileID query int true "批注式智能体ID"
// @Success 200 {object} response.Response "会话列表"
// @Router /annotationAgent/getWorkspaceSessions [get]
func (a *AnnotationAgentAPI) ListWorkspaceSessions(c *gin.Context) {
	profileID, err := strconv.ParseUint(c.Query("profileID"), 10, 64)
	if err != nil || profileID == 0 {
		commonResponse.FailWithMessage("profileID非法", c)
		return
	}
	items, err := serviceGroup.Workspace.ListSessions(c.Request.Context(), requestScope(c), uint(profileID))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(items, c)
}

// ListVersions 获取提示词版本
// @Tags 批注式智能体
// @Summary 维护者获取全部提示词版本
// @Security ApiKeyAuth
// @Produce application/json
// @Param profileID query int true "批注式智能体ID"
// @Success 200 {object} response.Response "版本列表"
// @Router /annotationAgent/getPromptVersions [get]
func (a *AnnotationAgentAPI) ListVersions(c *gin.Context) {
	profileID, err := strconv.ParseUint(c.Query("profileID"), 10, 64)
	if err != nil || profileID == 0 {
		commonResponse.FailWithMessage("profileID非法", c)
		return
	}
	items, err := serviceGroup.PromptVersion.ListVersions(c.Request.Context(), requestScope(c), uint(profileID))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(items, c)
}

// CreateDraft 创建提示词草稿
// @Tags 批注式智能体
// @Summary 人工创建下一提示词草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreatePromptDraftRequest true "草稿正文"
// @Success 200 {object} response.Response "草稿"
// @Router /annotationAgent/createPromptDraft [post]
func (a *AnnotationAgentAPI) CreateDraft(c *gin.Context) {
	var req annotationRequest.CreatePromptDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	item, err := serviceGroup.PromptVersion.CreateDraft(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(item, "草稿已创建", c)
}

// UpdateDraft 更新提示词草稿
// @Tags 批注式智能体
// @Summary 仅更新尚未灰度的草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdatePromptDraftRequest true "草稿正文"
// @Success 200 {object} response.Response "草稿"
// @Router /annotationAgent/updatePromptDraft [put]
func (a *AnnotationAgentAPI) UpdateDraft(c *gin.Context) {
	var req annotationRequest.UpdatePromptDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	item, err := serviceGroup.PromptVersion.UpdateDraft(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(item, "草稿已保存", c)
}

// StartGray 开始提示词灰度
// @Tags 批注式智能体
// @Summary 冻结草稿并为指定员工的新对话启用
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.StartPromptGrayRequest true "灰度版本及员工"
// @Success 200 {object} response.Response "开始成功"
// @Router /annotationAgent/startPromptGray [post]
func (a *AnnotationAgentAPI) StartGray(c *gin.Context) {
	var req annotationRequest.StartPromptGrayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.PromptVersion.StartGray(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("灰度已开始，新对话将按员工名单绑定版本", c)
}

// Publish 发布提示词版本
// @Tags 批注式智能体
// @Summary 将当前灰度版本发布为正式版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PromptVersionActionRequest true "版本动作"
// @Success 200 {object} response.Response "发布成功"
// @Router /annotationAgent/publishPromptVersion [post]
func (a *AnnotationAgentAPI) Publish(c *gin.Context) {
	a.versionAction(c, serviceGroup.PromptVersion.Publish, "版本已发布")
}

// StopGray 停止提示词灰度
// @Tags 批注式智能体
// @Summary 停止当前灰度且不改变旧会话绑定
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PromptVersionActionRequest true "版本动作"
// @Success 200 {object} response.Response "停止成功"
// @Router /annotationAgent/stopPromptGray [post]
func (a *AnnotationAgentAPI) StopGray(c *gin.Context) {
	a.versionAction(c, serviceGroup.PromptVersion.StopGray, "灰度已停止")
}

// Rollback 回滚提示词版本
// @Tags 批注式智能体
// @Summary 将历史停用版本恢复为正式版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PromptVersionActionRequest true "版本动作"
// @Success 200 {object} response.Response "回滚成功"
// @Router /annotationAgent/rollbackPromptVersion [post]
func (a *AnnotationAgentAPI) Rollback(c *gin.Context) {
	a.versionAction(c, serviceGroup.PromptVersion.Rollback, "已回滚正式版本")
}

// Retire 停用提示词版本
// @Tags 批注式智能体
// @Summary 停用非灰度提示词版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PromptVersionActionRequest true "版本动作"
// @Success 200 {object} response.Response "停用成功"
// @Router /annotationAgent/retirePromptVersion [post]
func (a *AnnotationAgentAPI) Retire(c *gin.Context) {
	a.versionAction(c, serviceGroup.PromptVersion.Retire, "版本已停用")
}

func (a *AnnotationAgentAPI) versionAction(c *gin.Context, action func(context.Context, annotationService.RequestScope, annotationRequest.PromptVersionActionRequest) error, message string) {
	var req annotationRequest.PromptVersionActionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := action(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage(message, c)
}

// GetSessionContext 获取会话批注上下文
// @Tags 批注式智能体
// @Summary 获取本人会话的可批注状态和版本编号
// @Security ApiKeyAuth
// @Produce application/json
// @Param sessionID query string true "会话ID"
// @Success 200 {object} response.Response "安全会话上下文"
// @Router /annotationAgent/getSessionContext [get]
func (a *AnnotationAgentAPI) GetSessionContext(c *gin.Context) {
	result, err := serviceGroup.SessionBinding.GetSessionContext(c.Request.Context(), requestScope(c), c.Query("sessionID"))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// UpdateSessionVisibility 更新本人会话公开范围
// @Tags 批注式智能体
// @Summary 仅会话创建者可切换仅自己或智能体成员可见
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateSessionVisibilityRequest true "会话可见范围"
// @Success 200 {object} response.Response "更新成功"
// @Router /annotationAgent/updateSessionVisibility [put]
func (a *AnnotationAgentAPI) UpdateSessionVisibility(c *gin.Context) {
	var req annotationRequest.UpdateSessionVisibilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.SessionBinding.UpdateVisibility(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("会话可见范围已更新", c)
}

// GetPublishedSession 获取成员公开会话
// @Tags 批注式智能体
// @Summary 读取会话创建者已公开的内部会话
// @Security ApiKeyAuth
// @Produce application/json
// @Param sessionID query string true "会话ID"
// @Success 200 {object} response.Response "只读会话"
// @Router /annotationAgent/getPublishedSession [get]
func (a *AnnotationAgentAPI) GetPublishedSession(c *gin.Context) {
	result, err := serviceGroup.Workspace.GetPublishedSession(c.Request.Context(), requestScope(c), c.Query("sessionID"))
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(result, c)
}

// CreateAnnotation 创建消息批注
// @Tags 批注式智能体
// @Summary 对本人会话中的已完成AI消息添加一条自愿批注
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateMessageAnnotationRequest true "批注"
// @Success 200 {object} response.Response "批注"
// @Router /annotationAgent/createMessageAnnotation [post]
func (a *AnnotationAgentAPI) CreateAnnotation(c *gin.Context) {
	var req annotationRequest.CreateMessageAnnotationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	item, err := serviceGroup.MessageAnnotation.Create(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(item, "批注已保存", c)
}

// UpdateAnnotation 更新本人批注
// @Tags 批注式智能体
// @Summary 更新本人提交的批注
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.UpdateMessageAnnotationRequest true "批注"
// @Success 200 {object} response.Response "批注"
// @Router /annotationAgent/updateMessageAnnotation [put]
func (a *AnnotationAgentAPI) UpdateAnnotation(c *gin.Context) {
	var req annotationRequest.UpdateMessageAnnotationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	item, err := serviceGroup.MessageAnnotation.Update(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(item, "批注已更新", c)
}

// DeleteAnnotation 删除本人批注
// @Tags 批注式智能体
// @Summary 软删除本人提交的批注
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.DeleteMessageAnnotationRequest true "批注ID"
// @Success 200 {object} response.Response "删除成功"
// @Router /annotationAgent/deleteMessageAnnotation [delete]
func (a *AnnotationAgentAPI) DeleteAnnotation(c *gin.Context) {
	var req annotationRequest.DeleteMessageAnnotationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.MessageAnnotation.Delete(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("批注已删除", c)
}

// ListOwnAnnotations 获取本人消息批注
// @Tags 批注式智能体
// @Summary 获取本人对指定消息或会话的批注
// @Security ApiKeyAuth
// @Produce application/json
// @Param sessionID query string false "会话ID"
// @Param messageID query string false "AI消息ID"
// @Success 200 {object} response.Response "批注列表"
// @Router /annotationAgent/getOwnMessageAnnotations [get]
func (a *AnnotationAgentAPI) ListOwnAnnotations(c *gin.Context) {
	var req annotationRequest.OwnAnnotationSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	items, err := serviceGroup.MessageAnnotation.ListOwn(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(items, c)
}

// ListVersionFeedback 获取同版本反馈
// @Tags 批注式智能体
// @Summary 当前智能体成员查看同提示词版本的批注意见
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.VersionFeedbackSearch true "智能体和版本"
// @Success 200 {object} response.Response "分页反馈"
// @Router /annotationAgent/getVersionFeedback [get]
func (a *AnnotationAgentAPI) ListVersionFeedback(c *gin.Context) {
	var req annotationRequest.VersionFeedbackSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	items, total, err := serviceGroup.MessageAnnotation.ListVersionFeedback(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: items, Total: total, Page: page, PageSize: pageSize}, c)
}

// ListAdminAnnotations 获取管理范围内批注
// @Tags 批注式智能体
// @Summary 按组织数据权限分页查询员工主动批注
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.AdminAnnotationSearch true "筛选条件"
// @Success 200 {object} response.Response "分页批注"
// @Router /annotationAgent/getAnnotationList [get]
func (a *AnnotationAgentAPI) ListAdminAnnotations(c *gin.Context) {
	var req annotationRequest.AdminAnnotationSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	items, total, err := serviceGroup.MessageAnnotation.ListAdmin(c.Request.Context(), requestScope(c), req, 0)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: items, Total: total, Page: page, PageSize: pageSize}, c)
}

func normalizedPage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

// RequestProfileDeletion 申请删除智能体
// @Tags 批注式智能体
// @Summary 创建者提交删除审核
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.RequestProfileDeletionRequest true "删除申请"
// @Success 200 {object} response.Response "申请记录"
// @Router /annotationAgent/requestProfileDeletion [post]
func (a *AnnotationAgentAPI) RequestProfileDeletion(c *gin.Context) {
	var req annotationRequest.RequestProfileDeletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	item, err := serviceGroup.DeletionRequest.Request(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(item, "删除申请已提交，等待超级管理员审核", c)
}

// ListDeletionRequests 获取删除审核列表
// @Tags 批注式智能体
// @Summary 创建者查看本人申请，超级管理员查看企业审核队列
// @Security ApiKeyAuth
// @Produce application/json
// @Param data query request.DeletionRequestSearch true "审核筛选"
// @Success 200 {object} response.Response "分页审核列表"
// @Router /annotationAgent/getDeletionRequests [get]
func (a *AnnotationAgentAPI) ListDeletionRequests(c *gin.Context) {
	var req annotationRequest.DeletionRequestSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	items, total, err := serviceGroup.DeletionRequest.List(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	page, pageSize := normalizedPage(req.Page, req.PageSize)
	commonResponse.OkWithData(commonResponse.PageResult{List: items, Total: total, Page: page, PageSize: pageSize}, c)
}

// ReviewProfileDeletion 审核删除申请
// @Tags 批注式智能体
// @Summary 超级管理员通过或驳回删除申请
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ReviewProfileDeletionRequest true "审核结果"
// @Success 200 {object} response.Response "审核成功"
// @Router /annotationAgent/reviewProfileDeletion [post]
func (a *AnnotationAgentAPI) ReviewProfileDeletion(c *gin.Context) {
	var req annotationRequest.ReviewProfileDeletionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceGroup.DeletionRequest.Review(c.Request.Context(), requestScope(c), req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("删除申请已审核", c)
}

// ExportAnnotations 导出批注与对应对话
// @Tags 批注式智能体
// @Summary 导出脱敏后的Excel或JSON
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/octet-stream
// @Param data body request.ExportAnnotationsRequest true "导出筛选和范围"
// @Success 200 {file} binary "导出文件"
// @Router /annotationAgent/exportAnnotations [post]
func (a *AnnotationAgentAPI) ExportAnnotations(c *gin.Context) {
	var req annotationRequest.ExportAnnotationsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	result, err := serviceGroup.Export.Build(c.Request.Context(), requestScope(c), req)
	if err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(result.Filename))
	c.Header("Content-Length", strconv.Itoa(len(result.Data)))
	c.Data(200, result.MIME, result.Data)
}
