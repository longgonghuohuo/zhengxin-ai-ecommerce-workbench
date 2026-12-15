package api

import (
	"errors"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	organizationalservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	recruitmentservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
)

type RecruitmentAPI struct{}

func (a *RecruitmentAPI) GetWorkspace(c *gin.Context) {
	var query request.WorkspaceQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.ListWorkspace(c.Request.Context(), companyID, query)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

func (a *RecruitmentAPI) CreateJob(c *gin.Context) {
	var input request.CreateJobRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.CreateJob(c.Request.Context(), companyID, utils.GetUserID(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "岗位主任务和标准 v1 已创建", c)
}

// UpdateJobStatus 暂停或恢复岗位招聘
// @Tags 招聘工作台
// @Summary 暂停或恢复岗位招聘
// @Security ApiKeyAuth
// @accept application/json
// @Produce application/json
// @Param data body request.UpdateJobStatusRequest true "岗位状态"
// @Success 200 {object} commonresponse.Response{data=model.JobOpening} "岗位状态已更新"
// @Router /recruitment/updateJobStatus [post]
func (a *RecruitmentAPI) UpdateJobStatus(c *gin.Context) {
	var input request.UpdateJobStatusRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.UpdateJobStatus(c.Request.Context(), companyID, utils.GetUserID(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	message := "岗位已暂停，已有候选人和记录均已保留"
	if data.Status == model.JobStatusRecruiting {
		message = "岗位已恢复招聘"
	}
	commonresponse.OkWithDetailed(data, message, c)
}

func (a *RecruitmentAPI) CreateApplication(c *gin.Context) {
	var input request.CreateApplicationRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.CreateApplication(c.Request.Context(), companyID, utils.GetUserID(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "候选人任务已创建", c)
}

func (a *RecruitmentAPI) GetCandidateTask(c *gin.Context) {
	value, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || value == 0 {
		commonresponse.FailWithMessage("id 无效", c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GetCandidateTask(c.Request.Context(), companyID, uint(value))
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

func (a *RecruitmentAPI) SubmitDecision(c *gin.Context) {
	var input request.SubmitDecisionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.SubmitDecision(c.Request.Context(), companyID, utils.GetUserID(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "内部决定已保存，下一任务已更新；未向候选人发送消息", c)
}

func (a *RecruitmentAPI) SaveCriterionEvidence(c *gin.Context) {
	var input request.SaveCriterionEvidenceRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.SaveCriterionEvidence(c.Request.Context(), companyID, utils.GetUserID(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "判断证据已保存", c)
}

func (a *RecruitmentAPI) UploadContextAsset(c *gin.Context) {
	var input request.UploadContextRequest
	if err := c.ShouldBind(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		commonresponse.FailWithMessage("未收到上传文件", c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.UploadContextAsset(c.Request.Context(), companyID, utils.GetUserID(c), input, file)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "候选人上下文已保存", c)
}

func (a *RecruitmentAPI) DownloadContextAsset(c *gin.Context) {
	value, err := strconv.ParseUint(c.Query("id"), 10, 64)
	if err != nil || value == 0 {
		commonresponse.FailWithMessage("id 无效", c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	asset, file, err := recruitmentService.OpenContextAsset(c.Request.Context(), companyID, uint(value))
	if err != nil {
		fail(c, err)
		return
	}
	defer file.Close()
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Security-Policy", "sandbox")
	c.Header("X-Content-Type-Options", "nosniff")
	if asset.MIMEType != "" {
		c.Header("Content-Type", asset.MIMEType)
	}
	if disposition := mime.FormatMediaType("inline", map[string]string{"filename": asset.Name}); disposition != "" {
		c.Header("Content-Disposition", disposition)
	}
	http.ServeContent(c.Writer, c.Request, asset.Name, asset.CreatedAt, file)
}

func recruitmentTenant(c *gin.Context) (uint, bool) {
	companyID, _, _, ok := recruitmentIdentity(c)
	return companyID, ok
}

func recruitmentIdentity(c *gin.Context) (companyID, tenantID, userID uint, ok bool) {
	sourceOrgID := utils.GetOrgId(c)
	userID = utils.GetUserID(c)
	if sourceOrgID == 0 || userID == 0 {
		commonresponse.FailWithMessage("用户或组织身份无效", c)
		return 0, 0, 0, false
	}
	if utils.GetUserAuthorityId(c) != 888 && !organizationalservice.Service.Organizational.IsNodeMember(sourceOrgID, userID) {
		commonresponse.FailWithMessage("当前用户不是登录组织成员", c)
		return 0, 0, 0, false
	}
	var err error
	companyID, err = organizationalservice.Service.Organizational.ResolveCompanyID(sourceOrgID)
	if err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return 0, 0, 0, false
	}
	tenantID = utils.GetTenantId(c)
	if tenantID == 0 {
		tenantID, err = organizationalservice.Service.Tenant.ResolveTenantID(global.GVA_DB, sourceOrgID)
		if err != nil {
			commonresponse.FailWithMessage("无法确认当前企业身份", c)
			return 0, 0, 0, false
		}
	}
	return companyID, tenantID, userID, true
}

func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, recruitmentservice.ErrNotFound):
		c.JSON(http.StatusNotFound, commonresponse.Response{Code: commonresponse.ERROR, Data: map[string]any{}, Msg: err.Error()})
	case errors.Is(err, recruitmentservice.ErrConflict):
		c.JSON(http.StatusConflict, commonresponse.Response{Code: commonresponse.ERROR, Data: map[string]any{}, Msg: err.Error()})
	default:
		commonresponse.FailWithMessage(err.Error(), c)
	}
}
