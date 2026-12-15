package initialize

import (
	"context"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	model "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/plugin-tool/utils"
	"go.uber.org/zap"
)

var retiredEnterpriseAPIPaths = []string{
	"/org/createTenant",
	"/org/getTenantList",
	"/org/getCurrentTenant",
	"/org/updateTenantStatus",
	"/org/getTenantMemberList",
	"/org/updateTenantMember",
}

func Api(ctx context.Context) {
	entities := []model.SysApi{{Path: "/org/createOrganizational", Description: "创建组织", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/deleteOrganizational", Description: "删除组织", ApiGroup: "组织架构", Method: "DELETE"}, {Path: "/org/updateOrganizational", Description: "更新组织", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/joinOrganizationalMember", Description: "添加组织成员", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/removeOrganizationalMember", Description: "移除组织成员", ApiGroup: "组织架构", Method: "DELETE"}, {Path: "/org/setOrganizationalMemberAuthority", Description: "设置组织成员权限", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/setNodeAdmin", Description: "设置节点管理员", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/changeLoginOrg", Description: "切换登录组织", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/syncAuthority", Description: "同步权限", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/setAuthorityLevel", Description: "设置权限等级", ApiGroup: "组织架构", Method: "PUT"}, {Path: "/org/addPoints", Description: "增加积分", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/deductPoints", Description: "扣除积分", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/rechargePoints", Description: "充值积分(别名)", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/systemAddPoints", Description: "系统充值积分", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/systemRechargePoints", Description: "系统充值积分(别名)", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/systemDeductPoints", Description: "系统扣除积分", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/setMemberPointsLimit", Description: "设置成员积分上限", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/resetMemberPointsUsed", Description: "重置成员已用积分", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/bindWX", Description: "绑定微信", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/unbindWX", Description: "解绑微信", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/getOrganizationalTree", Description: "获取组织树", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getOrganizationalMember", Description: "获取组织成员", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getUser", Description: "获取用户列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getUserLoginList", Description: "获取用户可登录节点列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getSysAuthorityList", Description: "获取系统权限列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getNodeAdminAuthorityList", Description: "获取节点管理员权限列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getPointTransactionList", Description: "获取积分变动记录列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getOrgPointsBalance", Description: "获取组织积分余额", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getOrganizationPointBalance", Description: "获取组织积分余额(别名)", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getUserPointBalance", Description: "获取用户积分余额", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getMemberPointsList", Description: "获取团队成员积分配额列表", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/getWXUserInfo", Description: "获取微信用户信息", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/isWXBound", Description: "检查是否已绑定微信", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/test", Description: "测试API", ApiGroup: "组织架构", Method: "GET"}, {Path: "/org/wxLogin", Description: "微信登录", ApiGroup: "组织架构", Method: "POST"}, {Path: "/org/registerWithWX", Description: "微信注册", ApiGroup: "组织架构", Method: "POST"},
		// 组织品牌(名称+Logo);getOrgBranding 走 JWT-only 路由组不过 casbin,无需注册
		{Path: "/org/setOrgBranding", Description: "设置组织品牌(名称+Logo)", ApiGroup: "组织架构", Method: "POST"},
		// 邀请注册相关API
		{Path: "/org/createOrgMember", Description: "直接创建员工账号并入职", ApiGroup: "组织架构", Method: "POST"},
		{Path: "/org/createInvite", Description: "创建团队邀请链接", ApiGroup: "组织架构", Method: "POST"},
		{Path: "/org/disableInvite", Description: "停用团队邀请链接", ApiGroup: "组织架构", Method: "POST"},
		{Path: "/org/getInviteList", Description: "获取团队邀请记录列表", ApiGroup: "组织架构", Method: "GET"},
		{Path: "/org/getInviteAuthorityList", Description: "获取邀请注册后代角色列表", ApiGroup: "组织架构", Method: "GET"},
		{Path: "/org/getInviteInfo", Description: "查看邀请信息(公开)", ApiGroup: "组织架构", Method: "GET"},
		{Path: "/org/registerByInvite", Description: "凭邀请码注册(公开)", ApiGroup: "组织架构", Method: "POST"},
		// 组织工具开关；getMyToolBans 走 JWT-only 路由组不过 casbin，无需注册
		{Path: "/org/getOrgToolBans", Description: "某组织直接禁用的工具清单", ApiGroup: "组织架构", Method: "GET"},
		{Path: "/org/setOrgToolBans", Description: "设置组织禁用工具清单", ApiGroup: "组织架构", Method: "POST"},
		// 第三方接口按次计费配置
		{Path: "/org/getApiCallPriceList", Description: "获取接口计价列表", ApiGroup: "组织架构", Method: "GET"},
		{Path: "/org/upsertApiCallPrice", Description: "新增/更新接口计价", ApiGroup: "组织架构", Method: "POST"},
		{Path: "/org/deleteApiCallPrice", Description: "删除接口计价", ApiGroup: "组织架构", Method: "POST"},
		{Path: "/org/syncApiCallCatalog", Description: "同步接口目录到计价表", ApiGroup: "组织架构", Method: "POST"},
	}
	utils.RegisterApis(entities...)
	if err := global.GVA_DB.WithContext(ctx).
		Where("path IN ?", retiredEnterpriseAPIPaths).
		Delete(&model.SysApi{}).Error; err != nil {
		zap.L().Error("清理已下线的企业管理 API 元数据失败", zap.Error(err))
	}
}
