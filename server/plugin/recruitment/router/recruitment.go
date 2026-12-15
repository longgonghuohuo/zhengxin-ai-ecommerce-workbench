package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/recruitment/api"
)

type RecruitmentRouter struct{}

func (r *RecruitmentRouter) Init(public, private *gin.RouterGroup) {
	publicRead := public.Group("recruitment/public").Use(middleware.DefaultLimit())
	{
		publicRead.GET("resume-intake", api.Api.Recruitment.ReadResumeForParsing)
		publicRead.GET("recording-source", api.Api.Recruitment.ReadRecordingForTranscription)
	}
	read := private.Group("recruitment")
	{
		read.GET("getWorkspace", api.Api.Recruitment.GetWorkspace)
		read.GET("getJobBoard", api.Api.Recruitment.GetJobBoard)
		read.GET("getCandidateTask", api.Api.Recruitment.GetCandidateTask)
		read.GET("getCandidateDossier", api.Api.Recruitment.GetCandidateDossier)
		read.GET("getMemberOptions", api.Api.Recruitment.GetMemberOptions)
		read.GET("getAIModels", api.Api.Recruitment.GetAIModels)
		read.GET("getTranscriptionModels", api.Api.Recruitment.GetTranscriptionModels)
		read.GET("getPromptVersion", api.Api.Recruitment.GetPromptVersion)
		read.GET("getResumeIntake", api.Api.Recruitment.GetResumeIntake)
		read.GET("downloadContextAsset", api.Api.Recruitment.DownloadContextAsset)
		read.GET("downloadResumeIntake", api.Api.Recruitment.DownloadResumeIntake)
	}
	write := private.Group("recruitment").Use(middleware.OperationRecord())
	{
		write.POST("createJob", limitBody(2*1024*1024), api.Api.Recruitment.CreateJob)
		write.POST("updateJobStatus", limitBody(256*1024), api.Api.Recruitment.UpdateJobStatus)
		write.POST("createApplication", limitBody(1024*1024), api.Api.Recruitment.CreateApplication)
		write.POST("submitDecision", limitBody(1024*1024), api.Api.Recruitment.SubmitDecision)
		write.POST("saveCriterionEvidence", limitBody(1024*1024), api.Api.Recruitment.SaveCriterionEvidence)
		write.POST("uploadContextAsset", limitBody(201*1024*1024), api.Api.Recruitment.UploadContextAsset)
		write.POST("saveJobDraft", limitBody(2*1024*1024), api.Api.Recruitment.SaveJobDraft)
		write.POST("publishJob", limitBody(2*1024*1024), api.Api.Recruitment.PublishJob)
		write.POST("generateJobCard", limitBody(2*1024*1024), api.Api.Recruitment.GenerateJobCard)
		write.POST("prefillClarification", limitBody(2*1024*1024), api.Api.Recruitment.PrefillClarification)
		write.POST("clarifyJob", limitBody(2*1024*1024), api.Api.Recruitment.ClarifyJob)
		write.POST("createPromptVersion", limitBody(256*1024), api.Api.Recruitment.CreatePromptVersion)
		write.POST("importResume", limitBody(101*1024*1024), api.Api.Recruitment.ImportResume)
		write.POST("retryResumeAnalysis", limitBody(256*1024), api.Api.Recruitment.RetryResumeAnalysis)
		write.POST("confirmResumeIntake", limitBody(1024*1024), api.Api.Recruitment.ConfirmResumeIntake)
		write.POST("submitStageAssessment", limitBody(2*1024*1024), api.Api.Recruitment.SubmitStageAssessment)
		write.POST("suggestStageAssessment", limitBody(2*1024*1024), api.Api.Recruitment.SuggestStageAssessment)
		write.POST("transcribeRecording", limitBody(26*1024*1024), api.Api.Recruitment.TranscribeRecording)
	}
}

func limitBody(bytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, bytes)
		c.Next()
	}
}
