package api

import (
	"context"
	"mime"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/model/request"
	recruitmentservice "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/service"
	"go.uber.org/zap"
)

// GetJobBoard godoc
// @Tags Recruitment
// @Summary 获取岗位候选人看板
// @Security ApiKeyAuth
// @Produce application/json
// @Param jobId query int true "岗位 ID"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/getJobBoard [get]
func (a *RecruitmentAPI) GetJobBoard(c *gin.Context) {
	var query request.JobBoardQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GetJobBoard(c.Request.Context(), companyID, query.JobID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCandidateDossier godoc
// @Tags Recruitment
// @Summary 获取候选人完整档案
// @Security ApiKeyAuth
// @Produce application/json
// @Param applicationId query int true "应聘 ID"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/getCandidateDossier [get]
func (a *RecruitmentAPI) GetCandidateDossier(c *gin.Context) {
	var query request.CandidateDossierQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GetCandidateDossier(c.Request.Context(), companyID, query.ApplicationID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetMemberOptions godoc
// @Tags Recruitment
// @Summary 获取当前企业可选招聘负责人
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/getMemberOptions [get]
func (a *RecruitmentAPI) GetMemberOptions(c *gin.Context) {
	_, tenantID, _, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.ListMemberOptions(c.Request.Context(), tenantID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

func (a *RecruitmentAPI) GetAIModels(c *gin.Context) {
	var query request.AIModelQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	if _, ok := recruitmentTenant(c); !ok {
		return
	}
	data, err := recruitmentService.ListAIModels(c.Request.Context(), query.Capability)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetPromptVersion godoc
// @Tags Recruitment
// @Summary 获取当前招聘 AI 提示词版本
// @Security ApiKeyAuth
// @Produce application/json
// @Param scene query string true "场景"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/getPromptVersion [get]
func (a *RecruitmentAPI) GetPromptVersion(c *gin.Context) {
	var query request.PromptVersionQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GetPromptVersion(c.Request.Context(), companyID, query.Scene)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetResumeIntake godoc
// @Tags Recruitment
// @Summary 读取简历导入和 AI 初筛状态
// @Security ApiKeyAuth
// @Produce application/json
// @Param id query int true "简历导入 ID"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/getResumeIntake [get]
func (a *RecruitmentAPI) GetResumeIntake(c *gin.Context) {
	var query request.ResumeIntakeQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GetResumeIntake(c.Request.Context(), companyID, query.ID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// SaveJobDraft godoc
// @Tags Recruitment
// @Summary 保存岗位招聘卡草稿
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SaveJobDraftRequest true "岗位草稿"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/saveJobDraft [post]
func (a *RecruitmentAPI) SaveJobDraft(c *gin.Context) {
	var input request.SaveJobDraftRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, tenantID, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.SaveJobDraft(c.Request.Context(), companyID, tenantID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "岗位草稿已保存", c)
}

// PublishJob godoc
// @Tags Recruitment
// @Summary 正式创建或更新岗位招聘卡
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.PublishJobRequest true "完整岗位与标准"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/publishJob [post]
func (a *RecruitmentAPI) PublishJob(c *gin.Context) {
	var input request.PublishJobRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, tenantID, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.PublishJob(c.Request.Context(), companyID, tenantID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "岗位招聘卡已正式创建", c)
}

// GenerateJobCard godoc
// @Tags Recruitment
// @Summary 根据 JD 和招聘需求澄清生成岗位卡
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GenerateJobCardRequest true "JD、澄清答案、负责人和提示词快照"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/generateJobCard [post]
func (a *RecruitmentAPI) GenerateJobCard(c *gin.Context) {
	var input request.GenerateJobCardRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, tenantID, _, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.GenerateJobCard(c.Request.Context(), companyID, tenantID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "岗位卡已生成", c)
}

func (a *RecruitmentAPI) PrefillClarification(c *gin.Context) {
	var input request.PrefillClarificationRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	data, err := recruitmentService.PrefillClarification(c.Request.Context(), companyID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "AI 已生成需求澄清初稿", c)
}

// ClarifyJob godoc
// @Tags Recruitment
// @Summary 通过 AI 对话澄清 JD 与评判标准
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ClarifyJobRequest true "澄清消息"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/clarifyJob [post]
func (a *RecruitmentAPI) ClarifyJob(c *gin.Context) {
	var input request.ClarifyJobRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.ClarifyJob(c.Request.Context(), companyID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// CreatePromptVersion godoc
// @Tags Recruitment
// @Summary 新建并启用招聘 AI 提示词版本
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreatePromptVersionRequest true "提示词"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/createPromptVersion [post]
func (a *RecruitmentAPI) CreatePromptVersion(c *gin.Context) {
	var input request.CreatePromptVersionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.CreatePromptVersion(c.Request.Context(), companyID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "新提示词版本已生效", c)
}

// ImportResume godoc
// @Tags Recruitment
// @Summary 导入简历原件并启动 AI 初筛
// @Security ApiKeyAuth
// @Accept multipart/form-data
// @Produce application/json
// @Param jobId formData int true "岗位 ID"
// @Param authorized formData bool true "招聘使用授权"
// @Param parseAuthorized formData bool false "文档解析授权"
// @Param file formData file true "PDF、DOC 或 DOCX"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/importResume [post]
func (a *RecruitmentAPI) ImportResume(c *gin.Context) {
	var input request.ImportResumeRequest
	if err := c.ShouldBind(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		commonresponse.FailWithMessage("未收到简历文件", c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	baseURL := ""
	if input.ParseAuthorized {
		baseURL, err = recruitmentservice.ConfiguredRecruitmentPublicBaseURL()
		if err != nil {
			fail(c, err)
			return
		}
	}
	data, err := recruitmentService.ImportResume(c.Request.Context(), companyID, userID, input, file)
	if err != nil {
		fail(c, err)
		return
	}
	if data.ParseAuthorized {
		intakeID := data.ID
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()
			if _, analysisErr := recruitmentService.AnalyzeResume(ctx, companyID, userID, intakeID, input.ModelID, baseURL); analysisErr != nil {
				global.GVA_LOG.Error("招聘简历 AI 初筛失败", zap.Uint("orgId", companyID), zap.Uint("intakeId", intakeID), zap.Error(analysisErr))
			}
		}()
	}
	commonresponse.OkWithDetailed(data, "简历原件已保存", c)
}

// RetryResumeAnalysis godoc
// @Tags Recruitment
// @Summary 重试简历解析与 AI 初筛
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.RetryResumeAnalysisRequest true "简历导入 ID"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/retryResumeAnalysis [post]
func (a *RecruitmentAPI) RetryResumeAnalysis(c *gin.Context) {
	var input request.RetryResumeAnalysisRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	baseURL, err := recruitmentservice.ConfiguredRecruitmentPublicBaseURL()
	if err != nil {
		fail(c, err)
		return
	}
	data, err := recruitmentService.AnalyzeResume(c.Request.Context(), companyID, userID, input.IntakeID, input.ModelID, baseURL)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "简历初筛已更新", c)
}

// ConfirmResumeIntake godoc
// @Tags Recruitment
// @Summary 人工确认初筛结果并创建候选人档案
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.ConfirmResumeIntakeRequest true "候选人信息"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/confirmResumeIntake [post]
func (a *RecruitmentAPI) ConfirmResumeIntake(c *gin.Context) {
	var input request.ConfirmResumeIntakeRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, tenantID, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.ConfirmResumeIntake(c.Request.Context(), companyID, tenantID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "候选人档案已创建", c)
}

// SubmitStageAssessment godoc
// @Tags Recruitment
// @Summary 提交本阶段评分、评价和流转决定
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SubmitStageAssessmentRequest true "阶段评价"
// @Success 200 {object} commonresponse.Response
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/submitStageAssessment [post]
func (a *RecruitmentAPI) SubmitStageAssessment(c *gin.Context) {
	var input request.SubmitStageAssessmentRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, tenantID, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.SubmitStageAssessment(c.Request.Context(), companyID, tenantID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "本阶段评价已保存，候选人任务已流转", c)
}

// SuggestStageAssessment uses the selected model and editable prompt to draft
// scores and an interview summary. It never changes the candidate stage.
func (a *RecruitmentAPI) SuggestStageAssessment(c *gin.Context) {
	var input request.SuggestStageAssessmentRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	data, err := recruitmentService.SuggestStageAssessment(c.Request.Context(), companyID, userID, input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "AI 已生成面试分析草稿，请人工确认", c)
}

// GetTranscriptionModels 返回当前正式环境可供用户手动选择的 ASR 模型及实际积分单价。
func (a *RecruitmentAPI) GetTranscriptionModels(c *gin.Context) {
	data, err := recruitmentService.GetTranscriptionModels(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "语音转写模型已加载", c)
}

// TranscribeRecording 上传可选面试录音并调用用户明确选择的 ASR 模型一键转写。
func (a *RecruitmentAPI) TranscribeRecording(c *gin.Context) {
	var input request.TranscribeRecordingRequest
	if err := c.ShouldBind(&input); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	file, err := c.FormFile("file")
	if err != nil {
		commonresponse.FailWithMessage("未收到录音文件", c)
		return
	}
	companyID, _, userID, ok := recruitmentIdentity(c)
	if !ok {
		return
	}
	baseURL, err := recruitmentservice.ConfiguredRecruitmentPublicBaseURL()
	if err != nil {
		fail(c, err)
		return
	}
	data, err := recruitmentService.TranscribeRecording(c.Request.Context(), companyID, userID, input, file, baseURL)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithDetailed(data, "录音已转为文字", c)
}

// DownloadResumeIntake godoc
// @Tags Recruitment
// @Summary 下载或预览简历原件
// @Security ApiKeyAuth
// @Produce application/octet-stream
// @Param id query int true "简历导入 ID"
// @Success 200 {file} binary
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/downloadResumeIntake [get]
func (a *RecruitmentAPI) DownloadResumeIntake(c *gin.Context) {
	var query request.ResumeIntakeQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		commonresponse.FailWithMessage(err.Error(), c)
		return
	}
	companyID, ok := recruitmentTenant(c)
	if !ok {
		return
	}
	intake, file, err := recruitmentService.OpenResumeIntake(c.Request.Context(), companyID, query.ID)
	if err != nil {
		fail(c, err)
		return
	}
	defer file.Close()
	servePrivateResume(c, intake.Name, intake.MIMEType, intake.CreatedAt, file)
}

// ReadResumeForParsing godoc
// @Tags Recruitment
// @Summary 供已授权文档解析服务短时读取简历原件
// @Produce application/octet-stream
// @Param token query string true "15 分钟签名凭证"
// @Success 200 {file} binary
// @Failure 400 {object} commonresponse.Response
// @Router /recruitment/public/resume-intake [get]
func (a *RecruitmentAPI) ReadResumeForParsing(c *gin.Context) {
	intake, file, err := recruitmentService.OpenResumeIntakeForParsing(c.Request.Context(), c.Query("token"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusForbidden, commonresponse.Response{
			Code: 7,
			Msg:  "临时读取凭证无效或已过期",
		})
		return
	}
	defer file.Close()
	servePrivateResume(c, intake.Name, intake.MIMEType, intake.CreatedAt, file)
}

// ReadRecordingForTranscription 供已授权的语音识别服务通过短时签名地址读取录音。
func (a *RecruitmentAPI) ReadRecordingForTranscription(c *gin.Context) {
	name, mimeType, modified, file, err := recruitmentService.OpenRecordingForTranscription(c.Request.Context(), c.Query("token"))
	if err != nil {
		c.AbortWithStatusJSON(http.StatusForbidden, commonresponse.Response{Code: 7, Msg: "临时读取凭证无效或已过期"})
		return
	}
	defer file.Close()
	servePrivateResume(c, name, mimeType, modified, file)
}

func servePrivateResume(c *gin.Context, name, mimeType string, modified time.Time, file http.File) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("Content-Security-Policy", "sandbox")
	c.Header("X-Content-Type-Options", "nosniff")
	if mimeType != "" {
		c.Header("Content-Type", mimeType)
	}
	if disposition := mime.FormatMediaType("inline", map[string]string{"filename": name}); disposition != "" {
		c.Header("Content-Disposition", disposition)
	}
	http.ServeContent(c.Writer, c.Request, name, modified, file)
}
