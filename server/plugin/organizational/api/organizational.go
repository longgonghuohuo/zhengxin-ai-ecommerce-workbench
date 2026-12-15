package api

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/common/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	resModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"
	"go.uber.org/zap"
)

var Organizational = new(org)

type org struct{}

// ensureCurrentTenantOrg 校验目标节点属于当前企业。
// 平台超管(888)是跨企业运营方,需要在一个页面里进任意客户企业建部门/加人,故只校验节点确实
// 挂在某个企业下(仍拦住孤儿节点),不校验是否等于自己的企业;普通角色的租户隔离不变。
func ensureCurrentTenantOrg(c *gin.Context, orgID uint) error {
	if orgID == 0 {
		return fmt.Errorf("缺少组织上下文")
	}
	platformAdmin := serviceOrganizational.IsSuperAdmin(c)
	if !platformAdmin && sys_utils.GetTenantId(c) == 0 {
		return fmt.Errorf("缺少企业上下文")
	}
	tenantID, err := serviceTenant.ResolveTenantID(global.GVA_DB, orgID)
	if err != nil {
		return err
	}
	if platformAdmin {
		return nil
	}
	if tenantID != sys_utils.GetTenantId(c) {
		return fmt.Errorf("目标组织不属于当前企业")
	}
	return nil
}

// ensureCanAssignRole 分配角色的三道闸,给「邀请注册 / 改成员角色」共用:
// ① 任何人不得铸造平台超管;② 必须是该节点(含祖先继承)的管理员;
// ③ 非超管只能分配自己可支配范围内的角色。
// 返回非 nil 即应拒绝,错误文案可直接回给前端。
func ensureCanAssignRole(c *gin.Context, orgNodeID, authorityID uint, denyMsg string) error {
	if authorityID == 888 {
		return fmt.Errorf("不允许分配超级管理员角色")
	}
	if !serviceOrganizational.CanManageOrgNode(c, orgNodeID) {
		return fmt.Errorf("%s", denyMsg)
	}
	if serviceOrganizational.IsSuperAdmin(c) {
		return nil
	}
	list, err := serviceOrganizational.GetNodeAdminAuthorityList(sys_utils.GetUserID(c), orgNodeID)
	if err != nil {
		return fmt.Errorf("获取可分配角色失败: %w", err)
	}
	// 空列表和「选的角色超范围」是两种病:前者是平台侧没在「角色权限设置」给角色配
	// 数据等级,后者才是真越级。混在一个文案里,排障时会往错误的方向找(实测踩过)
	if len(list) == 0 {
		return fmt.Errorf("暂无可分配角色:请联系平台管理员在「角色权限设置」为角色配置数据等级")
	}
	for _, item := range list {
		if item != nil && item.AuthorityId != nil && *item.AuthorityId == authorityID {
			return nil
		}
	}
	return fmt.Errorf("该角色超出你的可分配等级范围,请从下拉列表中选择角色")
}

// ensureCanInviteRole 邀请专用角色闸门。节点管理权与角色树后代关系缺一不可。
func ensureCanInviteRole(c *gin.Context, orgNodeID, authorityID uint) error {
	if !serviceOrganizational.CanManageOrgNode(c, orgNodeID) {
		return fmt.Errorf("仅团队负责人可邀请成员")
	}
	allowed, err := serviceOrganizational.CanInviteAuthority(sys_utils.GetUserAuthorityId(c), authorityID)
	if err != nil {
		return fmt.Errorf("获取可邀请角色失败: %w", err)
	}
	if !allowed {
		return fmt.Errorf("只能邀请成为当前角色的子角色或更深层后代角色")
	}
	return nil
}

// GetOrganizationalPublic 不需要鉴权的组织架构接口
//
//	@Tags		Organizational
//	@Summary	不需要鉴权的组织架构接口
//	@Accept		application/json
//	@Produce	application/json
//	@Success	200	{object}	response.Response{data=object,msg=string}	"获取成功"
//	@Router		/org/getOrganizationalPublic [get]
func (a *org) GetOrganizationalPublic(c *gin.Context) {
	// err := permission.Init()
	var app = new(permission.Service)

	data := app.Test()
	response.OkWithDetailed(gin.H{
		"data": data,
		"err":  "err",
	}, "获取成功", c)
}

// SyncAuthority 同步系统角色
//
//	@Tags			Organizational
//	@Summary		同步系统角色
//	@Description	同步系统角色到组织架构权限系统
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{msg=string}	"同步成功"
//	@Failure		500	{object}	response.Response{msg=string}	"同步失败"
//	@Router			/org/syncAuthority [post]
func (a *org) SyncAuthority(c *gin.Context) {
	err := serviceOrganizational.SyncAuthority()
	if err != nil {
		global.GVA_LOG.Error("同步失败!", zap.Error(err))
		response.FailWithMessage("同步失败", c)
	} else {
		response.Ok(c)
	}
}

// GetSysAuthorityList 获取系统角色列表
//
//	@Tags			Organizational
//	@Summary		获取系统角色列表
//	@Description	获取系统中所有可用的角色列表
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{data=[]system.SysAuthority,msg=string}	"获取成功"
//	@Failure		500	{object}	response.Response{msg=string}								"获取失败"
//	@Router			/org/getSysAuthorityList [get]
func (a *org) GetSysAuthorityList(c *gin.Context) {
	res, err := serviceOrganizational.GetSysAuthorityList()
	if err != nil {
		global.GVA_LOG.Error("获取失败!", zap.Error(err))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithDetailed(res, "获取成功", c)
	}
}

// GetInviteAuthorityList 获取当前角色可用于邀请注册的全部后代角色
//
//	@Tags			Organizational
//	@Summary		获取邀请注册可选角色
//	@Description	仅返回当前登录角色的子角色、孙角色及更深层后代角色
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			orgNodeId	query		uint	true	"团队节点ID"
//	@Success		200			{object}	response.Response{data=[]system.SysAuthority,msg=string}	"获取成功"
//	@Failure		400			{object}	response.Response{msg=string}	"无权管理团队"
//	@Router			/org/getInviteAuthorityList [get]
func (a *org) GetInviteAuthorityList(c *gin.Context) {
	orgNodeID, err := strconv.ParseUint(c.Query("orgNodeId"), 10, 64)
	if err != nil || orgNodeID == 0 {
		response.FailWithMessage("团队节点ID无效", c)
		return
	}
	if !serviceOrganizational.CanManageOrgNode(c, uint(orgNodeID)) {
		response.FailWithMessage("仅团队负责人可查看邀请角色", c)
		return
	}
	list, err := serviceOrganizational.GetInviteDescendantAuthorityList(sys_utils.GetUserAuthorityId(c))
	if err != nil {
		global.GVA_LOG.Error("获取邀请角色失败", zap.Error(err),
			zap.Uint("orgNodeID", uint(orgNodeID)), zap.Uint("userID", sys_utils.GetUserID(c)))
		response.FailWithMessage("获取邀请角色失败:"+err.Error(), c)
		return
	}
	response.OkWithDetailed(list, "获取成功", c)
}

// SetAuthorityLevel 设置角色权限等级
//
//	@Tags			Organizational
//	@Summary		设置角色权限等级
//	@Description	设置指定角色的权限等级
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.SetAuthorityLevel		true	"角色权限等级设置参数"
//	@Success		200		{object}	response.Response{msg=string}	"设置成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"设置失败"
//	@Router			/org/setAuthorityLevel [post]
func (a *org) SetAuthorityLevel(c *gin.Context) {
	var req ReqModel.SetAuthorityLevel
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	err := serviceOrganizational.SetAuthorityLevel(*req.AuthorityId, *req.Level)
	if err != nil {
		global.GVA_LOG.Error("设置失败!", zap.Error(err))
		response.FailWithMessage("设置失败", c)
	} else {
		response.Ok(c)
	}
}

// GetOrganizationalTree 获取组织架构树
//
//	@Tags			Organizational
//	@Summary		获取组织架构树
//	@Description	获取当前用户可见的组织架构树形结构
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{data=[]model.Organizational,msg=string}	"获取成功"
//	@Failure		500	{object}	response.Response{msg=string}								"获取失败"
//	@Router			/org/getOrganizationalTree [get]
func (a *org) GetOrganizationalTree(c *gin.Context) {
	orgid := sys_utils.GetOrgId(c)
	userid := sys_utils.GetUserID(c)
	res, err := serviceOrganizational.GetOrganizationalTree(orgid, userid, serviceOrganizational.IsSuperAdmin(c))
	if err != nil {
		global.GVA_LOG.Error("获取组织架构树失败", zap.Error(err),
			zap.Uint("orgID", orgid), zap.Uint("userID", userid))
		response.FailWithMessage("获取失败", c)
	} else {
		response.OkWithDetailed(res, "获取成功", c)
	}
}

// CreateOrganizational 创建组织
//
//	@Tags			Organizational
//	@Summary		创建组织
//	@Description	创建新的组织节点
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.Organizational			true	"组织创建参数"
//	@Success		200		{object}	response.Response{msg=string}	"创建成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"创建失败"
//	@Router			/org/createOrganizational [post]
func (a *org) CreateOrganizational(c *gin.Context) {
	var req ReqModel.Organizational
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if req.ParentID == nil || req.Type == nil {
		response.FailWithMessage("上级组织和组织类型不能为空", c)
		return
	}
	if *req.ParentID == 0 {
		if *req.Type != 1 {
			response.FailWithMessage("根组织类型必须为公司", c)
			return
		}
		if !serviceOrganizational.IsSuperAdmin(c) {
			response.FailWithMessage("仅平台管理员可添加根公司", c)
			return
		}
	} else {
		if err := ensureCurrentTenantOrg(c, *req.ParentID); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}

	err := serviceOrganizational.CreateOrganizational(&model.Organizational{
		Name:     req.Name,
		ParentID: *req.ParentID,
		Sort:     req.Sort,
		Status:   req.Status,
		Type:     req.Type,
	})
	if err != nil {
		global.GVA_LOG.Error("创建组织失败", zap.Error(err),
			zap.Uint("parentID", *req.ParentID), zap.Int("type", *req.Type))
		response.FailWithMessage("创建失败", c)
	} else {
		response.Ok(c)
	}
}

// DeleteOrganizational 删除组织
//
//	@Tags			Organizational
//	@Summary		删除组织
//	@Description	删除指定的组织节点
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			ID	query		string							true	"组织ID"
//	@Success		200	{object}	response.Response{msg=string}	"删除成功"
//	@Failure		400	{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500	{object}	response.Response{msg=string}	"删除失败"
//	@Router			/org/deleteOrganizational [delete]
func (a *org) DeleteOrganizational(c *gin.Context) {
	OrgId := c.Query("ID")
	if OrgId == "" {
		response.FailWithMessage("参数错误", c)
		return
	}
	orgID, parseErr := strconv.ParseUint(OrgId, 10, 64)
	if parseErr != nil || orgID == 0 {
		response.FailWithMessage("组织ID不合法", c)
		return
	}
	if err := ensureCurrentTenantOrg(c, uint(orgID)); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err := serviceOrganizational.DeleteOrganizational(OrgId)
	if err != nil {
		global.GVA_LOG.Error("删除失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// UpdateOrganizational 更新组织
//
//	@Tags			Organizational
//	@Summary		更新组织
//	@Description	更新指定组织的信息
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.Organizational			true	"组织更新参数"
//	@Success		200		{object}	response.Response{msg=string}	"更新成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"更新失败"
//	@Router			/org/updateOrganizational [put]
func (a *org) UpdateOrganizational(c *gin.Context) {
	var req ReqModel.Organizational
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if req.ID == nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	if err := ensureCurrentTenantOrg(c, *req.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if req.ParentID != nil && *req.ParentID != 0 {
		if err := ensureCurrentTenantOrg(c, *req.ParentID); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}
	if req.ParentID != nil && *req.ID == *req.ParentID {
		response.FailWithMessage("上级节点不是能当前节点", c)
		return
	}

	err := serviceOrganizational.UpdateOrganizational(&req)
	if err != nil {
		global.GVA_LOG.Error("更新失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// SetOrgBranding 设置组织品牌
//
//	@Tags			Organizational
//	@Summary		设置组织品牌(名称+Logo+启用开关)
//	@Description	仅平台管理员可操作;logo 传空字符串表示清除;enabled 控制品牌是否生效
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.SetOrgBranding			true	"品牌设置参数"
//	@Success		200		{object}	response.Response{msg=string}	"设置成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"设置失败"
//	@Router			/org/setOrgBranding [post]
func (a *org) SetOrgBranding(c *gin.Context) {
	if !serviceOrganizational.IsSuperAdmin(c) {
		response.FailWithMessage("仅平台管理员可设置组织品牌", c)
		return
	}
	var req ReqModel.SetOrgBranding
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if err := serviceOrganizational.SetOrgBranding(&req); err != nil {
		global.GVA_LOG.Error("设置组织品牌失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("设置成功", c)
}

// GetOrgBranding 获取当前组织品牌
//
//	@Tags			Organizational
//	@Summary		获取当前登录组织的品牌(名称+Logo)
//	@Description	本组织未启用品牌时回落顶级公司节点;顶级也未启用时返回空字段,前端使用系统默认品牌
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{data=resModel.OrgBranding,msg=string}	"获取成功"
//	@Router			/org/getOrgBranding [get]
func (a *org) GetOrgBranding(c *gin.Context) {
	var res resModel.OrgBranding = serviceOrganizational.GetOrgBranding(sys_utils.GetOrgId(c))
	response.OkWithDetailed(res, "获取成功", c)
}

// GetOrganizationalMember 获取组织成员(分页)
//
//	@Tags			Organizational
//	@Summary		获取组织成员列表
//	@Description	分页获取指定组织的成员列表
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			ID			query		uint																											true	"组织ID"
//	@Param			page		query		int																												false	"页码"	default(1)
//	@Param			pageSize	query		int																												false	"每页数量"	default(10)
//	@Success		200			{object}	response.Response{data=object{list=[]model.OrgOrganizationalUser,total=int64,page=int,pageSize=int},msg=string}	"获取成功"
//	@Failure		400			{object}	response.Response{msg=string}																					"参数错误"
//	@Failure		500			{object}	response.Response{msg=string}																					"获取失败"
//	@Router			/org/getOrganizationalMember [get]
func (a *org) GetOrganizationalMember(c *gin.Context) {
	var req ReqModel.OrganizationalSearch
	if err := c.ShouldBindQuery(&req); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}

	// 设置默认分页值
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}
	if sys_utils.GetUserAuthorityId(c) != 888 {
		if err := ensureCurrentTenantOrg(c, req.ID); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	}

	total, list, err := serviceOrganizational.GetOrganizationalMember(
		req.ID,
		sys_utils.GetUserID(c),
		sys_utils.GetOrgId(c),
		req.Page,
		req.PageSize,
		sys_utils.GetUserAuthorityId(c) == 888,
	)
	if err != nil {
		global.GVA_LOG.Error("获取失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 顺带下发「当前用户对该节点有无管理权」。前端原来自己捞全量成员找自己那行的 is_admin,
	// 那种算法不认祖先继承 —— 企业老板的 is_admin 挂在根公司,点开子部门就被判成无权限,
	// 管理入口全被藏起来。改由后端用与写接口同一个判定(CanManageOrgNode)下发,口径一致。
	response.OkWithDetailed(gin.H{
		"list":      list,
		"total":     total,
		"page":      req.Page,
		"pageSize":  req.PageSize,
		"canManage": serviceOrganizational.CanManageOrgNode(c, req.ID),
	}, "获取成功", c)
}

// GetUser 获取所有用户
//
//	@Tags			Organizational
//	@Summary		获取所有用户列表
//	@Description	获取系统中所有用户的列表
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{data=[]system.SysUser,msg=string}	"获取成功"
//	@Failure		500	{object}	response.Response{msg=string}						"获取失败"
//	@Router			/org/getUser [get]
func (a *org) GetUser(c *gin.Context) {
	res, err := serviceOrganizational.GetUser(sys_utils.GetTenantId(c))
	if err != nil {
		global.GVA_LOG.Error("获取失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(res, "获取成功", c)
}

// JoinOrganizationalMember 添加组织成员
//
//	@Tags			Organizational
//	@Summary		添加组织成员
//	@Description	将用户添加到指定组织
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.JoinOrganizationalMember	true	"添加成员参数"
//	@Success		200		{object}	response.Response{msg=string}		"添加成功"
//	@Failure		400		{object}	response.Response{msg=string}		"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}		"添加失败"
//	@Router			/org/joinOrganizationalMember [post]
func (a *org) JoinOrganizationalMember(c *gin.Context) {
	var req ReqModel.JoinOrganizationalMember
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if err := ensureCurrentTenantOrg(c, req.OrgId); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 只有租户级校验不够:同企业内任意 8881 都能对任意节点加人,
	// 部门负责人可借此把自己塞进根节点提权。必须再过一道节点级闸门。
	if !serviceOrganizational.CanManageOrgNode(c, req.OrgId) {
		response.FailWithMessage("仅本节点管理员可添加成员", c)
		return
	}
	err := serviceOrganizational.JoinOrganizationalMember(req.UserIds, req.OrgId)
	if err != nil {
		global.GVA_LOG.Error("添加组织成员失败", zap.Error(err),
			zap.Uint("orgID", req.OrgId), zap.Any("userIDs", req.UserIds))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// RemoveOrganizationalMember 移除组织成员
//
//	@Tags			Organizational
//	@Summary		移除组织成员
//	@Description	从指定组织中移除用户
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.JoinOrganizationalMember	true	"移除成员参数"
//	@Success		200		{object}	response.Response{msg=string}		"移除成功"
//	@Failure		400		{object}	response.Response{msg=string}		"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}		"移除失败"
//	@Router			/org/removeOrganizationalMember [delete]
func (a *org) RemoveOrganizationalMember(c *gin.Context) {
	var req ReqModel.JoinOrganizationalMember
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if err := ensureCurrentTenantOrg(c, req.OrgId); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 同上:缺节点级闸门时,部门负责人可把企业老板从根节点移除
	if !serviceOrganizational.CanManageOrgNode(c, req.OrgId) {
		response.FailWithMessage("仅本节点管理员可移除成员", c)
		return
	}
	err := serviceOrganizational.RemoveOrganizationalMember(req.UserIds, req.OrgId)
	if err != nil {
		global.GVA_LOG.Error("移除组织成员失败", zap.Error(err),
			zap.Uint("orgID", req.OrgId), zap.Any("userIDs", req.UserIds))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// SetOrganizationalMemberAuthority 设置组织成员角色
//
//	@Tags			Organizational
//	@Summary		设置组织成员角色
//	@Description	为组织成员设置角色权限
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.SetOrganizationalMemberAuthority	true	"设置成员角色参数"
//	@Success		200		{object}	response.Response{msg=string}				"设置成功"
//	@Failure		400		{object}	response.Response{msg=string}				"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}				"设置失败"
//	@Router			/org/setOrganizationalMemberAuthority [post]
func (a *org) SetOrganizationalMemberAuthority(c *gin.Context) {
	var req ReqModel.SetOrganizationalMemberAuthority
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	if err := ensureCurrentTenantOrg(c, req.OrgId); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 与 CreateInvite 同一套闸门:否则团队负责人可给自己设 888,
	// 重新登录后 ValidateAccess 对 888 直接短路放行 -> 拿到平台超管令牌。
	// 注意角色范围要按**目标节点**算,原来按登录节点算会让老板切到子部门后永远被拒。
	if err := ensureCanAssignRole(c, req.OrgId, req.AuthorityId, "仅本节点管理员可调整成员角色"); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err := serviceOrganizational.SetOrganizationalMemberAuthority(req.UserIds, req.OrgId, req.AuthorityId)
	if err != nil {
		global.GVA_LOG.Error("设置组织成员角色失败", zap.Error(err),
			zap.Uint("orgID", req.OrgId), zap.Uint("authorityID", req.AuthorityId), zap.Any("userIDs", req.UserIds))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

// GetNodeAdminAuthorityList 节点管理员获取可支配角色列表
//
//	@Tags			Organizational
//	@Summary		获取节点管理员可支配角色列表
//	@Description	获取当前节点管理员可以分配给成员的角色列表
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			orgNodeId	query		uint	false	"目标组织节点ID,不传取当前登录节点"
//	@Success		200	{object}	response.Response{data=[]model.OrgAuthorityPermission,msg=string}	"获取成功"
//	@Failure		500	{object}	response.Response{msg=string}								"获取失败"
//	@Router			/org/getNodeAdminAuthorityList [get]
func (a *org) GetNodeAdminAuthorityList(c *gin.Context) {
	userId := sys_utils.GetUserID(c)
	nodeId := sys_utils.GetOrgId(c)
	// 前端按选中节点取下拉时传目标节点,与 ensureCanAssignRole 的校验口径(按目标节点
	// 沿祖先找管理员锚点)保持一致;不传沿用登录节点,兼容旧调用
	if v := c.Query("orgNodeId"); v != "" {
		parsed, parseErr := strconv.ParseUint(v, 10, 64)
		if parseErr != nil || parsed == 0 {
			response.FailWithMessage("组织节点ID不合法", c)
			return
		}
		nodeId = uint(parsed)
	}
	var res []*model.OrgAuthorityPermission
	var err error
	if serviceOrganizational.IsSuperAdmin(c) {
		// 超管在任意企业节点上开下拉:她在别家企业树上没有成员行,按锚点找必为空,
		// 而她的分配本就不受范围限制,故直接给全部已配置角色
		res, err = serviceOrganizational.GetAllAuthorityPermissionList()
	} else {
		// 与写口径(ensureCanAssignRole→CanManageOrgNode)同闸:租户归属 + 继承管理权。
		// 无权时回空列表而非错误——前端把空列表渲染成「暂无可分配角色」,报错会被
		// axios 拦截器 toast,点一下无权节点就弹红(PR #25 修过同类问题)
		if !serviceOrganizational.CanManageOrgNode(c, nodeId) {
			response.OkWithDetailed(make([]*model.OrgAuthorityPermission, 0), "获取成功", c)
			return
		}
		res, err = serviceOrganizational.GetNodeAdminAuthorityList(userId, nodeId)
	}
	if err != nil {
		global.GVA_LOG.Error("获取失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(res, "获取成功", c)
}

// ChangeLoginOrg 切换当前登录组织节点
//
//	@Tags			Organizational
//	@Summary		切换当前登录组织节点
//	@Description	切换用户当前登录的组织节点
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.OrgId					true	"组织ID参数"
//	@Success		200		{object}	response.Response{msg=string}	"切换成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"切换失败"
//	@Router			/org/changeLoginOrg [put]
func (a *org) ChangeLoginOrg(c *gin.Context) {
	var OrgId ReqModel.OrgId
	if err := c.ShouldBindJSON(&OrgId); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}

	userId := sys_utils.GetUserID(c)
	token, err := serviceOrganizational.ChangeLoginOrg(userId, OrgId.OrgId, sys_utils.GetUserAuthorityId(c) == 888)
	if err != nil {
		global.GVA_LOG.Error("切换失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}

	claims := sys_utils.GetUserInfo(c)
	c.Header("new-token", token)
	c.Header("new-expires-at", strconv.FormatInt(claims.ExpiresAt.Unix(), 10))
	sys_utils.SetToken(c, token, int((claims.ExpiresAt.Unix()-time.Now().Unix())/60))
	response.OkWithMessage("切换成功", c)
}

// GetUserLoginList 获取用户可登录节点列表
//
//	@Tags			Organizational
//	@Summary		获取用户可登录节点列表
//	@Description	获取当前用户可以登录的组织节点列表
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Success		200	{object}	response.Response{data=[]model.OrgOrganizationalUser,msg=string}	"获取成功"
//	@Failure		500	{object}	response.Response{msg=string}										"获取失败"
//	@Router			/org/getUserLoginList [get]
func (r *org) GetUserLoginList(c *gin.Context) {
	userId := sys_utils.GetUserID(c)
	list, err := serviceOrganizational.GetUserLoginList(userId)
	if err != nil {
		global.GVA_LOG.Error("获取用户可登录节点列表失败!", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithDetailed(list, "获取用户可登录节点列表成功", c)
}

// SetNodeAdmin 设置节点管理员
//
//	@Tags			Organizational
//	@Summary		设置节点管理员
//	@Description	设置或取消用户的节点管理员权限
//	@Accept			application/json
//	@Produce		application/json
//	@Security		ApiKeyAuth
//	@Param			data	body		ReqModel.SetNodeAdmin			true	"设置节点管理员参数"
//	@Success		200		{object}	response.Response{msg=string}	"设置成功"
//	@Failure		400		{object}	response.Response{msg=string}	"参数错误"
//	@Failure		500		{object}	response.Response{msg=string}	"设置失败"
//	@Router			/org/setNodeAdmin [post]
func (a *org) SetNodeAdmin(c *gin.Context) {
	var req ReqModel.SetNodeAdmin
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数错误:"+err.Error(), c)
		return
	}
	// 原来这里一道闸都没有:任何拿到该接口 casbin 的角色都能给任意节点(含别家企业)
	// 的任意用户开管理员。节点管理员身份等于该子树的全部管理能力,必须按节点归属校验。
	if err := ensureCurrentTenantOrg(c, req.OrgId); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if !serviceOrganizational.CanManageOrgNode(c, req.OrgId) {
		response.FailWithMessage("仅本节点管理员可设置管理员", c)
		return
	}
	err := serviceOrganizational.SetNodeAdmin(req.UserId, req.OrgId, *req.IsAdmin)
	if err != nil {
		global.GVA_LOG.Error("设置节点管理员失败", zap.Error(err),
			zap.Uint("orgID", req.OrgId), zap.Uint("userID", req.UserId))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}
