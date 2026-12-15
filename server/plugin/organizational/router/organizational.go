package router

import (
	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/middleware"
)

var Organizational = new(org)

type org struct{}

// Init 初始化 组织架构 路由信息
// jwtOnly: 仅 JWT 登录校验、不过 casbin 的路由组,用于组织品牌等全员可读接口,
// 避免自定义角色因缺 casbin 规则而 403。
func (r *org) Init(public *gin.RouterGroup, private *gin.RouterGroup, jwtOnly *gin.RouterGroup) {
	{
		group := private.Group("org").Use(middleware.OperationRecord())
		group.PUT("syncAuthority", apiOrganizational.SyncAuthority)                                       // 同步系统角色
		group.PUT("setAuthorityLevel", apiOrganizational.SetAuthorityLevel)                               // 设置角色权限
		group.POST("createOrganizational", apiOrganizational.CreateOrganizational)                        // 创建组织
		group.DELETE("deleteOrganizational", apiOrganizational.DeleteOrganizational)                      // 删除组织
		group.PUT("updateOrganizational", apiOrganizational.UpdateOrganizational)                         // 更新组织
		group.POST("setOrgBranding", apiOrganizational.SetOrgBranding)                                    // 设置组织品牌(名称+Logo,仅超管,API内二次校验)
		group.POST("joinOrganizationalMember", apiOrganizational.JoinOrganizationalMember)                // 添加组织成员
		group.DELETE("removeOrganizationalMember", apiOrganizational.RemoveOrganizationalMember)          // 移除组织成员
		group.PUT("setOrganizationalMemberAuthority", apiOrganizational.SetOrganizationalMemberAuthority) // 设置组织成员角色
		group.PUT("changeLoginOrg", apiOrganizational.ChangeLoginOrg)                                     // 切换登录组织
		group.PUT("setNodeAdmin", apiOrganizational.SetNodeAdmin)                                         // 设置节点管理员

		// 积分管理相关路由
		group.POST("addPoints", apiPointTransaction.AddPoints)                       // 增加积分
		group.POST("deductPoints", apiPointTransaction.DeductPoints)                 // 扣除积分
		group.POST("rechargePoints", apiPointTransaction.RechargePoints)             // 充值积分(别名)
		group.POST("systemAddPoints", apiPointTransaction.SystemAddPoints)           // 系统充值积分
		group.POST("systemRechargePoints", apiPointTransaction.SystemRechargePoints) // 系统充值积分(别名)
		group.POST("systemDeductPoints", apiPointTransaction.SystemDeductPoints)     // 系统扣除积分

		// 成员个人配额(团队共享池 + 每人上限)
		group.POST("setMemberPointsLimit", apiPointTransaction.SetMemberPointsLimit)   // 设置成员积分上限
		group.POST("resetMemberPointsUsed", apiPointTransaction.ResetMemberPointsUsed) // 重置成员已用积分

		// 组织工具开关(工作台工具入口黑名单,仅超管,service 内二次校验)
		group.POST("setOrgToolBans", apiOrganizational.SetOrgToolBans) // 设置组织禁用工具清单

		// 邀请注册相关路由(团队负责人/超管)
		group.POST("createOrgMember", apiInvite.CreateOrgMember) // 直接创建员工账号并入职
		group.POST("createInvite", apiInvite.CreateInvite)       // 创建邀请链接
		group.POST("disableInvite", apiInvite.DisableInvite)     // 停用邀请链接

		// 微信登录相关路由
		group.POST("bindWX", apiWxLogin.BindWX)     // 绑定微信
		group.POST("unbindWX", apiWxLogin.UnbindWX) // 解绑微信

		// 第三方接口按次计费配置(平台级,仅超管)
		group.POST("upsertApiCallPrice", apiApiCallPrice.UpsertApiCallPrice) // 新增/更新接口计价
		group.POST("deleteApiCallPrice", apiApiCallPrice.DeleteApiCallPrice) // 删除接口计价
		group.POST("syncApiCallCatalog", apiApiCallPrice.SyncApiCallCatalog) // 同步接口目录到计价表

	}
	{
		group := private.Group("org")
		group.GET("getSysAuthorityList", apiOrganizational.GetSysAuthorityList)             // 获取系统角色列表
		group.GET("getOrganizationalTree", apiOrganizational.GetOrganizationalTree)         // 获取组织树terr
		group.GET("getOrganizationalMember", apiOrganizational.GetOrganizationalMember)     // 获取组织成员
		group.GET("getUser", apiOrganizational.GetUser)                                     // 获取用户列表
		group.GET("getNodeAdminAuthorityList", apiOrganizational.GetNodeAdminAuthorityList) // 获取节点管理员角色列表
		group.GET("getInviteAuthorityList", apiOrganizational.GetInviteAuthorityList)       // 获取邀请注册后代角色列表
		group.GET("getUserLoginList", apiOrganizational.GetUserLoginList)                   // 获取用户可登录节点列表

		// 积分管理相关路由
		group.GET("getPointTransactionList", apiPointTransaction.GetPointTransactionList)         // 获取积分变动记录列表
		group.GET("getOrgPointsBalance", apiPointTransaction.GetOrgPointsBalance)                 // 获取组织积分余额
		group.GET("getOrganizationPointBalance", apiPointTransaction.GetOrganizationPointBalance) // 获取组织积分余额(别名)
		group.GET("getUserPointBalance", apiPointTransaction.GetUserPointBalance)                 // 获取用户积分余额
		group.GET("getMemberPointsList", apiPointTransaction.GetMemberPointsList)                 // 获取团队成员积分配额列表

		// 邀请注册相关路由
		group.GET("getInviteList", apiInvite.GetInviteList) // 获取团队邀请记录列表

		// 组织工具开关
		group.GET("getOrgToolBans", apiOrganizational.GetOrgToolBans) // 某组织直接禁用的工具清单(管理面板回显)

		// 微信登录相关路由
		group.GET("getWXUserInfo", apiWxLogin.GetWXUserInfo) // 获取微信用户信息
		group.GET("isWXBound", apiWxLogin.IsWXBound)         // 检查是否已绑定微信

		// 第三方接口按次计费配置
		group.GET("getApiCallPriceList", apiApiCallPrice.GetApiCallPriceList) // 获取接口计价列表

	}
	{
		group := jwtOnly.Group("org")
		group.GET("getOrgBranding", apiOrganizational.GetOrgBranding) // 获取当前组织品牌(登录即可,侧栏/顶栏全员展示)
		group.GET("getMyToolBans", apiOrganizational.GetMyToolBans)   // 当前组织禁用工具集合(级联,登录即可,工作台过滤用)
	}
	{
		group := public.Group("org")
		group.GET("test", apiOrganizational.GetOrganizationalPublic) // 组织架构开放接口

		// 微信登录公共接口
		group.POST("wxLogin", apiWxLogin.WXLogin)               // 微信登录
		group.POST("registerWithWX", apiWxLogin.RegisterWithWX) // 微信注册

		// 邀请注册公共接口(凭邀请码,无需登录)
		group.GET("getInviteInfo", apiInvite.GetInviteInfo)        // 查看邀请信息
		group.POST("registerByInvite", apiInvite.RegisterByInvite) // 凭邀请码注册
	}
}
