package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/agent/model/request"
	"go.uber.org/zap"
)

// GetWorkbench 获取工作台聚合数据
// @Tags Agent
// @Summary 获取工作台聚合数据（我的智能体+可见智能体分组+默认助手）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=agentResponse.Workbench,msg=string} "获取成功"
// @Router /agent/getWorkbench [get]
func (a *agt) GetWorkbench(c *gin.Context) {
	data, err := serviceAgent.GetWorkbench(c)
	if err != nil {
		global.GVA_LOG.Error("获取工作台失败!", zap.Error(err))
		response.FailWithMessage("获取工作台失败:"+err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

// SetAgentOrgGrants 设置助理的组织分配
// @Tags Agent
// @Summary 全量设置某助理的组织分配（仅超管；级联：分配给节点=整棵子树可见）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SetAgentOrgGrants true "助理UUID与获配组织ID列表"
// @Success 200 {object} response.Response{msg=string} "设置成功"
// @Router /agent/setAgentOrgGrants [post]
func (a *agt) SetAgentOrgGrants(c *gin.Context) {
	var info request.SetAgentOrgGrants
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceAgent.SetAgentOrgGrants(c, info); err != nil {
		global.GVA_LOG.Error("设置助理分配失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("设置成功", c)
}

// GetAgentOrgGrants 获取助理的组织分配列表
// @Tags Agent
// @Summary 获取某助理当前获配的组织节点列表（仅超管）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param agentUuid query string true "助理UUID"
// @Success 200 {object} response.Response{data=[]agentResponse.AgentOrgGrantItem,msg=string} "获取成功"
// @Router /agent/getAgentOrgGrants [get]
func (a *agt) GetAgentOrgGrants(c *gin.Context) {
	items, err := serviceAgent.GetAgentOrgGrants(c, c.Query("agentUuid"))
	if err != nil {
		global.GVA_LOG.Error("获取助理分配失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(items, c)
}

// SetAgentMemberGrants 设置助理的成员白名单
// @Tags Agent
// @Summary 全量设置某助理在某组织节点的成员白名单（超管或节点负责人；空列表=恢复全员可见）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param data body request.SetAgentMemberGrants true "助理UUID、组织节点ID与白名单成员ID列表"
// @Success 200 {object} response.Response{msg=string} "设置成功"
// @Router /agent/setAgentMemberGrants [post]
func (a *agt) SetAgentMemberGrants(c *gin.Context) {
	var info request.SetAgentMemberGrants
	if err := c.ShouldBindJSON(&info); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceAgent.SetAgentMemberGrants(c, info); err != nil {
		global.GVA_LOG.Error("设置成员可见性失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("设置成功", c)
}

// GetAgentMemberGrants 获取助理的成员白名单
// @Tags Agent
// @Summary 获取某助理在某组织节点的成员白名单（超管或节点负责人；空=未收窄全员可见）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Param agentUuid query string true "助理UUID"
// @Param orgNodeID query uint true "组织节点ID"
// @Success 200 {object} response.Response{data=[]agentResponse.AgentMemberGrantItem,msg=string} "获取成功"
// @Router /agent/getAgentMemberGrants [get]
func (a *agt) GetAgentMemberGrants(c *gin.Context) {
	orgNodeID, err := strconv.ParseUint(c.Query("orgNodeID"), 10, 64)
	if err != nil || orgNodeID == 0 {
		response.FailWithMessage("orgNodeID 无效", c)
		return
	}
	items, err := serviceAgent.GetAgentMemberGrants(c, c.Query("agentUuid"), uint(orgNodeID))
	if err != nil {
		global.GVA_LOG.Error("获取成员可见性失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(items, c)
}

// GetOrgGrantedAgents 获取本组织获配的助理列表
// @Tags Agent
// @Summary 获取当前登录组织获配的助理列表（级联；登录即可查）
// @Security ApiKeyAuth
// @Accept application/json
// @Produce application/json
// @Success 200 {object} response.Response{data=[]model.Agent,msg=string} "获取成功"
// @Router /agent/getOrgGrantedAgents [get]
func (a *agt) GetOrgGrantedAgents(c *gin.Context) {
	agents, err := serviceAgent.GetOrgGrantedAgents(c)
	if err != nil {
		global.GVA_LOG.Error("获取组织获配助理失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(agents, c)
}
