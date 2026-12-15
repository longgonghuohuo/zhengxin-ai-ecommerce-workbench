package api

import (
	"strconv"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// GetMemberPointsList 获取团队成员积分配额列表
//	@Tags		PointTransaction
//	@Summary	获取团队成员积分配额列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		orgNodeId	query		uint											true	"组织节点ID"
//	@Success	200			{object}	response.Response{data=interface{},msg=string}	"获取成功"
//	@Router		/org/getMemberPointsList [get]
func (pt *pointTransaction) GetMemberPointsList(c *gin.Context) {
	orgNodeId, err := strconv.ParseUint(c.Query("orgNodeId"), 10, 64)
	if err != nil || orgNodeId == 0 {
		response.FailWithMessage("组织节点ID无效", c)
		return
	}

	// 归属校验(修复审查 IDOR):非超管必须在其团队范围内,杜绝跨团队枚举成员姓名/角色/配额
	if !serviceOrganizational.CanViewMemberPoints(c, uint(orgNodeId)) {
		response.FailWithMessage("无权查看该团队成员配额", c)
		return
	}

	list, err := serviceOrganizational.GetMemberPointsList(uint(orgNodeId))
	if err != nil {
		global.GVA_LOG.Error("获取成员积分配额失败!", zap.Error(err))
		response.FailWithMessage("获取成员积分配额失败:"+err.Error(), c)
		return
	}
	response.OkWithData(list, c)
}

// SetMemberPointsLimit 设置成员积分上限
//	@Tags		PointTransaction
//	@Summary	设置成员个人积分消耗上限(0=不限)
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.SetMemberPointsLimitRequest	true	"成员积分上限"
//	@Success	200		{object}	response.Response{msg=string}			"设置成功"
//	@Router		/org/setMemberPointsLimit [post]
func (pt *pointTransaction) SetMemberPointsLimit(c *gin.Context) {
	var req ReqModel.SetMemberPointsLimitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 写权限闸门(修复审查 IDOR):非超管必须是该团队的管理员,且 userId 确为本团队成员
	if !serviceOrganizational.CanManageMemberPoints(c, req.OrgNodeId) {
		response.FailWithMessage("无权管理该团队成员配额", c)
		return
	}
	if !serviceOrganizational.IsNodeMember(req.OrgNodeId, req.UserId) {
		response.FailWithMessage("该用户不是此团队成员", c)
		return
	}

	if err := serviceOrganizational.SetMemberPointsLimit(req.OrgNodeId, req.UserId, req.PointsLimit); err != nil {
		global.GVA_LOG.Error("设置成员积分上限失败!", zap.Error(err))
		response.FailWithMessage("设置成员积分上限失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("设置成功", c)
}

// ResetMemberPointsUsed 重置成员已用积分
//	@Tags		PointTransaction
//	@Summary	重置成员已用积分为0
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.ResetMemberPointsUsedRequest	true	"成员信息"
//	@Success	200		{object}	response.Response{msg=string}			"重置成功"
//	@Router		/org/resetMemberPointsUsed [post]
func (pt *pointTransaction) ResetMemberPointsUsed(c *gin.Context) {
	var req ReqModel.ResetMemberPointsUsedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 写权限闸门(修复审查 IDOR):非超管必须是该团队的管理员
	if !serviceOrganizational.CanManageMemberPoints(c, req.OrgNodeId) {
		response.FailWithMessage("无权管理该团队成员配额", c)
		return
	}

	if err := serviceOrganizational.ResetMemberPointsUsed(req.OrgNodeId, req.UserId); err != nil {
		global.GVA_LOG.Error("重置成员已用积分失败!", zap.Error(err))
		response.FailWithMessage("重置成员已用积分失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("重置成功", c)
}
