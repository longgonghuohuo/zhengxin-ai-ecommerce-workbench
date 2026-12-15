package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var Invite = new(invite)

type invite struct{}

// CreateOrgMember 企业管理员直接为本企业创建员工账号
//
//	@Tags		OrgInvite
//	@Summary	直接创建员工账号并入职
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.CreateOrgMemberRequest	true	"员工信息"
//	@Success	200		{object}	response.Response{msg=string}	"创建成功"
//	@Router		/org/createOrgMember [post]
func (i *invite) CreateOrgMember(c *gin.Context) {
	var req ReqModel.CreateOrgMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if err := ensureCanAssignRole(c, req.OrgNodeId, req.AuthorityId, "仅团队负责人可添加员工"); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	operatorID := sys_utils.GetUserID(c)
	if err := serviceInvite.CreateMember(c.Request.Context(), req, operatorID); err != nil {
		global.GVA_LOG.Error("创建员工账号失败", zap.Error(err),
			zap.Uint("orgNodeID", req.OrgNodeId), zap.Uint("authorityID", req.AuthorityId), zap.Uint("operatorID", operatorID))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("员工账号已创建", c)
}

// CreateInvite 创建团队邀请链接
//
//	@Tags		OrgInvite
//	@Summary	创建团队邀请链接(超管或团队负责人)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.CreateInviteRequest					true	"邀请配置"
//	@Success	200		{object}	response.Response{data=interface{},msg=string}	"创建成功"
//	@Router		/org/createInvite [post]
func (i *invite) CreateInvite(c *gin.Context) {
	var req ReqModel.CreateInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	if err := ensureCanInviteRole(c, req.OrgNodeId, req.AuthorityId); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	inviteRecord, err := serviceOrganizational.CreateInvite(req, sys_utils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("创建邀请失败!", zap.Error(err))
		response.FailWithMessage("创建邀请失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(inviteRecord, "创建成功", c)
}

// GetInviteList 获取团队邀请记录列表
//
//	@Tags		OrgInvite
//	@Summary	获取团队邀请记录列表(超管或团队负责人)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		orgNodeId	query		uint											true	"团队节点ID"
//	@Success	200			{object}	response.Response{data=interface{},msg=string}	"获取成功"
//	@Router		/org/getInviteList [get]
func (i *invite) GetInviteList(c *gin.Context) {
	orgNodeId, err := strconv.ParseUint(c.Query("orgNodeId"), 10, 64)
	if err != nil || orgNodeId == 0 {
		response.FailWithMessage("团队节点ID无效", c)
		return
	}
	if !serviceOrganizational.CanManageOrgNode(c, uint(orgNodeId)) {
		response.FailWithMessage("无权查看该团队邀请记录", c)
		return
	}

	list, err := serviceOrganizational.GetInviteList(uint(orgNodeId))
	if err != nil {
		global.GVA_LOG.Error("获取邀请列表失败!", zap.Error(err))
		response.FailWithMessage("获取邀请列表失败:"+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// DisableInvite 停用邀请链接
//
//	@Tags		OrgInvite
//	@Summary	停用邀请链接(超管或团队负责人)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.DisableInviteRequest	true	"邀请记录ID"
//	@Success	200		{object}	response.Response{msg=string}	"停用成功"
//	@Router		/org/disableInvite [post]
func (i *invite) DisableInvite(c *gin.Context) {
	var req ReqModel.DisableInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	inviteRecord, err := serviceOrganizational.GetInviteByID(req.ID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if inviteRecord.OrgNodeId == nil || !serviceOrganizational.CanManageOrgNode(c, *inviteRecord.OrgNodeId) {
		response.FailWithMessage("无权操作该邀请", c)
		return
	}

	if err := serviceOrganizational.DisableInvite(req.ID); err != nil {
		global.GVA_LOG.Error("停用邀请失败!", zap.Error(err))
		response.FailWithMessage("停用邀请失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("停用成功", c)
}

// GetInviteInfo 查看邀请信息(公开)
//
//	@Tags		OrgInvite
//	@Summary	凭邀请码查看团队信息与可用性(公开接口,供注册页展示)
//	@accept		application/json
//	@Produce	application/json
//	@Param		code	query		string											true	"邀请码"
//	@Success	200		{object}	response.Response{data=interface{},msg=string}	"获取成功"
//	@Router		/org/getInviteInfo [get]
func (i *invite) GetInviteInfo(c *gin.Context) {
	code := c.Query("code")
	if code == "" {
		response.FailWithMessage("缺少邀请码", c)
		return
	}
	info, err := serviceOrganizational.GetInviteInfo(code)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(info, c)
}

// RegisterByInvite 凭邀请码注册(公开)
//
//	@Tags		OrgInvite
//	@Summary	凭邀请码注册新用户并加入团队(公开接口)
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.RegisterByInviteRequest	true	"注册信息"
//	@Success	200		{object}	response.Response{msg=string}		"注册成功"
//	@Router		/org/registerByInvite [post]
func (i *invite) RegisterByInvite(c *gin.Context) {
	var req ReqModel.RegisterByInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err := serviceOrganizational.RegisterByInvite(req); err != nil {
		global.GVA_LOG.Error("邀请注册失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("注册成功,请使用新账号登录", c)
}
