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

var PointTransaction = new(pointTransaction)

type pointTransaction struct{}

// GetPointTransactionList 获取积分变动记录列表
//
//	@Tags		PointTransaction
//	@Summary	获取积分变动记录列表
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	query		ReqModel.PointTransactionSearch							true	"分页获取积分变动记录列表"
//	@Success	200		{object}	response.Response{data=response.PageResult,msg=string}	"获取成功"
//	@Router		/org/getPointTransactionList [get]
func (pt *pointTransaction) GetPointTransactionList(c *gin.Context) {
	var pageInfo ReqModel.PointTransactionSearch
	err := c.ShouldBindQuery(&pageInfo)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	// 获取用户权限上下文
	claims, _ := sys_utils.GetClaims(c)

	// 根据用户权限确定可查看的组织范围
	var orgNodeID uint = 0
	if claims.AuthorityId >= 9990 {
		// 客户端用户只能查看自己组织的积分记录
		orgNodeID = sys_utils.GetOrgId(c)
	} else if !serviceOrganizational.IsSuperAdmin(c) {
		// 非超管(团队负责人等):只能查看自己权限范围内团队的记录(修复越权:原先 8881 可翻任意团队台账)。
		// 未指定团队时默认当前登录团队。
		target := sys_utils.GetOrgId(c)
		if pageInfo.OrgNodeId != nil && *pageInfo.OrgNodeId != 0 {
			target = *pageInfo.OrgNodeId
		}
		if !serviceOrganizational.CanViewMemberPoints(c, target) {
			response.FailWithMessage("无权查看该团队积分记录", c)
			return
		}
		orgNodeID = target
	}

	list, total, err := serviceOrganizational.GetPointTransactionInfoList(pageInfo, orgNodeID)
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

// AddPoints 给组织增加积分
//
//	@Tags		PointTransaction
//	@Summary	给组织增加积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.PointsRequest			true	"积分增加请求"
//	@Success	200		{object}	response.Response{msg=string}	"积分增加成功"
//	@Router		/org/addPoints [post]
func (pt *pointTransaction) AddPoints(c *gin.Context) {
	var req ReqModel.PointsRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = serviceOrganizational.AddPoints(req)
	if err != nil {
		global.GVA_LOG.Error("积分增加失败!", zap.Error(err))
		response.FailWithMessage("积分增加失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("积分增加成功", c)
}

// DeductPoints 从组织扣除积分
//
//	@Tags		PointTransaction
//	@Summary	从组织扣除积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.PointsRequest			true	"积分扣除请求"
//	@Success	200		{object}	response.Response{msg=string}	"积分扣除成功"
//	@Router		/org/deductPoints [post]
func (pt *pointTransaction) DeductPoints(c *gin.Context) {
	var req ReqModel.PointsRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = serviceOrganizational.DeductPoints(req)
	if err != nil {
		global.GVA_LOG.Error("积分扣除失败!", zap.Error(err))
		response.FailWithMessage("积分扣除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("积分扣除成功", c)
}

// SystemAddPoints 系统充值积分
//
//	@Tags		PointTransaction
//	@Summary	系统充值积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.SystemPointsRequest	true	"系统积分充值请求"
//	@Success	200		{object}	response.Response{msg=string}	"系统充值成功"
//	@Router		/org/systemAddPoints [post]
func (pt *pointTransaction) SystemAddPoints(c *gin.Context) {
	var req ReqModel.SystemPointsRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = serviceOrganizational.SystemAddPoints(req)
	if err != nil {
		global.GVA_LOG.Error("系统充值失败!", zap.Error(err))
		response.FailWithMessage("系统充值失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("系统充值成功", c)
}

// SystemRechargePoints 系统充值积分(别名)
//
//	@Tags		PointTransaction
//	@Summary	系统充值积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.SystemPointsRequest	true	"系统积分充值请求"
//	@Success	200		{object}	response.Response{msg=string}	"系统充值成功"
//	@Router		/org/systemRechargePoints [post]
func (pt *pointTransaction) SystemRechargePoints(c *gin.Context) {
	pt.SystemAddPoints(c)
}

// SystemDeductPoints 系统扣除积分
//
//	@Tags		PointTransaction
//	@Summary	系统扣除积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.SystemPointsRequest	true	"系统积分扣除请求"
//	@Success	200		{object}	response.Response{msg=string}	"系统扣除成功"
//	@Router		/org/systemDeductPoints [post]
func (pt *pointTransaction) SystemDeductPoints(c *gin.Context) {
	var req ReqModel.SystemPointsRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = serviceOrganizational.SystemDeductPoints(req)
	if err != nil {
		global.GVA_LOG.Error("系统扣除失败!", zap.Error(err))
		response.FailWithMessage("系统扣除失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("系统扣除成功", c)
}

// RechargePoints 充值积分(别名)
//
//	@Tags		PointTransaction
//	@Summary	充值积分
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.PointsRequest			true	"积分充值请求"
//	@Success	200		{object}	response.Response{msg=string}	"充值成功"
//	@Router		/org/rechargePoints [post]
func (pt *pointTransaction) RechargePoints(c *gin.Context) {
	pt.AddPoints(c)
}

// GetOrgPointsBalance 获取组织积分余额
//
//	@Tags		PointTransaction
//	@Summary	获取组织积分余额
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		orgNodeId	query		string									true	"组织节点ID"
//	@Success	200			{object}	response.Response{data=int,msg=string}	"查询成功"
//	@Router		/org/getOrgPointsBalance [get]
func (pt *pointTransaction) GetOrgPointsBalance(c *gin.Context) {
	orgNodeIdStr := c.Query("orgNodeId")
	// 参数缺省时回落当前登录组织,避免前端不传时误查到 0 号节点
	orgNodeId64, err := strconv.ParseUint(orgNodeIdStr, 10, 32)
	orgNodeId := uint(orgNodeId64)
	if orgNodeIdStr == "" {
		orgNodeId = sys_utils.GetOrgId(c)
	} else if err != nil {
		response.FailWithMessage("组织节点ID格式错误", c)
		return
	}

	// 归属闸门:非超管必须在其可见团队范围内,防越权枚举任意团队余额(修复 IDOR)。
	if !serviceOrganizational.CanViewMemberPoints(c, orgNodeId) {
		response.FailWithMessage("无权查看该团队积分余额", c)
		return
	}

	balance, err := serviceOrganizational.GetOrgPointsBalance(orgNodeId)
	if err != nil {
		global.GVA_LOG.Error("查询积分余额失败!", zap.Error(err))
		response.FailWithMessage("查询积分余额失败:"+err.Error(), c)
		return
	}
	response.OkWithData(balance, c)
}

// GetOrganizationPointBalance 获取组织积分余额(别名)
//
//	@Tags		PointTransaction
//	@Summary	获取组织积分余额
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		organizationId	query		string									true	"组织ID"
//	@Success	200				{object}	response.Response{data=int,msg=string}	"查询成功"
//	@Router		/org/getOrganizationPointBalance [get]
func (pt *pointTransaction) GetOrganizationPointBalance(c *gin.Context) {
	orgIdStr := c.Query("organizationId")
	// 参数缺省时回落当前登录组织
	orgId64, err := strconv.ParseUint(orgIdStr, 10, 32)
	orgId := uint(orgId64)
	if orgIdStr == "" {
		orgId = sys_utils.GetOrgId(c)
	} else if err != nil {
		response.FailWithMessage("组织ID格式错误", c)
		return
	}

	// 归属闸门:非超管必须在其可见团队范围内(修复 IDOR)。
	if !serviceOrganizational.CanViewMemberPoints(c, orgId) {
		response.FailWithMessage("无权查看该团队积分余额", c)
		return
	}

	balance, err := serviceOrganizational.GetOrgPointsBalance(orgId)
	if err != nil {
		global.GVA_LOG.Error("查询积分余额失败!", zap.Error(err))
		response.FailWithMessage("查询积分余额失败:"+err.Error(), c)
		return
	}
	response.OkWithData(balance, c)
}

// GetUserPointBalance 获取用户积分余额
//
//	@Tags		PointTransaction
//	@Summary	获取用户积分余额
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		userId	query		string									false	"用户ID(可选，不传则获取当前用户)"
//	@Success	200		{object}	response.Response{data=int,msg=string}	"查询成功"
//	@Router		/org/getUserPointBalance [get]
func (pt *pointTransaction) GetUserPointBalance(c *gin.Context) {
	// 获取当前用户的组织积分余额
	orgId := sys_utils.GetOrgId(c)

	balance, err := serviceOrganizational.GetOrgPointsBalance(orgId)
	if err != nil {
		global.GVA_LOG.Error("查询积分余额失败!", zap.Error(err))
		response.FailWithMessage("查询积分余额失败:"+err.Error(), c)
		return
	}
	response.OkWithData(balance, c)
}
