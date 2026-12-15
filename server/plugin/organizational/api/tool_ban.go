package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"go.uber.org/zap"
)

type setOrgToolBansReq struct {
	OrgID    uint     `json:"orgID" binding:"required"`
	ToolKeys []string `json:"toolKeys"`
}

// SetOrgToolBans 设置组织工具禁用清单
// @Tags     Organizational
// @Summary  全量设置某组织节点禁用的工具（仅超管；黑名单级联：禁用某节点=整棵子树隐藏）
// @Security ApiKeyAuth
// @accept   application/json
// @Produce  application/json
// @Param    data body setOrgToolBansReq true "组织节点ID与禁用工具key列表(空=全部可用)"
// @Success  200 {object} response.Response{msg=string} "设置成功"
// @Router   /org/setOrgToolBans [post]
func (a *org) SetOrgToolBans(c *gin.Context) {
	var req setOrgToolBansReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceOrganizational.SetOrgToolBans(c, req.OrgID, req.ToolKeys); err != nil {
		global.GVA_LOG.Error("设置组织工具开关失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("设置成功", c)
}

// GetOrgToolBans 获取组织直接设置的工具禁用清单
// @Tags     Organizational
// @Summary  获取某组织节点直接禁用的工具key清单（超管或可见该节点成员者，管理面板回显）
// @Security ApiKeyAuth
// @Produce  application/json
// @Param    orgID query uint true "组织节点ID"
// @Success  200 {object} response.Response{data=[]string,msg=string} "获取成功"
// @Router   /org/getOrgToolBans [get]
func (a *org) GetOrgToolBans(c *gin.Context) {
	orgID, err := strconv.ParseUint(c.Query("orgID"), 10, 64)
	if err != nil || orgID == 0 {
		response.FailWithMessage("orgID 无效", c)
		return
	}
	keys, err := serviceOrganizational.GetOrgToolBans(c, uint(orgID))
	if err != nil {
		global.GVA_LOG.Error("获取组织工具开关失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(keys, c)
}

// GetMyToolBans 获取当前登录组织被禁用的工具集合
// @Tags     Organizational
// @Summary  获取当前登录组织被禁用的工具key集合（级联；登录即可查，工作台过滤用）
// @Security ApiKeyAuth
// @Produce  application/json
// @Success  200 {object} response.Response{data=[]string,msg=string} "获取成功"
// @Router   /org/getMyToolBans [get]
func (a *org) GetMyToolBans(c *gin.Context) {
	keys, err := serviceOrganizational.GetMyToolBans(c)
	if err != nil {
		global.GVA_LOG.Error("获取工具禁用集合失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(keys, c)
}
