package api

import (
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var WxLogin = new(wxLogin)

type wxLogin struct{}

// WXLogin 微信登录
//	@Tags		WxLogin
//	@Summary	微信登录
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.WXLoginRequest								true	"微信登录请求"
//	@Success	200		{object}	response.Response{data=system.SysUser,msg=string}	"登录成功"
//	@Router		/org/wxLogin [post]
func (wx *wxLogin) WXLogin(c *gin.Context) {
	var req ReqModel.WXLoginRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	user, err := serviceOrganizational.WXLogin(req)
	if err != nil {
		global.GVA_LOG.Error("微信登录失败!", zap.Error(err))
		response.FailWithMessage("登录失败:"+err.Error(), c)
		return
	}
	response.OkWithData(user, c)
}

// BindWX 绑定微信
//	@Tags		WxLogin
//	@Summary	绑定微信
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.WXBindRequest			true	"微信绑定请求"
//	@Success	200		{object}	response.Response{msg=string}	"绑定成功"
//	@Router		/org/bindWX [post]
func (wx *wxLogin) BindWX(c *gin.Context) {
	var req ReqModel.WXBindRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = serviceOrganizational.BindWX(req)
	if err != nil {
		global.GVA_LOG.Error("微信绑定失败!", zap.Error(err))
		response.FailWithMessage("绑定失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("绑定成功", c)
}

// UnbindWX 解绑微信
//	@Tags		WxLogin
//	@Summary	解绑微信
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{msg=string}	"解绑成功"
//	@Router		/org/unbindWX [post]
func (wx *wxLogin) UnbindWX(c *gin.Context) {
	userId := sys_utils.GetUserID(c)

	err := serviceOrganizational.UnbindWX(userId)
	if err != nil {
		global.GVA_LOG.Error("微信解绑失败!", zap.Error(err))
		response.FailWithMessage("解绑失败:"+err.Error(), c)
		return
	}
	response.OkWithMessage("解绑成功", c)
}

// RegisterWithWX 微信注册
//	@Tags		WxLogin
//	@Summary	微信注册
//	@accept		application/json
//	@Produce	application/json
//	@Param		data	body		ReqModel.WXRegisterRequest							true	"微信注册请求"
//	@Success	200		{object}	response.Response{data=system.SysUser,msg=string}	"注册成功"
//	@Router		/org/registerWithWX [post]
func (wx *wxLogin) RegisterWithWX(c *gin.Context) {
	var req ReqModel.WXRegisterRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	user, err := serviceOrganizational.RegisterWithWX(req)
	if err != nil {
		global.GVA_LOG.Error("微信注册失败!", zap.Error(err))
		response.FailWithMessage("注册失败:"+err.Error(), c)
		return
	}
	response.OkWithData(user, c)
}

// GetWXUserInfo 获取微信用户信息
//	@Tags		WxLogin
//	@Summary	获取微信用户信息
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200
//	@Router		/org/getWXUserInfo [get]
func (wx *wxLogin) GetWXUserInfo(c *gin.Context) {
	userId := sys_utils.GetUserID(c)
	wxUser, err := serviceOrganizational.GetWXUserInfo(userId)
	if err != nil {
		global.GVA_LOG.Error("查询微信用户信息失败!", zap.Error(err))
		response.FailWithMessage("查询失败:"+err.Error(), c)
		return
	}
	response.OkWithData(wxUser, c)
}

// IsWXBound 检查是否已绑定微信
//	@Tags		WxLogin
//	@Summary	检查是否已绑定微信
//	@Security	ApiKeyAuth
//	@accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=bool,msg=string}	"查询成功"
//	@Router		/org/isWXBound [get]
func (wx *wxLogin) IsWXBound(c *gin.Context) {
	userId := sys_utils.GetUserID(c)

	isBound := serviceOrganizational.IsWXBound(userId)
	response.OkWithData(isBound, c)
}
