package api

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	modelRequest "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/meeting_assistant/model/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

// MeetingMinutesApi 会议助理接口。
type MeetingMinutesApi struct{}

// CreateMeetingMinutes 创建会议纪要记录
// @Tags     会议助理
// @Summary  创建会议纪要记录（paste 直接就绪，file/recording 自动发起转写）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateMeetingMinutesRequest true "标题、来源类型与来源内容"
// @Success  200  {object} response.Response{data=model.MeetingMinutes,msg=string} "创建成功"
// @Router   /meetingAssistant/createMeetingMinutes [post]
func (a *MeetingMinutesApi) CreateMeetingMinutes(c *gin.Context) {
	var req modelRequest.CreateMeetingMinutesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	record, err := meetingMinutesService.CreateMeetingMinutes(c.Request.Context(), req,
		utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("创建会议纪要记录失败", zap.Error(err),
			zap.String("sourceType", req.SourceType), zap.Uint("userId", utils.GetUserID(c)))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithDetailed(record, "创建成功", c)
}

// GetMeetingMinutesList 获取会议纪要列表
// @Tags     会议助理
// @Summary  分页获取本人创建的会议纪要（keyword 按标题模糊）
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.MeetingMinutesSearch true "分页与关键字"
// @Success  200  {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router   /meetingAssistant/getMeetingMinutesList [get]
func (a *MeetingMinutesApi) GetMeetingMinutesList(c *gin.Context) {
	var req modelRequest.MeetingMinutesSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	list, total, err := meetingMinutesService.GetMeetingMinutesList(c.Request.Context(), req,
		utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("查询会议纪要列表失败", zap.Error(err), zap.Uint("userId", utils.GetUserID(c)))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(commonResponse.PageResult{
		List: list, Total: total, Page: req.Page, PageSize: req.PageSize,
	}, c)
}

// GetMeetingMinutesDetail 获取会议纪要详情
// @Tags     会议助理
// @Summary  按ID获取会议纪要详情（含转写稿与纪要 Markdown）
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    id query uint true "纪要ID"
// @Success  200  {object} response.Response{data=model.MeetingMinutes,msg=string} "获取成功"
// @Router   /meetingAssistant/getMeetingMinutesDetail [get]
func (a *MeetingMinutesApi) GetMeetingMinutesDetail(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	record, err := meetingMinutesService.GetMeetingMinutesDetail(c.Request.Context(), req.ID,
		utils.GetUserID(c), utils.GetOrgId(c))
	if err != nil {
		global.GVA_LOG.Error("查询会议纪要详情失败", zap.Error(err),
			zap.Uint("minutesID", req.ID), zap.Uint("userId", utils.GetUserID(c)))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(record, c)
}

// UpdateMeetingMinutes 更新会议纪要
// @Tags     会议助理
// @Summary  编辑标题/转写稿/纪要（只更新传入的字段）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateMeetingMinutesRequest true "纪要ID与要更新的字段"
// @Success  200  {object} response.Response{msg=string} "更新成功"
// @Router   /meetingAssistant/updateMeetingMinutes [post]
func (a *MeetingMinutesApi) UpdateMeetingMinutes(c *gin.Context) {
	var req modelRequest.UpdateMeetingMinutesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := meetingMinutesService.UpdateMeetingMinutes(c.Request.Context(), req,
		utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("更新会议纪要失败", zap.Error(err), zap.Uint("minutesID", req.ID))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("更新成功", c)
}

// DeleteMeetingMinutes 删除会议纪要
// @Tags     会议助理
// @Summary  按ID删除会议纪要（带归属校验）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "纪要ID"
// @Success  200  {object} response.Response{msg=string} "删除成功"
// @Router   /meetingAssistant/deleteMeetingMinutes [post]
func (a *MeetingMinutesApi) DeleteMeetingMinutes(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := meetingMinutesService.DeleteMeetingMinutes(c.Request.Context(), req.ID,
		utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("删除会议纪要失败", zap.Error(err), zap.Uint("minutesID", req.ID))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("删除成功", c)
}

// GenerateMeetingMinutes 发起纪要生成
// @Tags     会议助理
// @Summary  发起纪要生成（transcribing/generating 进行中时拒绝）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "纪要ID"
// @Success  200  {object} response.Response{msg=string} "已发起生成"
// @Router   /meetingAssistant/generateMeetingMinutes [post]
func (a *MeetingMinutesApi) GenerateMeetingMinutes(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := meetingMinutesService.GenerateMeetingMinutes(c.Request.Context(), req.ID,
		utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("发起纪要生成失败", zap.Error(err), zap.Uint("minutesID", req.ID))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("已发起生成", c)
}

// RetryTranscribeMeeting 重试转写
// @Tags     会议助理
// @Summary  转写失败重试（transcribe_failed 可重试；transcribing 卡死时可强制重发）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.IDRequest true "纪要ID"
// @Success  200  {object} response.Response{msg=string} "已重新发起转写"
// @Router   /meetingAssistant/retryTranscribeMeeting [post]
func (a *MeetingMinutesApi) RetryTranscribeMeeting(c *gin.Context) {
	var req modelRequest.IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := meetingMinutesService.RetryTranscribeMeeting(c.Request.Context(), req.ID,
		utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("重试转写失败", zap.Error(err), zap.Uint("minutesID", req.ID))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("已重新发起转写", c)
}

// GetMeetingAgent 获取会议助理智能体
// @Tags     会议助理
// @Summary  获取（不存在则创建）会议助理智能体，用于跳转智能体中心优化提示词
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200  {object} response.Response{data=response.MeetingAgentInfo,msg=string} "获取成功"
// @Router   /meetingAssistant/getMeetingAgent [get]
func (a *MeetingMinutesApi) GetMeetingAgent(c *gin.Context) {
	info, err := meetingAgentService.GetOrCreateMeetingAgent(c.Request.Context(),
		utils.GetOrgId(c), utils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("获取会议助理智能体失败", zap.Error(err), zap.Uint("userId", utils.GetUserID(c)))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithData(info, c)
}

// MarkMeetingMinutesImported 标记已导入知识库
// @Tags     会议助理
// @Summary  知识库导入完成后回写知识库ID与文档标题（仅 completed/imported 状态允许）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.MarkImportedRequest true "纪要ID、知识库ID与文档标题"
// @Success  200  {object} response.Response{msg=string} "标记成功"
// @Router   /meetingAssistant/markMeetingMinutesImported [post]
func (a *MeetingMinutesApi) MarkMeetingMinutesImported(c *gin.Context) {
	var req modelRequest.MarkImportedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	if err := meetingMinutesService.MarkMeetingMinutesImported(c.Request.Context(), req,
		utils.GetUserID(c), utils.GetOrgId(c)); err != nil {
		global.GVA_LOG.Error("标记会议纪要已导入失败", zap.Error(err),
			zap.Uint("minutesID", req.ID), zap.Uint("knowledgeBaseID", req.KnowledgeBaseID))
		commonResponse.FailWithMessage(err.Error(), c)
		return
	}
	commonResponse.OkWithMessage("标记成功", c)
}
