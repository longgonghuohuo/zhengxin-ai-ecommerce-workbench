package api

import (
	"fmt"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	agentResponse "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/sandbox"
	agentSkills "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/service/skills"
	"go.uber.org/zap"
)

var Agent = new(agt)

type agt struct{}

// CreateAgent 创建助理
// @Tags Agent
// @Summary 创建助理
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.CreateAgent true "创建助理"
// @Success 200 {object} response.Response{data=model.Agent,msg=string} "创建成功"
// @Router /agent/createAgent [post]
func (a *agt) CreateAgent(c *gin.Context) {
	var info request.CreateAgent
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	agent, err := serviceAgent.CreateAgent(c, &info)
	if err != nil {
		global.GVA_LOG.Error("创建失败!", zap.Error(err))
		response.FailWithMessage("创建失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agent, c)
}

// DeleteAgent 删除助理
// @Tags Agent
// @Summary 删除助理
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GetUUID true "助理ID"
// @Success 200 {object} response.Response{msg=string} "删除成功"
// @Router /agent/deleteAgent [delete]
func (a *agt) DeleteAgent(c *gin.Context) {
	var req request.GetUUID
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceAgent.DeleteAgent(c, req.UUID)
	if err != nil {
		global.GVA_LOG.Error("删除失败!", zap.Error(err))
		response.FailWithMessage("删除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

// UpdateAgent 更新助理
// @Tags Agent
// @Summary 更新助理
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id path string true "助理ID"
// @Param data body model.Agent true "更新助理"
// @Success 200 {object} response.Response{msg=string} "更新成功"
// @Router /agent/updateAgent [put]
func (a *agt) UpdateAgent(c *gin.Context) {
	var info request.UpdateAgent
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = serviceAgent.UpdateAgent(c, info)
	if err != nil {
		global.GVA_LOG.Error("更新失败!", zap.Error(err))
		response.FailWithMessage("更新失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("更新成功", c)
}

// GetAgentById 用id查询助理
// @Tags Agent
// @Summary 用id查询助理
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param id query uint true "用id查询助理"
// @Success 200 {object} response.Response{data=model.Agent,msg=string} "查询成功"
// @Router /agent/getAgentById [get]
func (a *agt) GetAgentById(c *gin.Context) {
	uuid := c.Query("uuid")
	if uuid == "" {
		response.FailWithMessage("查询失败:uuid不能为空", c)
		return
	}
	reagt, err := serviceAgent.GetAgent(c, uuid)
	if err != nil {
		global.GVA_LOG.Error("查询失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(reagt, c)
}

// GetDefaultAgent 获取（不存在则创建）通用助手
// @Tags Agent
// @Summary 获取默认「通用助手」（新对话不选 agent 时的兜底）
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=model.Agent,msg=string} "获取成功"
// @Router /agent/getDefaultAgent [get]
func (a *agt) GetDefaultAgent(c *gin.Context) {
	agent, err := serviceAgent.GetOrCreateDefaultAgent(c)
	if err != nil {
		global.GVA_LOG.Error("获取默认助手失败!", zap.Error(err))
		response.FailWithMessage("获取默认助手失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agent, c)
}

// GetCreationAgent 获取（不存在则创建）「创作助手」——AI 创作台绑定的多模态创作 agent。
// @Tags Agent
// @Summary 获取创作助手（AI 创作台）
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=model.Agent,msg=string} "获取成功"
// @Router /agent/getCreationAgent [get]
func (a *agt) GetCreationAgent(c *gin.Context) {
	agent, err := serviceAgent.GetOrCreateCreationAgent(c)
	if err != nil {
		global.GVA_LOG.Error("获取创作助手失败!", zap.Error(err))
		response.FailWithMessage("获取创作助手失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agent, c)
}

// GetAgentList 分页获取助理列表
// @Tags Agent
// @Summary 分页获取助理列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.AgentSearch true "分页获取助理列表"
// @Success 200 {object} response.Response{data=response.PageResult,msg=string} "获取成功"
// @Router /agent/getAgentList [get]
func (a *agt) GetAgentList(c *gin.Context) {
	var pageInfo request.AgentSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tagIDs, err := parseAgentTagIDs(c.Query("tagIDs"))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	pageInfo.TagIDs = tagIDs
	list, total, err := serviceAgent.GetAgentInfoList(c, pageInfo)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     pageInfo.Page,
		PageSize: pageInfo.PageSize,
	}, "获取成功", c)
}

func parseAgentTagIDs(raw string) ([]uint, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	ids := make([]uint, 0)
	seen := make(map[uint]struct{})
	for _, part := range strings.Split(raw, ",") {
		value, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
		if err != nil || value == 0 {
			return nil, fmt.Errorf("tagIDs 包含无效标签ID")
		}
		id := uint(value)
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids, nil
}

// GetAgentTagGroups 按标签分组获取助理列表（分类展示）
// @Tags Agent
// @Summary 按标签分组获取助理列表（每组返回前N个+总数，支持展开）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.AgentSearch true "搜索条件（name 等）"
// @Param limit query int false "每组预览数量，默认8"
// @Success 200 {object} response.Response{data=[]agentResponse.AgentTagGroup,msg=string} "获取成功"
// @Router /agent/getAgentTagGroups [get]
func (a *agt) GetAgentTagGroups(c *gin.Context) {
	var pageInfo request.AgentSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	groups, err := serviceAgent.GetAgentTagGroups(c, pageInfo, limit)
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(groups, "获取成功", c)
}

// GetAgentCategoryGroups 按一级分类分组获取助理列表
// @Tags Agent
// @Summary 按一级分类分组获取助理列表，标签条件使用 AND 匹配
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data query request.AgentSearch true "搜索条件"
// @Param tagIDs query string false "多标签ID，逗号分隔"
// @Param limit query int false "每组预览数量，默认8"
// @Success 200 {object} response.Response{data=[]agentResponse.AgentCategoryGroup,msg=string} "获取成功"
// @Router /agent/getAgentCategoryGroups [get]
func (a *agt) GetAgentCategoryGroups(c *gin.Context) {
	var pageInfo request.AgentSearch
	if err := c.ShouldBindQuery(&pageInfo); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	tagIDs, err := parseAgentTagIDs(c.Query("tagIDs"))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	pageInfo.TagIDs = tagIDs
	limit, _ := strconv.Atoi(c.Query("limit"))
	groups, err := serviceAgent.GetAgentCategoryGroups(c, pageInfo, limit)
	if err != nil {
		global.GVA_LOG.Error("按分类获取智能体失败", zap.Error(err))
		response.FailWithMessage("获取失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(groups, "获取成功", c)
}

// GetSkillList 获取可用技能列表
// @Tags Agent
// @Summary 获取可用技能列表
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=[]agentResponse.AgentSkillOption,msg=string} "获取成功"
// @Router /agent/getSkillList [get]
func (a *agt) GetSkillList(c *gin.Context) {
	skillList, err := agentSkills.ListSkills(c.Request.Context())
	if err != nil {
		global.GVA_LOG.Error("获取技能列表失败!", zap.Error(err))
		response.FailWithMessage("获取技能列表失败:"+err.Error(), c)
		return
	}

	result := make([]agentResponse.AgentSkillOption, 0, len(skillList))
	for _, item := range skillList {
		result = append(result, agentResponse.AgentSkillOption{
			Name:        item.Name,
			Description: item.Description,
		})
	}

	response.OkWithData(result, c)
}

// GetSessionExperts 获取本会话当前可 @ 的专家列表
// @Tags Agent
// @Summary 获取会话可@的专家列表
// @Description @专家：返回主agent自带子agent ∪ 会话所属项目群成员，解析成 {uuid,name,avatar}。sessionID 优先，否则用 agentUUID(+projectID)
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param sessionID query string false "会话ID(优先)"
// @Param agentUUID query string false "主Agent UUID(无sessionID时使用)"
// @Param projectID query int false "项目ID(可选，配合agentUUID)"
// @Success 200 {object} response.Response{data=[]agentResponse.SessionExpert,msg=string} "获取成功"
// @Router /agent/getSessionExperts [get]
func (a *agt) GetSessionExperts(c *gin.Context) {
	sessionID := c.Query("sessionID")
	agentUUID := c.Query("agentUUID")

	var projectID *uint
	if pid := c.Query("projectID"); pid != "" {
		if v, err := strconv.ParseUint(pid, 10, 64); err == nil && v > 0 {
			u := uint(v)
			projectID = &u
		}
	}

	experts, err := serviceAgent.GetSessionExperts(c, sessionID, agentUUID, projectID)
	if err != nil {
		global.GVA_LOG.Error("获取会话专家列表失败!", zap.Error(err))
		response.FailWithMessage("获取专家列表失败:"+err.Error(), c)
		return
	}
	response.OkWithData(experts, c)
}

// CopyAgent 复制助理
// @Tags Agent
// @Summary 复制助理
// @Security ApiKeyAuth
// @Produce application/json
// @Param data body request.CopyAgentRequest true "复制助理"
// @Success 200 {object} response.Response{data=model.Agent} "复制成功"
// @Router /agent/copyAgent [post]
func (a *agt) CopyAgent(c *gin.Context) {
	var info request.CopyAgentRequest
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	agent, err := serviceAgent.CopyAgent(c, info.UUID)
	if err != nil {
		global.GVA_LOG.Error("复制失败!", zap.Error(err))
		response.FailWithMessage("复制失败:"+err.Error(), c)
		return
	}
	response.OkWithData(agent, c)
}

// Chat 聊天
// @Tags Agent
// @Summary 聊天
// @Security ApiKeyAuth
// @Accept application/json
// @Produce text/event-stream
// @Param data body object true "聊天请求"
// @Success 200 {object} response.Response{data=string}
// @Router /agent/chat [post]
func (a *agt) Chat(c *gin.Context) {
	var info request.ChatRequest
	err := c.ShouldBindJSON(&info)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if info.AgentUUID == "" {
		response.FailWithMessage("AgentUUID不能为空", c)
		return
	}
	if info.Content == nil || len(info.Content) == 0 {
		response.FailWithMessage("Content不能为空", c)
		return
	}
	if err := serviceAgent.EnsureAgentAccess(c, info.AgentUUID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if info.SessionID != "" {
		if err := service.AgentSession.ValidateSessionAccess(c, info.SessionID, info.AgentUUID); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}
	if err := service.Service.ManagedAgent.ValidateChat(c.Request.Context(), utils.GetOrgId(c), info.AgentUUID, info.LLMID); err != nil {
		global.GVA_LOG.Warn("分析员尚未就绪", zap.String("agentUUID", info.AgentUUID), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := service.Service.ManagedProject.ValidateSession(c.Request.Context(), utils.GetOrgId(c), info.AgentUUID, info.SessionID); err != nil {
		global.GVA_LOG.Warn("项目会话校验失败", zap.String("sessionID", info.SessionID), zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 直接将请求体中的参数传递给AgentSSEHandler
	service.AgentSSEHandler(c, info)
}

// CancelChat 取消正在进行的对话生成
// @Tags Agent
// @Summary 停止生成：取消指定会话当前正在进行的对话生成
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body object true "{sessionID}"
// @Success 200 {object} response.Response
// @Router /agent/chat/cancel [post]
func (a *agt) CancelChat(c *gin.Context) {
	var body struct {
		SessionID string `json:"sessionID"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if body.SessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}
	// 归属校验：只能取消自己可访问会话的生成，防止拿到他人 sessionID 后定向打断其长任务
	if err := service.AgentSession.ValidateSessionAccess(c, body.SessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// best-effort：命中正在进行的生成则取消；未命中(已结束)也算成功，幂等。
	service.CancelChat(body.SessionID)
	response.OkWithMessage("已停止生成", c)
}

// GenerateCapability 由系统提示词生成能力声明
// @Tags Agent
// @Summary 由系统提示词生成能力声明(快速模型)
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GenerateCapabilityRequest true "系统提示词"
// @Success 200 {object} response.Response{data=string} "生成成功"
// @Router /agent/generateCapability [post]
func (a *agt) GenerateCapability(c *gin.Context) {
	var req request.GenerateCapabilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	capability, err := service.Agent.GenerateCapability(c.Request.Context(), req.SystemPrompt)
	if err != nil {
		global.GVA_LOG.Warn("生成能力声明失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(capability, c)
}

// GenerateInputGuide 由系统提示词生成输入引导
// @Tags Agent
// @Summary 由系统提示词生成输入引导(快速模型,输入框placeholder)
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GenerateInputGuideRequest true "名称/简介/系统提示词"
// @Success 200 {object} response.Response{data=string} "生成成功"
// @Router /agent/generateInputGuide [post]
func (a *agt) GenerateInputGuide(c *gin.Context) {
	var req request.GenerateInputGuideRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	guide, err := service.Agent.GenerateInputGuide(c.Request.Context(), req.Name, req.Description, req.SystemPrompt)
	if err != nil {
		global.GVA_LOG.Warn("生成输入引导失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(guide, c)
}

// BackfillInputGuides 批量补全输入引导
// @Tags Agent
// @Summary 给所有缺输入引导的启用智能体批量生成(仅超管,幂等,不覆盖已有)
// @Security ApiKeyAuth
// @Produce application/json
// @Success 200 {object} response.Response{data=service.BackfillInputGuideResult} "补全完成"
// @Router /agent/backfillInputGuides [post]
func (a *agt) BackfillInputGuides(c *gin.Context) {
	result, err := service.Agent.BackfillInputGuides(c)
	if err != nil {
		global.GVA_LOG.Warn("批量补全输入引导失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(result, c)
}

// GeneratePrompt 生成提示词
// @Tags Agent
// @Summary 生成提示词
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.GeneratePromptRequest true "生成提示词请求"
// @Success 200 {object} response.Response{data=response.GeneratePromptResponse} "生成成功"
// @Router /agent/generatePrompt [post]
func (a *agt) GeneratePrompt(c *gin.Context) {
	var req request.GeneratePromptRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	result, err := service.PromptGenerator.GeneratePrompt(c.Request.Context(), &req)
	if err != nil {
		global.GVA_LOG.Error("生成提示词失败!", zap.Error(err))
		response.FailWithMessage("生成提示词失败: "+err.Error(), c)
		return
	}

	response.OkWithData(result, c)
}

// BrowserLiveView 返回浏览器实时观看(VNC)链接：现签短时票据拼出可直接嵌 iframe 的 URL。
// @Tags     智能体
// @Summary  获取浏览器实时观看链接
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=object} "获取成功"
// @Router   /agent/browserLiveView [get]
func (a *agt) BrowserLiveView(c *gin.Context) {
	// 沙箱池全部署共享、VNC 链接默认可键鼠操控：必须先证明会话归属，
	// 否则任何被授权该 API 的账号可观看/接管他人正在进行的浏览器会话。
	sessionID := c.Query("sessionID")
	if sessionID == "" {
		response.FailWithMessage("sessionID不能为空", c)
		return
	}
	if err := service.AgentSession.ValidateSessionAccess(c, sessionID, ""); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 按会话粘性选实例：直播画面要对准该会话真正在用的那台沙箱(多实例分流)。
	client := sandbox.ForSession(c.Request.Context(), sessionID)
	if client == nil {
		response.FailWithMessage("沙箱未配置，浏览器不可用", c)
		return
	}
	url, err := client.MintVNCURL(c.Request.Context())
	if err != nil {
		global.GVA_LOG.Error("获取浏览器直播链接失败", zap.Error(err))
		response.FailWithMessage("获取直播链接失败: "+err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"url": url}, c)
}
