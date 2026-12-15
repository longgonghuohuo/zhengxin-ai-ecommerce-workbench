package api

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	commonresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/request"
	pluginresponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/customer_intelligence/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

type CustomerIntelligenceApi struct{}

const requestIDContextKey = "customer_intelligence_request_id"

// GetCustomerList 获取只读客户列表
// @Tags     客户情报台
// @Summary  分页搜索和筛选客户
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.CustomerListQuery true "分页和筛选条件"
// @Success  200 {object} commonresponse.Response{data=pluginresponse.CustomerList} "客户列表"
// @Router   /customerIntelligence/getCustomerList [get]
func (a *CustomerIntelligenceApi) GetCustomerList(c *gin.Context) {
	var query request.CustomerListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetCustomerList(c.Request.Context(), requestScope(c), query)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// CreateCustomer 通过独立客户数据服务新增客户
func (a *CustomerIntelligenceApi) CreateCustomer(c *gin.Context) {
	var input request.CreateCustomerRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.CreateCustomer(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerDetail 获取客户详情聚合
// @Tags     客户情报台
// @Summary  获取客户、经理、近况和时间线
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerDetail} "客户详情"
// @Router   /customerIntelligence/getCustomerDetail [get]
func (a *CustomerIntelligenceApi) GetCustomerDetail(c *gin.Context) {
	var query request.CustomerUIDQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetCustomerDetail(c.Request.Context(), requestScope(c), query.CustomerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerManagement 获取客户管理设置
// @Tags     客户情报台-管理
// @Summary  获取客户服务期、客户经理与修改历史
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagement} "客户管理设置"
// @Router   /customerIntelligence/getCustomerManagement [get]
func (a *CustomerIntelligenceApi) GetCustomerManagement(c *gin.Context) {
	var query request.CustomerUIDQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetCustomerManagement(c.Request.Context(), requestScope(c), query.CustomerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// UpdateCustomerManagement 更新客户管理设置
// @Tags     客户情报台-管理
// @Summary  用乐观锁保存客户服务期与客户经理
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateCustomerManagementRequest true "客户管理设置与当前版本"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagement} "保存后回读"
// @Router   /customerIntelligence/updateCustomerManagement [put]
func (a *CustomerIntelligenceApi) UpdateCustomerManagement(c *gin.Context) {
	var input request.UpdateCustomerManagementRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.UpdateCustomerManagement(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// CreateCustomerManager 新增并分配客户经理
// @Tags     客户情报台-管理
// @Summary  创建客户经理并用于客户管理设置
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateCustomerManagerRequest true "客户经理资料"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagerOption} "已创建客户经理"
// @Router   /customerIntelligence/createCustomerManager [post]
func (a *CustomerIntelligenceApi) CreateCustomerManager(c *gin.Context) {
	var input request.CreateCustomerManagerRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.CreateCustomerManager(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerManagers 获取客户经理名录
// @Tags     客户情报台-管理
// @Summary  获取可分配的客户经理名录
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    includeInactive query bool false "是否包含已停用经理"
// @Success  200 {object} commonresponse.Response{data=[]model.CustomerManagerOption} "客户经理名录"
// @Router   /customerIntelligence/getCustomerManagers [get]
func (a *CustomerIntelligenceApi) GetCustomerManagers(c *gin.Context) {
	data, err := customerService.ListCustomerManagers(c.Request.Context(), requestScope(c), c.Query("includeInactive") == "true")
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// CreateManagerDirectory 新增客户经理名录项
// @Tags     客户情报台-管理
// @Summary  向独立客户数据服务新增客户经理
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateManagerDirectoryRequest true "客户经理名称"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagerOption} "已创建客户经理"
// @Router   /customerIntelligence/createManagerDirectory [post]
func (a *CustomerIntelligenceApi) CreateManagerDirectory(c *gin.Context) {
	var input request.CreateManagerDirectoryRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.CreateManagerDirectory(c.Request.Context(), requestScope(c), input.ManagerName)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// DeactivateCustomerManager 停用客户经理
// @Tags     客户情报台-管理
// @Summary  停用已无在管客户的客户经理
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ManagerUIDQuery true "客户经理 UID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagerOption} "停用后回读"
// @Router   /customerIntelligence/deactivateCustomerManager [post]
func (a *CustomerIntelligenceApi) DeactivateCustomerManager(c *gin.Context) {
	var input request.ManagerUIDQuery
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.DeactivateCustomerManager(c.Request.Context(), requestScope(c), input.ManagerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetManagerPortfolio 获取客户经理在管客户
// @Tags     客户情报台-管理
// @Summary  获取指定客户经理的客户组合
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    managerUid query string true "客户经理 UID"
// @Success  200 {object} commonresponse.Response{data=model.ManagerPortfolio} "客户组合"
// @Router   /customerIntelligence/getManagerPortfolio [get]
func (a *CustomerIntelligenceApi) GetManagerPortfolio(c *gin.Context) {
	var input request.ManagerUIDQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetManagerPortfolio(c.Request.Context(), requestScope(c), input.ManagerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// AssignCustomerManager 转移客户负责人
// @Tags     客户情报台-管理
// @Summary  将客户分配给另一名客户经理
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AssignCustomerManagerRequest true "客户、目标经理与版本"
// @Success  200 {object} commonresponse.Response{data=model.CustomerManagement} "转移后回读"
// @Router   /customerIntelligence/assignCustomerManager [post]
func (a *CustomerIntelligenceApi) AssignCustomerManager(c *gin.Context) {
	var input request.AssignCustomerManagerRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.AssignCustomerManager(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetPendingMeetingReviews 获取待匹配会议
// @Tags     客户情报台-匹配
// @Summary  获取尚未匹配客户的飞书会议
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} commonresponse.Response{data=model.PendingMeetingReviewList} "待匹配会议"
// @Router   /customerIntelligence/getPendingMeetingReviews [get]
func (a *CustomerIntelligenceApi) GetPendingMeetingReviews(c *gin.Context) {
	data, err := customerService.ListPendingMeetingReviews(c.Request.Context(), requestScope(c))
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// ResolvePendingMeeting 人工匹配会议客户
// @Tags     客户情报台-匹配
// @Summary  将一场待审会议原子地匹配给唯一客户
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ResolvePendingMeetingRequest true "待审记录与客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.PendingMeetingResolution} "匹配结果"
// @Router   /customerIntelligence/resolvePendingMeeting [post]
func (a *CustomerIntelligenceApi) ResolvePendingMeeting(c *gin.Context) {
	var input request.ResolvePendingMeetingRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.ResolvePendingMeeting(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// SearchAllEvidence 跨客户检索原文
// @Tags     客户情报台-检索
// @Summary  按权限范围检索微信聊天、飞书会议与妙记原文
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.GlobalEvidenceSearchRequest true "关键词与分页"
// @Success  200 {object} commonresponse.Response{data=model.GlobalEvidenceSearchResult} "原文命中结果"
// @Router   /customerIntelligence/searchAllEvidence [post]
func (a *CustomerIntelligenceApi) SearchAllEvidence(c *gin.Context) {
	var input request.GlobalEvidenceSearchRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.SearchAllEvidence(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetWeeklyFollowUps 获取客户周跟进
// @Tags     客户情报台-跟进
// @Summary  获取指定客户的周计划、落实结果与版本历史
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=[]model.WeeklyFollowUp} "周跟进记录"
// @Router   /customerIntelligence/getWeeklyFollowUps [get]
func (a *CustomerIntelligenceApi) GetWeeklyFollowUps(c *gin.Context) {
	var input request.WeeklyFollowUpQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.ListWeeklyFollowUps(c.Request.Context(), requestScope(c), input.CustomerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// UpdateWeeklyFollowUp 更新客户周跟进
// @Tags     客户情报台-跟进
// @Summary  用乐观锁保存下周计划与上周落实结果
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateWeeklyFollowUpRequest true "客户周跟进与当前版本"
// @Success  200 {object} commonresponse.Response{data=model.WeeklyFollowUp} "保存后回读"
// @Router   /customerIntelligence/updateWeeklyFollowUp [put]
func (a *CustomerIntelligenceApi) UpdateWeeklyFollowUp(c *gin.Context) {
	var input request.UpdateWeeklyFollowUpRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.UpdateWeeklyFollowUp(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCompanyWeeklyFollowUps 获取公司周跟进看板
// @Tags     客户情报台-跟进
// @Summary  获取权限范围内全部客户的本周跟进投影
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    weekStart query string false "周起始日，YYYY-MM-DD"
// @Success  200 {object} commonresponse.Response{data=[]model.WeeklyFollowUp} "公司周跟进看板"
// @Router   /customerIntelligence/getCompanyWeeklyFollowUps [get]
func (a *CustomerIntelligenceApi) GetCompanyWeeklyFollowUps(c *gin.Context) {
	var input request.CompanyWeeklyFollowUpQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.ListCompanyWeeklyFollowUps(c.Request.Context(), requestScope(c), input.WeekStart)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerEvidence 获取单条来源证据
// @Tags     客户情报台
// @Summary  按客户 UID 和事件 ID 获取可追溯证据
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Param    eventId query string true "证据事件 ID"
// @Success  200 {object} commonresponse.Response{data=model.Evidence} "来源证据"
// @Router   /customerIntelligence/getCustomerEvidence [get]
func (a *CustomerIntelligenceApi) GetCustomerEvidence(c *gin.Context) {
	var query request.CustomerEvidenceQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetEvidence(c.Request.Context(), requestScope(c), query.CustomerUID, query.EventID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// ReviewMeetingSummary 审核飞书会议摘要
// @Tags     客户情报台-会议摘要
// @Summary  通过独立客户数据服务确认或驳回会议摘要
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.ReviewMeetingSummaryRequest true "客户、事件、决策、版本和证据哈希"
// @Success  200 {object} commonresponse.Response{data=model.MeetingSummaryReviewResult} "摘要审核回读"
// @Router   /customerIntelligence/reviewMeetingSummary [put]
func (a *CustomerIntelligenceApi) ReviewMeetingSummary(c *gin.Context) {
	var input request.ReviewMeetingSummaryRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.ReviewMeetingSummary(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetSourceHealth 获取来源健康度
// @Tags     客户情报台
// @Summary  获取各数据来源的新鲜度和失败状态
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} commonresponse.Response{data=pluginresponse.SourceHealth} "来源健康度"
// @Router   /customerIntelligence/getSourceHealth [get]
func (a *CustomerIntelligenceApi) GetSourceHealth(c *gin.Context) {
	data, err := customerService.GetSourceHealth(c.Request.Context(), requestScope(c))
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCleaningSummary 获取清洗和待复核摘要
// @Tags     客户情报台
// @Summary  分页获取清洗运行和待复核摘要
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    data query request.CleaningSummaryQuery true "分页参数"
// @Success  200 {object} commonresponse.Response{data=pluginresponse.CleaningSummary} "清洗摘要"
// @Router   /customerIntelligence/getCleaningSummary [get]
func (a *CustomerIntelligenceApi) GetCleaningSummary(c *gin.Context) {
	var query request.CleaningSummaryQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := customerService.GetCleaningSummary(c.Request.Context(), requestScope(c), query)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// CreateCustomerSession 创建客户隔离会话
// @Tags     客户情报台
// @Summary  创建绑定单一客户的临时只读 AI 会话
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.CreateCustomerSessionRequest true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerSession} "客户隔离会话"
// @Router   /customerIntelligence/createCustomerSession [post]
func (a *CustomerIntelligenceApi) CreateCustomerSession(c *gin.Context) {
	var input request.CreateCustomerSessionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.CreateSession(c.Request.Context(), requestScope(c), input.CustomerUID, input.EventID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// AskCustomerSession 询问客户隔离会话
// @Tags     客户情报台
// @Summary  使用绑定客户上下文检索飞书证据并生成上下文预览
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.AskCustomerSessionRequest true "会话 ID 和问题，不接受客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.AIAnswer} "带证据引用的 fake-model 回答"
// @Router   /customerIntelligence/askCustomerSession [post]
func (a *CustomerIntelligenceApi) AskCustomerSession(c *gin.Context) {
	var input request.AskCustomerSessionRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.AskSession(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerChatHistory 获取当前登录用户与单一客户的聊天历史
// @Tags     客户情报台-AI
// @Summary  历史记录由服务端按租户、登录用户和客户三重隔离
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=[]model.CustomerChatHistoryItem} "当前用户历史"
// @Router   /customerIntelligence/getCustomerChatHistory [get]
func (a *CustomerIntelligenceApi) GetCustomerChatHistory(c *gin.Context) {
	var input request.CustomerChatHistoryQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.ListCustomerChatHistory(c.Request.Context(), requestScope(c), input.CustomerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerSessionTranscript 获取当前登录用户拥有的单次对谈
// @Tags     客户情报台-AI
// @Summary  不接受用户 ID，只允许读取当前登录用户自己的会话
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    sessionId query string true "会话 ID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerSessionTranscript} "会话正文"
// @Router   /customerIntelligence/getCustomerSessionTranscript [get]
func (a *CustomerIntelligenceApi) GetCustomerSessionTranscript(c *gin.Context) {
	var input request.CustomerSessionQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.GetCustomerSessionTranscript(requestScope(c), input.SessionID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// GetCustomerPromptSettings 获取单客户提示词
// @Tags     客户情报台-AI
// @Summary  修改项只对当前租户、当前登录用户和当前客户生效
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    customerUid query string true "不可变客户 UID"
// @Success  200 {object} commonresponse.Response{data=model.CustomerPromptSettings} "单客户提示词"
// @Router   /customerIntelligence/getCustomerPromptSettings [get]
func (a *CustomerIntelligenceApi) GetCustomerPromptSettings(c *gin.Context) {
	var input request.CustomerUIDQuery
	if err := c.ShouldBindQuery(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.GetCustomerPromptSettings(c.Request.Context(), requestScope(c), input.CustomerUID)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

// UpdateCustomerPromptShortcut 修改单客户提示词
// @Tags     客户情报台-AI
// @Summary  修改项由服务端按当前登录用户隔离
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body request.UpdateCustomerPromptShortcutRequest true "提示词内容"
// @Success  200 {object} commonresponse.Response{data=model.CustomerPromptSettings} "保存后回读"
// @Router   /customerIntelligence/updateCustomerPromptShortcut [put]
func (a *CustomerIntelligenceApi) UpdateCustomerPromptShortcut(c *gin.Context) {
	var input request.UpdateCustomerPromptShortcutRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, &service.ContractError{Kind: service.ErrorInvalidRequest, Message: err.Error()})
		return
	}
	data, err := sessionService.UpdateCustomerPromptShortcut(c.Request.Context(), requestScope(c), input)
	if err != nil {
		fail(c, err)
		return
	}
	commonresponse.OkWithData(data, c)
}

func requestScope(c *gin.Context) service.RequestScope {
	requestID, exists := c.Get(requestIDContextKey)
	requestIDText, ok := requestID.(string)
	if !exists || !ok || requestIDText == "" {
		requestIDText = c.GetHeader("X-Request-ID")
		if requestIDText == "" {
			requestIDText = uuid.NewString()
		}
		c.Set(requestIDContextKey, requestIDText)
	}
	return service.RequestScope{
		TenantID: utils.GetTenantId(c), UserID: utils.GetUserID(c), OrgID: utils.GetOrgId(c),
		AuthorityID: utils.GetUserAuthorityId(c), RequestID: requestIDText, UserName: utils.GetUserName(c),
	}
}

func fail(c *gin.Context, err error) {
	scope := requestScope(c)
	detail := pluginresponse.ErrorDetail{Kind: string(service.ErrorServiceUnavailable), Message: "客户情报台请求失败", RequestID: scope.RequestID, Retryable: true}
	var contractErr *service.ContractError
	if errors.As(err, &contractErr) {
		detail.Kind = string(contractErr.Kind)
		detail.Message = contractErr.Message
		detail.Retryable = contractErr.Retryable
		if contractErr.RequestID != "" {
			detail.RequestID = contractErr.RequestID
		}
	}
	global.GVA_LOG.Error("客户情报台请求失败", zap.Error(err), zap.String("errorKind", detail.Kind), zap.String("requestID", detail.RequestID), zap.Uint("tenantID", scope.TenantID), zap.Uint("userID", scope.UserID), zap.String("path", c.FullPath()))
	commonresponse.FailWithDetailed(detail, detail.Message, c)
}
