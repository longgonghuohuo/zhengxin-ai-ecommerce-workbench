package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system"
	systemReq "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/model/system/request"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	ReqModel "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/request"
	response "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model/response"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/permission"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/utils"
	sys_utils "github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var Organizational = new(org)

type org struct{}

func (s *org) PermissionServiceRefresh() error {
	return PermissionService.Init()
}

func (s *org) GetOrganizationalPublic() {

}

// 同步系统角色
func (s *org) SyncAuthority() error {
	return global.GVA_DB.Transaction(func(tx *gorm.DB) (err error) {
		var sys_authorities []system.SysAuthority
		var org_authority []model.OrgAuthorityPermission
		tx.Find(&sys_authorities)
		tx.Find(&org_authority)

		var sysIds []uint
		var orgIds []uint
		sysMap := make(map[uint]*system.SysAuthority, len(sys_authorities))
		orgMap := make(map[uint]*model.OrgAuthorityPermission, len(org_authority))

		for i, v := range sys_authorities {
			sysIds = append(sysIds, v.AuthorityId)
			sysMap[v.AuthorityId] = &sys_authorities[i]
		}
		for i, v := range org_authority {
			orgIds = append(orgIds, *v.AuthorityId)
			orgMap[*v.AuthorityId] = &org_authority[i]
		}

		ToAdd, ToDel, ToUpdata := utils.DiffSets(sysIds, orgIds)
		if len(ToAdd) > 0 {
			for _, v := range ToAdd {
				if err = s.AddAuthority(tx, sysMap[v]); err != nil {
					return err
				}
			}
		}
		if len(ToDel) > 0 {
			for _, v := range ToDel {
				if err = s.DeleteAuthority(tx, v); err != nil {
					return err
				}
			}
		}
		if len(ToUpdata) > 0 {
			for _, v := range ToUpdata {
				var parentID uint
				if orgMap[v].ParentID != nil {
					parentID = *orgMap[v].ParentID
				}
				if err = s.UpdateAuthority(tx, v, parentID); err != nil {
					return err
				}
			}
		}
		PermissionService.Init() // 更新缓存
		return nil
	})
}

// 添加角色
func (s *org) AddAuthority(tx *gorm.DB, authority *system.SysAuthority) error {
	return tx.Create(&model.OrgAuthorityPermission{
		AuthorityId: &authority.AuthorityId,
		ParentID:    authority.ParentId,
	}).Error
}

// 更新角色
func (s *org) UpdateAuthority(tx *gorm.DB, AuthorityId uint, ParentId uint) error {
	return tx.Model(&model.OrgAuthorityPermission{}).Where("authority_id = ?", AuthorityId).Update("parent_id", ParentId).Error
}

// 删除角色
func (s *org) DeleteAuthority(tx *gorm.DB, AuthorityId uint) error {
	return tx.Where("authority_id = ?", AuthorityId).Delete(&model.OrgAuthorityPermission{}).Error
}

// 获取系统角色列表
func (s *org) GetSysAuthorityList() (list []*model.OrgAuthorityPermission, err error) {
	err = global.GVA_DB.Model(&model.OrgAuthorityPermission{}).Order("authority_id").Preload("Authority").Find(&list).Error
	return
}

// 设置角色level
func (s *org) SetAuthorityLevel(AuthorityId uint, Level int) error {
	// upsert：角色可能还没有 org_authority_permission 行（新建角色未同步时），
	// 原先纯 UPDATE 会影响 0 行、静默失效导致等级永远设不上。FirstOrCreate+Assign 保证有则改、无则建。
	rec := model.OrgAuthorityPermission{AuthorityId: &AuthorityId}
	err := global.GVA_DB.Where("authority_id = ?", AuthorityId).
		Assign(map[string]any{"level": Level}).
		FirstOrCreate(&rec).Error
	if err != nil {
		return err
	}
	PermissionService.Init() // 更新缓存
	return nil
}

// 获取组织树
// platformAdmin=true 时(平台超管 888)返回全部根公司,每家一棵树 —— 平台方要在一个页面里
// 添加根公司、进任意一家建部门加人;普通角色仍只看自己所属公司,租户隔离不变。
func (s *org) GetOrganizationalTree(orgid uint, userid uint, platformAdmin bool) (tree []*model.Organizational, err error) {
	tree = make([]*model.Organizational, 0)
	if platformAdmin {
		var roots []uint
		if err = global.GVA_DB.Model(&model.Tenant{}).Where("deleted_at IS NULL").
			Order("id").Pluck("root_org_id", &roots).Error; err != nil {
			return nil, fmt.Errorf("获取企业列表失败: %w", err)
		}
		for _, rootID := range roots {
			if rootID == 0 {
				continue
			}
			if o, ok := PermissionService.GetOrgTerr(rootID, true); ok {
				tree = append(tree, &o)
			}
		}
		return tree, nil
	}

	// 团队管理员(is_admin)在其团队节点至少拥有「部门及子部门」可见范围，
	// 这样团队负责人登录本团队节点即可看到本团队(含子团队)而非仅本节点。
	level, ok := s.effectiveLevel(userid, orgid)
	if !ok {
		return nil, fmt.Errorf("用户未加入组织")
	}

	switch level {
	case permission.ALL:
		companyID, ok := PermissionService.GetNodeCompanyID(orgid)
		if !ok {
			return nil, fmt.Errorf("获取当前企业失败")
		}
		o, ok := PermissionService.GetOrgTerr(companyID, true)
		if ok {
			tree = append(tree, &o)
		}
		return tree, nil
	case permission.COMPANY:
		cid, ok := PermissionService.GetNodeCompanyID(orgid)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		o, ok := PermissionService.GetOrgTerr(cid, true)
		if ok {
			tree = append(tree, &o)
		}
		return tree, nil
	case permission.COMPANY_ONLY:
		cid, ok := PermissionService.GetNodeCompanyID(orgid)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		o, ok := PermissionService.GetOrgTerr(cid, false)
		if ok {
			tree = append(tree, &o)
		}
		return tree, nil
	case permission.DEPARTMENT:
		o, ok := PermissionService.GetOrgTerr(orgid, false)
		if ok {
			tree = append(tree, &o)
		}
		return tree, nil
	case permission.DEPARTMENT_ONLY:
		err = global.GVA_DB.Model(&model.Organizational{}).Where("id = ?", orgid).Find(&tree).Error
		if err != nil {
			return nil, err
		}
	default:
		return
	}
	return
}

// 创建组织
func (s *org) CreateOrganizational(organizational *model.Organizational) error {
	if organizational.ParentID == 0 && (organizational.Type == nil || *organizational.Type != int(permission.COMPANY_TYPE)) {
		return fmt.Errorf("根组织类型必须为公司")
	}

	err := global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(organizational).Error; err != nil {
			return fmt.Errorf("创建组织节点失败: %w", err)
		}
		if organizational.ParentID != 0 {
			return nil
		}

		name := fmt.Sprintf("公司-%d", organizational.ID)
		if organizational.Name != nil && strings.TrimSpace(*organizational.Name) != "" {
			name = strings.TrimSpace(*organizational.Name)
		}
		tenant := model.Tenant{
			Code:              fmt.Sprintf("org-%d", organizational.ID),
			Name:              name,
			RootOrgID:         organizational.ID,
			Status:            model.TenantStatusActive,
			PlanCode:          "compat",
			MemberLimit:       50,
			StorageLimitBytes: 10 * 1024 * 1024 * 1024,
			MonthlyPointLimit: 100000,
		}
		if err := tx.Create(&tenant).Error; err != nil {
			return fmt.Errorf("创建根公司兼容记录失败: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := PermissionService.Init(); err != nil {
		zap.L().Error("根公司已创建但组织权限缓存刷新失败",
			zap.Uint("orgID", organizational.ID), zap.Error(err))
	}
	return nil
}

// 删除组织
func (s *org) DeleteOrganizational(ID string) (err error) {
	var count int64
	err = global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("org_id = ?", ID).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("当前节点存在用户")
	}

	err = global.GVA_DB.Model(&model.Organizational{}).Where("parent_id = ?", ID).Count(&count).Error
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("当前节点存在子节点")
	}

	err = global.GVA_DB.Delete(&model.Organizational{}, ID).Error
	if err != nil {
		return err
	}
	PermissionService.Init() // 更新缓存
	return err
}

// 更新组织
func (s *org) UpdateOrganizational(req *ReqModel.Organizational) (err error) {
	var org model.Organizational
	if err = global.GVA_DB.Where("id = ?", req.ID).First(&org).Error; err != nil {
		return err
	}

	// 多租户下根节点=企业。以下改法会让节点(或整棵子树)脱离租户,
	// 轻则成员登录 401 且节点再也编辑不了,重则组织树成环把服务打崩,必须在这一层堵死。
	if req.ParentID != nil && *req.ParentID == 0 && org.ParentID != 0 {
		return fmt.Errorf("不能将节点调整为企业根节点")
	}
	// 根节点挂到别的节点下:同租户任何候选父节点都是它的后代,必然成环
	if org.ParentID == 0 && req.ParentID != nil && *req.ParentID != 0 {
		return fmt.Errorf("企业根节点不能移动到其它节点下")
	}
	// 跨企业改父节点:整棵子树会迁进别家企业,原企业成员因组织节点与租户不匹配被 401,
	// 数据也落进对方可见范围。超管在 API 层被放行(要跨企业运维),这层必须兜住。
	if req.ParentID != nil && *req.ParentID != 0 && org.ParentID != 0 {
		srcTenant, e := Service.Tenant.ResolveTenantID(global.GVA_DB, org.ID)
		if e != nil {
			return e
		}
		dstTenant, e := Service.Tenant.ResolveTenantID(global.GVA_DB, *req.ParentID)
		if e != nil {
			return e
		}
		if srcTenant != dstTenant {
			return fmt.Errorf("不能把组织节点移动到其它企业下")
		}
	}
	// 挂到自己的后代下同样成环
	if req.ParentID != nil && *req.ParentID != 0 && req.ID != nil {
		for cur, depth := *req.ParentID, 0; cur != 0 && depth < 64; depth++ {
			if cur == *req.ID {
				return fmt.Errorf("不能把节点移动到它自己的下级节点下")
			}
			var ancestor model.Organizational
			if err = global.GVA_DB.Select("id", "parent_id").First(&ancestor, cur).Error; err != nil {
				return err
			}
			cur = ancestor.ParentID
		}
	}

	// 检查父节点是否存在
	if req.ParentID != nil && *req.ParentID != 0 {
		var p_count int64
		if err = global.GVA_DB.Model(&model.Organizational{}).Where("id = ?", *req.ParentID).Count(&p_count).Error; err != nil {
			return err
		}
		if p_count == 0 {
			return fmt.Errorf("父节点不存在")
		}
	}

	if org.ParentID == 0 {
		var count int64
		if err = global.GVA_DB.Model(&model.Organizational{}).Where("parent_id = ?", 0).Count(&count).Error; err != nil {
			return err
		}

		if count <= 1 {
			if req.ParentID != nil && *req.ParentID != 0 {
				return fmt.Errorf("唯一的根节点,不允许修改父节点")
			}
			if req.Type != nil && *req.Type != 1 {
				return fmt.Errorf("唯一的根节点,不允许修改节点类型")
			}
		} else {
			if req.ParentID != nil && *req.ParentID == 0 {
				if req.Type != nil && *req.Type != 1 {
					return fmt.Errorf("根节点,不允许修改节点类型")
				}
			}
		}
	}
	err = global.GVA_DB.Model(&model.Organizational{}).Where("id = ?", org.ID).Updates(req).Error
	if err != nil {
		return err
	}
	PermissionService.Init()
	return
}

// SetOrgBranding 设置组织品牌(名称+Logo+启用开关)。API 层已做超管校验。
// logo 传空字符串表示清除;name 为空则不修改名称;enabled 不传则不修改开关。
func (s *org) SetOrgBranding(req *ReqModel.SetOrgBranding) error {
	var o model.Organizational
	if err := global.GVA_DB.Where("id = ?", req.OrgId).First(&o).Error; err != nil {
		return fmt.Errorf("组织不存在")
	}

	updates := map[string]interface{}{}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.NameEn != nil {
		// 英文名允许清空（传空字符串=清除）
		updates["name_en"] = strings.TrimSpace(*req.NameEn)
	}
	if req.Logo != nil {
		updates["logo"] = strings.TrimSpace(*req.Logo)
	}
	if req.Enabled != nil {
		updates["brand_enabled"] = *req.Enabled
	}
	if len(updates) == 0 {
		return nil
	}

	if err := global.GVA_DB.Model(&model.Organizational{}).Where("id = ?", o.ID).Updates(updates).Error; err != nil {
		return fmt.Errorf("保存品牌设置失败: %v", err)
	}
	PermissionService.Init() // 组织树缓存含名称/Logo,刷新
	return nil
}

// GetOrgBranding 获取组织的有效品牌(名称+Logo)。
// 规则:本组织启用了品牌(brand_enabled)就用本组织;否则回落到最顶级(公司级)节点;
// 顶级也未启用时返回空品牌,前端使用系统默认 BRAND。
func (s *org) GetOrgBranding(orgId uint) (res response.OrgBranding) {
	res.OrgId = orgId
	if orgId == 0 {
		return res
	}

	var o model.Organizational
	if err := global.GVA_DB.Where("id = ?", orgId).First(&o).Error; err != nil {
		return res // 组织不存在时返回空品牌,不报错
	}

	node := o
	if !node.BrandEnabled {
		// 沿 parent_id 走到最顶级节点(公司级),depth 上限防脏数据成环
		for depth := 0; node.ParentID != 0 && depth < 64; depth++ {
			var parent model.Organizational
			if err := global.GVA_DB.Where("id = ?", node.ParentID).First(&parent).Error; err != nil {
				break
			}
			node = parent
		}
	}

	if !node.BrandEnabled {
		return res // 本组织与顶级公司都未启用品牌
	}
	res.SourceOrgId = node.ID
	if node.Name != nil {
		res.Name = *node.Name
	}
	if node.NameEn != nil {
		res.NameEn = *node.NameEn
	}
	if node.Logo != nil {
		res.Logo = *node.Logo
	}
	return res
}

// isNodeAdmin 用户是否为该节点的团队管理员(is_admin)
func (s *org) isNodeAdmin(userID, nodeID uint) bool {
	var cnt int64
	global.GVA_DB.Model(&model.OrgOrganizationalUser{}).
		Where("user_id = ? AND org_id = ? AND is_admin = ?", userID, nodeID, true).
		Count(&cnt)
	return cnt > 0
}

// isNodeAdminInherited 管理权限沿组织树向下继承:祖先节点的管理员可以管理其后代节点。
// 企业老板的 is_admin 行只挂在根公司,若只认节点自身的行,他就管不了自己企业里的任何部门
// (建部门后无法给部门设负责人/调成员角色)。反向不成立——兄弟部门之间互不可见。
func (s *org) isNodeAdminInherited(userID, nodeID uint) bool {
	for cur, depth := nodeID, 0; cur != 0 && depth < 64; depth++ {
		if s.isNodeAdmin(userID, cur) {
			return true
		}
		var node model.Organizational
		if err := global.GVA_DB.Select("id", "parent_id").First(&node, cur).Error; err != nil {
			return false
		}
		cur = node.ParentID
	}
	return false
}

// effectiveLevel 计算用户在某节点的有效权限等级。
// 团队管理员(is_admin)在其所辖节点至少拥有「部门及子部门」(DEPARTMENT)范围——
// 即若其角色等级比 DEPARTMENT 更窄(等级数字更大,如 DEPARTMENT_ONLY/SELF)则提升为 DEPARTMENT；
// 角色等级本就更宽(数字更小,如 COMPANY/ALL)则保持不变。不修改任何角色配置，只在判定时生效。
func (s *org) effectiveLevel(userID, nodeID uint) (permission.Level, bool) {
	level, ok := PermissionService.GetUserAuthorityLevel(userID, nodeID)
	if s.isNodeAdmin(userID, nodeID) {
		// NONE(0) 单列:它数值上比 DEPARTMENT 小但语义是「无权限」,不单列会漏过保底
		// (缓存写入口已统一做 SELF 兜底,这里是第二层防御,防未来新增写入口再分叉)
		if !ok || level == permission.NONE || level > permission.DEPARTMENT { // Level 数字越大范围越窄
			level = permission.DEPARTMENT
			ok = true
		}
	}
	return level, ok
}

// canViewOrgMembers 判定用户(登录节点 loginNodeID)是否有权查看目标节点 targetOrgID 的成员。
// 范围 = 其有效权限等级(含团队管理员提升)在登录节点下可支配的节点集合。
func (s *org) canViewOrgMembers(userID, loginNodeID, targetOrgID uint) bool {
	level, ok := s.effectiveLevel(userID, loginNodeID)
	if !ok || level == permission.NONE {
		return false
	}
	// 子树展平列表(GetOrgTerrIDs)只含子节点、不含节点自身，
	// 故登录节点自己的成员需单独放行——团队负责人当然能看本团队的直接成员。
	if targetOrgID == loginNodeID {
		return true
	}
	return PermissionService.CheckPermissionNodeIds(level, loginNodeID, []uint{targetOrgID})
}

// 获取组织成员(分页)。userID/loginNodeID 来自 JWT，用于按团队范围鉴权——
// 仅能查看自己有效权限范围内(团队管理员=本团队及子团队)的节点成员，杜绝越权枚举其它团队。
func (s *org) GetOrganizationalMember(ID, userID, loginNodeID uint, page, pageSize int, platformAdmin bool) (total int64, list []*model.OrgOrganizationalUser, err error) {
	if !platformAdmin && !s.canViewOrgMembers(userID, loginNodeID, ID) {
		return 0, nil, fmt.Errorf("无权查看该团队成员")
	}

	db := global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("org_id = ?", ID)

	// 获取总数
	err = db.Count(&total).Error
	if err != nil {
		return 0, nil, err
	}

	// 分页查询
	err = db.Preload("User").
		Preload("Authority").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&list).Error

	return total, list, err
}

// 获取当前企业成员账号，禁止企业管理员枚举平台其它企业用户。
func (s *org) GetUser(tenantID uint) (list []*response.TenantMemberOption, err error) {
	list = make([]*response.TenantMemberOption, 0)
	if tenantID == 0 {
		return list, errors.New("缺少企业上下文")
	}
	// 返回类型刻意是最小 DTO 而不是 SysUser:后者即便只 Select 两列,序列化仍会带出
	// email/phone/uuid 等字段名,一旦有人改动 Select 就会真泄露。
	err = global.GVA_DB.Model(&system.SysUser{}).
		Select("sys_users.id AS id", "sys_users.nick_name AS nick_name").
		Joins("JOIN org_tenant_members tm ON tm.user_id = sys_users.id AND tm.deleted_at IS NULL").
		Where("tm.tenant_id = ? AND tm.status = ?", tenantID, model.TenantMemberStatusActive).
		Scan(&list).Error
	return
}

// 添加组织成员
func (s *org) JoinOrganizationalMember(UserIds []uint, orgId uint) (err error) {
	//检查部门状态
	var org model.Organizational
	if err = global.GVA_DB.Where("id = ?", orgId).First(&org).Error; err != nil {
		return fmt.Errorf("查询部门错误或不存在")
	}
	if *org.Status == 2 {
		return fmt.Errorf("部门已禁用")
	}

	tenantID, err := Service.Tenant.ResolveTenantID(global.GVA_DB, orgId)
	if err != nil {
		return err
	}
	toAdd := make([]uint, 0)
	authorityByUser := make(map[uint]uint)
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		var activeMembers []model.TenantMember
		if err := tx.Where("tenant_id = ? AND user_id IN ? AND status = ?", tenantID, UserIds, model.TenantMemberStatusActive).
			Find(&activeMembers).Error; err != nil {
			return err
		}
		if len(activeMembers) != len(UserIds) {
			return errors.New("只能分配当前企业的在职成员；请先邀请或启用成员")
		}
		activeMemberIDs := make([]uint, 0, len(activeMembers))
		roleByUser := make(map[uint]string, len(activeMembers))
		for i := range activeMembers {
			activeMemberIDs = append(activeMemberIDs, activeMembers[i].UserID)
			roleByUser[activeMembers[i].UserID] = activeMembers[i].Role
		}
		var existUserIds []uint
		if err := tx.Model(&model.OrgOrganizationalUser{}).Where("org_id = ? AND user_id IN ?", orgId, UserIds).
			Pluck("user_id", &existUserIds).Error; err != nil {
			return err
		}
		toAdd, _, _ = utils.DiffSets(activeMemberIDs, existUserIds)
		if len(toAdd) == 0 {
			return nil
		}
		// 关系行必须带角色:登录自愈、租户校验(ValidateAccess)与切换组织都要求节点角色非空,
		// 空角色关系会把成员锁在企业门外(2026-08-06 生产演练实锤)。
		// 角色只能取自「本企业成员身份」——sys_users.authority_id 是账号最后登录节点的角色,
		// 可能来自另一个租户,拿它初始化本租户关系行会造成跨企业角色泄漏。
		relations := make([]model.OrgOrganizationalUser, 0, len(toAdd))
		for _, userID := range toAdd {
			uid := userID
			authorityID := authorityForTenantRole(roleByUser[uid])
			// 节点管理员只跟随企业级管理员;部门负责人管辖哪个节点必须显式指定,
			// 不能靠"被分进某部门"顺带获得该部门的管理权
			isAdmin := roleByUser[uid] == model.TenantRoleOwner || roleByUser[uid] == model.TenantRoleAdmin
			authorityByUser[uid] = authorityID
			relations = append(relations, model.OrgOrganizationalUser{UserID: &uid, OrgID: &orgId, AuthorityId: &authorityID, IsAdmin: &isAdmin})
		}
		return tx.Create(&relations).Error
	})
	if err != nil {
		return err
	}
	for _, userID := range toAdd {
		PermissionService.CacheAddNodeUser(orgId, userID, authorityByUser[userID])
	}
	return nil
}

// 移除组织成员
func (s *org) RemoveOrganizationalMember(UserIds []uint, orgId uint) (err error) {
	tenantID, err := Service.Tenant.ResolveTenantID(global.GVA_DB, orgId)
	if err != nil {
		return err
	}
	// 同事务内删除成员关系 + 清理其在本节点的积分配额行(修复审查:原来只删关系,
	// 残留的 org_member_points 行会在成员重新入职时复活旧的已用/上限,导致一进来就被拦截)。
	// 用 Unscoped 硬删,确保再次入职是干净额度。
	err = global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if e := tx.Where("org_id = ? and user_id in ?", orgId, UserIds).
			Delete(&model.OrgOrganizationalUser{}).Error; e != nil {
			return e
		}
		if e := tx.Unscoped().Where("org_node_id = ? and user_id in ?", orgId, UserIds).
			Delete(&model.MemberPoints{}).Error; e != nil {
			return e
		}
		for _, userID := range UserIds {
			var relations []model.OrgOrganizationalUser
			if e := tx.Where("user_id = ?", userID).Find(&relations).Error; e != nil {
				return e
			}
			remainingOrgID := uint(0)
			for i := range relations {
				if relations[i].OrgID == nil {
					continue
				}
				relationTenantID, resolveErr := Service.Tenant.ResolveTenantID(tx, *relations[i].OrgID)
				if resolveErr != nil {
					return resolveErr
				}
				if relationTenantID == tenantID {
					remainingOrgID = *relations[i].OrgID
					break
				}
			}
			if remainingOrgID == 0 {
				now := time.Now()
				if e := tx.Model(&model.TenantMember{}).
					Where("tenant_id = ? AND user_id = ?", tenantID, userID).
					Updates(map[string]any{"status": model.TenantMemberStatusLeft, "left_at": &now}).Error; e != nil {
					return e
				}
			} else if e := tx.Model(&model.TenantMember{}).
				Where("tenant_id = ? AND user_id = ? AND primary_org_node_id = ?", tenantID, userID, orgId).
				Update("primary_org_node_id", remainingOrgID).Error; e != nil {
				return e
			}
			// sys_users.org_id 是登录时解析企业/校验成员关系的依据。它若还停在刚被移出的节点,
			// 登录与 JWT 校验都会因找不到成员关系而 401 把账号锁死 —— 而「把人从根公司挪进部门」
			// 正是最常见的操作,必须让它跟随到剩余节点(无剩余则置 0,由离职流程接管)。
			var loginOrgID uint
			if e := tx.Model(&system.SysUser{}).Where("id = ?", userID).
				Select("org_id").Scan(&loginOrgID).Error; e != nil {
				return e
			}
			if loginOrgID == orgId {
				updates := map[string]any{"org_id": remainingOrgID}
				if remainingOrgID == 0 {
					updates["tenant_id"] = 0
				} else {
					var rel model.OrgOrganizationalUser
					if e := tx.Where("org_id = ? AND user_id = ?", remainingOrgID, userID).
						First(&rel).Error; e != nil {
						return e
					}
					if rel.AuthorityId != nil {
						updates["authority_id"] = *rel.AuthorityId
					}
				}
				if e := tx.Model(&system.SysUser{}).Where("id = ?", userID).
					Updates(updates).Error; e != nil {
					return e
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, v := range UserIds {
		PermissionService.CacheDelNodeUser(orgId, v)
	}
	return
}

// 设置组织成员权限
func (s *org) SetOrganizationalMemberAuthority(UserIds []uint, orgId uint, AuthorityId uint) (err error) {
	var platformAdminCount int64
	if err = global.GVA_DB.Model(&system.SysUser{}).
		Where("id IN ? AND authority_id = ?", UserIds, 888).
		Count(&platformAdminCount).Error; err != nil {
		return fmt.Errorf("检查平台管理员身份失败: %w", err)
	}
	if platformAdminCount > 0 {
		return fmt.Errorf("平台超级管理员不能改为组织角色")
	}

	var user []model.OrgOrganizationalUser
	err = global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("org_id = ? and user_id in ?", orgId, UserIds).Find(&user).Error
	if err != nil {
		return err
	}

	var pIds []uint
	for i := 0; i < len(user); i++ {
		user[i].AuthorityId = &AuthorityId
		pIds = append(pIds, *user[i].UserID)
	}

	// 同步节点管理员标记,与邀请注册同一规则(团队负责人=节点管理员),
	// 否则提拔的部门负责人没有 is_admin,发邀请/管配额都会被拒
	err = global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("org_id = ? and user_id in ?", orgId, UserIds).
		Updates(map[string]any{"authority_id": AuthorityId, "is_admin": AuthorityId == tenantOwnerAuthorityID}).Error
	if err != nil {
		return err
	}
	for _, v := range pIds {
		PermissionService.CacheUpdateNodeUserLevel(orgId, v, AuthorityId)
	}

	return
}

// 节点管理员获取可支配角色列表
// GetNodeAdminAuthorityList 用户在某节点可分配的角色范围。
//
// 管理权沿组织树向下继承(与 isNodeAdminInherited / CanManageOrgNode 同口径):
// 企业老板的成员行只挂在根公司,若只认节点自身,他给自己建的子部门发邀请、加员工、
// 调成员角色时可分配范围恒为空,一律被「该角色不在你的可分配范围内」拒绝。
// 故从目标节点向上找到第一个「该用户是管理员」的节点,用那里的权限等级算范围。
func (s *org) GetNodeAdminAuthorityList(userID uint, nodeID uint) (list []*model.OrgAuthorityPermission, err error) {
	list = make([]*model.OrgAuthorityPermission, 0)
	for cur, depth := nodeID, 0; cur != 0 && depth < 64; depth++ {
		var isAdmin bool
		global.GVA_DB.Model(&model.OrgOrganizationalUser{}).
			Where("org_id = ? and user_id = ?", cur, userID).Pluck("is_admin", &isAdmin)
		if isAdmin {
			// 等级取 effectiveLevel 而非裸缓存值:is_admin 节点保底「部门及子部门」。
			// 否则角色数据等级没配置(缓存兜底 SELF)时,老板可分配范围只剩 SELF 级,
			// 一个邀请都发不出去(2026-08-06 生产就因没配等级瘫过整条邀请链路)
			level, _ := s.effectiveLevel(userID, cur)
			return PermissionService.GetAuthorityListByLevel(level)
		}
		var node model.Organizational
		if e := global.GVA_DB.Select("id", "parent_id").First(&node, cur).Error; e != nil {
			break
		}
		cur = node.ParentID
	}
	// 不是任何祖先节点的管理员:返回空列表而非错误(调用方据此拒绝分配)
	return list, nil
}

// GetAllAuthorityPermissionList 全部已配置数据等级的角色。仅供平台超管的角色下拉,
// 超管不依赖自身在目标企业树上的成员行(分配权在 ensureCanAssignRole 里对超管本就不设范围)。
// 888 在源头剔除:分配它必被 ensureCanAssignRole 拒,留在列表里只会让下拉出现必失败的选项。
func (s *org) GetAllAuthorityPermissionList() (list []*model.OrgAuthorityPermission, err error) {
	list = make([]*model.OrgAuthorityPermission, 0)
	err = global.GVA_DB.Model(&model.OrgAuthorityPermission{}).
		Where("authority_id <> ?", 888).Preload("Authority").Find(&list).Error
	return
}

// GetInviteDescendantAuthorityList 返回当前角色的全部后代角色。
// 邀请权限只认 sys_authorities.parent_id 角色树，与组织数据权限等级无关。
func (s *org) GetInviteDescendantAuthorityList(currentAuthorityID uint) (list []system.SysAuthority, err error) {
	list = make([]system.SysAuthority, 0)
	var authorities []system.SysAuthority
	if err = global.GVA_DB.Order("authority_id ASC").Find(&authorities).Error; err != nil {
		return list, fmt.Errorf("查询角色树失败: %w", err)
	}

	children := make(map[uint][]system.SysAuthority)
	for _, authority := range authorities {
		if authority.ParentId != nil {
			children[*authority.ParentId] = append(children[*authority.ParentId], authority)
		}
	}

	visited := map[uint]bool{currentAuthorityID: true}
	queue := append(make([]system.SysAuthority, 0), children[currentAuthorityID]...)
	for len(queue) > 0 {
		authority := queue[0]
		queue = queue[1:]
		if visited[authority.AuthorityId] {
			continue
		}
		visited[authority.AuthorityId] = true
		list = append(list, authority)
		queue = append(queue, children[authority.AuthorityId]...)
	}
	return list, nil
}

// CanInviteAuthority 判断目标角色是否严格位于当前角色的后代树中。
func (s *org) CanInviteAuthority(currentAuthorityID, targetAuthorityID uint) (bool, error) {
	list, err := s.GetInviteDescendantAuthorityList(currentAuthorityID)
	if err != nil {
		return false, err
	}
	for _, authority := range list {
		if authority.AuthorityId == targetAuthorityID {
			return true, nil
		}
	}
	return false, nil
}

// ChangeLoginOrg 切换当前登录组织节点
func resolveLoginAuthority(orgAuthorityID uint, platformAdmin bool) uint {
	if platformAdmin {
		return 888
	}
	return orgAuthorityID
}

func (s *org) ChangeLoginOrg(userId uint, orgId uint, platformAdmin bool) (token string, err error) {
	var OrgUser model.OrgOrganizationalUser
	err = global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("user_id = ? AND org_id =?", userId, orgId).
		First(&OrgUser).Error
	if err != nil {
		return "", fmt.Errorf("切换组织失败")
	}

	if OrgUser.AuthorityId == nil {
		return "", fmt.Errorf("当前组织未设置角色")
	}
	tenantID, err := Service.Tenant.ResolveTenantID(global.GVA_DB, orgId)
	if err != nil {
		return "", fmt.Errorf("切换企业空间失败: %w", err)
	}
	if err := Service.Tenant.ValidateAccess(userId, *OrgUser.AuthorityId, tenantID, orgId); err != nil {
		return "", fmt.Errorf("切换企业空间失败: %w", err)
	}

	loginAuthorityID := resolveLoginAuthority(*OrgUser.AuthorityId, platformAdmin)
	result := global.GVA_DB.Model(&system.SysUser{}).Where("id = ?", userId).
		Updates(map[string]interface{}{"org_id": orgId, "tenant_id": tenantID, "authority_id": loginAuthorityID})
	if result.RowsAffected == 0 {
		return "", fmt.Errorf("切换组织失败")
	}

	// 获取用户信息
	var sysUser system.SysUser
	err = global.GVA_DB.Model(&system.SysUser{}).Where("id = ?", userId).First(&sysUser).Error
	if err != nil {
		return "", fmt.Errorf("切换组织失败")
	}

	// 重新签发token
	j := sys_utils.NewJWT()
	claims := j.CreateClaims(systemReq.BaseClaims{
		UUID:        sysUser.UUID,
		ID:          sysUser.ID,
		Username:    sysUser.Username,
		AuthorityId: loginAuthorityID,
		OrgId:       orgId,
		TenantId:    tenantID,
	})
	token, err = j.CreateToken(claims)
	if err != nil {
		return "", fmt.Errorf("token签发失败")
	}

	return

}

// 获取用户可登录节点列表
func (s *org) GetUserLoginList(userID uint) (list []*model.OrgOrganizationalUser, err error) {
	err = global.GVA_DB.Where("user_id = ?", userID).Preload("Authority").Preload("Organizational").
		Find(&list).Error
	return
}

// 设置节点管理员
func (s *org) SetNodeAdmin(userID uint, nodeID uint, isAdmin bool) (err error) {
	return global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Where("user_id = ? AND org_id =?", userID, nodeID).
		Update("is_admin", isAdmin).Error
}

// ==================== 积分管理相关方法 ====================

// GetPointTransactionInfoList 分页获取积分变动记录
func (s *org) GetPointTransactionInfoList(info ReqModel.PointTransactionSearch, orgNodeID uint) (list []model.PointTransaction, total int64, err error) {
	return PointTransactionService.GetPointTransactionInfoList(context.Background(), info, orgNodeID)
}

// AddPoints 给组织增加积分
func (s *org) AddPoints(req ReqModel.PointsRequest) error {
	err := PointTransactionService.AddPoints(context.Background(), req)
	if err != nil {
		return err
	}
	// 只刷新该节点缓存余额(避免每笔扣费全量重建缓存,见 RefreshOrgBalanceCache 注释)
	PermissionService.RefreshOrgBalanceCache(req.OrgNodeId)
	return nil
}

// DeductPoints 从组织扣除积分
func (s *org) DeductPoints(req ReqModel.PointsRequest) error {
	err := PointTransactionService.DeductPoints(context.Background(), req)
	if err != nil {
		return err
	}
	PermissionService.RefreshOrgBalanceCache(req.OrgNodeId)
	return nil
}

// SystemAddPoints 系统充值积分
func (s *org) SystemAddPoints(req ReqModel.SystemPointsRequest) error {
	err := PointTransactionService.SystemAddPoints(context.Background(), req)
	if err != nil {
		return err
	}
	PermissionService.RefreshOrgBalanceCache(req.OrgNodeId)
	return nil
}

// SystemDeductPoints 系统扣除积分
func (s *org) SystemDeductPoints(req ReqModel.SystemPointsRequest) error {
	err := PointTransactionService.SystemDeductPoints(context.Background(), req)
	if err != nil {
		return err
	}
	PermissionService.RefreshOrgBalanceCache(req.OrgNodeId)
	return nil
}

// GetOrgPointsBalance 获取组织积分余额
func (s *org) GetOrgPointsBalance(orgNodeId uint) (balance int, err error) {
	return PointTransactionService.GetOrgPointsBalance(context.Background(), orgNodeId)
}

// ==================== 成员个人配额(团队共享池 + 每人上限) ====================

// SetMemberPointsLimit 设置成员个人消耗上限(0=不限)
func (s *org) SetMemberPointsLimit(orgNodeId, userId uint, limit int) error {
	return PointTransactionService.SetMemberPointsLimit(context.Background(), orgNodeId, userId, limit)
}

// ResetMemberPointsUsed 重置成员已用积分
func (s *org) ResetMemberPointsUsed(orgNodeId, userId uint) error {
	return PointTransactionService.ResetMemberPointsUsed(context.Background(), orgNodeId, userId)
}

// GetMemberPointsList 列出团队成员的积分配额(上限/已用/剩余)
func (s *org) GetMemberPointsList(orgNodeId uint) ([]response.MemberPointsItem, error) {
	return PointTransactionService.GetMemberPointsList(context.Background(), orgNodeId)
}

// CheckMemberQuota 前置硬拦截:AI 消耗插件应在“操作执行前”调用,返回 error 即应中止操作。
// 事后 best-effort 扣费无法撤销已完成的操作,故真正的限额必须前置在此校验。
func (s *org) CheckMemberQuota(orgNodeId, userId uint, points int) error {
	return PointTransactionService.CheckMemberQuota(context.Background(), orgNodeId, userId, points)
}

// CanViewMemberPoints 读权限闸门:超管放行;否则按团队范围(canViewOrgMembers)判定,
// 防止越权枚举其它团队成员的姓名/角色/配额(修复审查 IDOR)。
func (s *org) CanViewMemberPoints(c *gin.Context, orgNodeId uint) bool {
	if s.IsSuperAdmin(c) {
		return true
	}
	return s.canViewOrgMembers(sys_utils.GetUserID(c), sys_utils.GetOrgId(c), orgNodeId)
}

// CanManageMemberPoints 写权限闸门:超管放行;否则必须是该节点的管理员(is_admin)。
// 团队负责人只能管自己团队成员的配额,不能跨团队改/重置(修复审查 IDOR)。
func (s *org) CanManageMemberPoints(c *gin.Context, orgNodeId uint) bool {
	if !s.resourceBelongsToCurrentTenant(c, &orgNodeId) {
		return false
	}
	if s.IsSuperAdmin(c) {
		return true
	}
	return s.isNodeAdminInherited(sys_utils.GetUserID(c), orgNodeId)
}

// IsNodeMember 校验某 userId 确实是 orgNodeId 的成员(防止凭空给任意 user 建配额行污染数据)。
func (s *org) IsNodeMember(orgNodeId, userId uint) bool {
	var cnt int64
	global.GVA_DB.Model(&model.OrgOrganizationalUser{}).
		Where("org_id = ? AND user_id = ?", orgNodeId, userId).
		Count(&cnt)
	return cnt > 0
}

// ==================== 邀请注册相关方法 ====================

// CreateInvite 创建邀请链接(权限与角色范围由 API 层校验)
func (s *org) CreateInvite(req ReqModel.CreateInviteRequest, inviterID uint) (*model.OrgInvite, error) {
	return InviteService.CreateInvite(context.Background(), req, inviterID)
}

// GetInviteList 团队邀请记录列表
func (s *org) GetInviteList(orgNodeId uint) ([]response.InviteItem, error) {
	return InviteService.GetInviteList(context.Background(), orgNodeId)
}

// GetInviteByID 按ID取邀请记录(供归属校验)
func (s *org) GetInviteByID(id uint) (*model.OrgInvite, error) {
	return InviteService.GetInviteByID(context.Background(), id)
}

// DisableInvite 停用邀请链接
func (s *org) DisableInvite(id uint) error {
	return InviteService.DisableInvite(context.Background(), id)
}

// GetInviteInfo 公开:凭邀请码查看团队与可用性
func (s *org) GetInviteInfo(code string) (*response.InviteInfo, error) {
	return InviteService.GetInviteInfo(context.Background(), code)
}

// RegisterByInvite 公开:凭邀请码注册并加入团队
func (s *org) RegisterByInvite(req ReqModel.RegisterByInviteRequest) error {
	return InviteService.RegisterByInvite(context.Background(), req)
}

// CanManageOrgNode 团队管理闸门:超管放行;否则必须是该节点的管理员(is_admin)。
// 与 CanManageMemberPoints 同语义,命名上供邀请/充值等团队级操作使用。
func (s *org) CanManageOrgNode(c *gin.Context, orgNodeId uint) bool {
	return s.CanManageMemberPoints(c, orgNodeId)
}

// ==================== 微信登录相关方法 ====================

// WXLogin 微信登录
func (s *org) WXLogin(req ReqModel.WXLoginRequest) (*system.SysUser, error) {
	// 这里需要根据code获取微信用户信息
	// 暂时使用模拟数据
	wxUser := model.WXUserInfo{
		Openid: "mock_openid_" + req.Code,
	}

	return WxLoginService.LoginOrBind(context.Background(), wxUser, 0)
}

// BindWX 绑定微信
func (s *org) BindWX(req ReqModel.WXBindRequest) error {
	// 这里需要根据code获取微信用户信息
	// 暂时使用模拟数据
	wxUser := model.WXUserInfo{
		Openid: "mock_openid_" + req.Code,
	}

	_, err := WxLoginService.LoginOrBind(context.Background(), wxUser, req.UserId)
	return err
}

// UnbindWX 解绑微信
func (s *org) UnbindWX(userID uint) error {
	return WxLoginService.UnbindWX(context.Background(), userID)
}

// RegisterWithWX 微信注册
func (s *org) RegisterWithWX(req ReqModel.WXRegisterRequest) (*system.SysUser, error) {
	// 这里需要根据code获取微信用户信息
	// 暂时使用模拟数据
	wxUser := model.WXUserInfo{
		Openid: "mock_openid_" + req.Code,
	}

	return WxLoginService.RegisterWithWX(context.Background(), req, wxUser)
}

// GetWXUserInfo 获取微信用户信息
func (s *org) GetWXUserInfo(userID uint) (*model.WXUserInfo, error) {
	return WxLoginService.GetWXUserInfo(context.Background(), userID)
}

// IsWXBound 检查是否已绑定微信
func (s *org) IsWXBound(userID uint) bool {
	return WxLoginService.IsWXBound(context.Background(), userID)
}

// ==================== 通用权限检查函数 ====================

// CheckResourcePermission 检查资源权限的通用函数
// resourceOrgID: 资源所属的组织ID
// requireWrite: 是否需要写权限
// 返回: 是否有权限
func (s *org) CheckResourcePermission(c *gin.Context, resourceOrgID *uint, requireWrite bool) bool {
	userID := sys_utils.GetUserID(c)
	currentOrgID := sys_utils.GetOrgId(c)

	// 无组织归属的历史资源默认不可见；需要兼容时由具体资源服务按 owner 显式放行。
	if resourceOrgID == nil {
		return false
	}

	level, ok := PermissionService.GetUserAuthorityLevel(userID, currentOrgID)
	if !ok {
		return false
	}

	if level == permission.ALL {
		for _, orgID := range s.GetOrgCompanyScopeIDs(c) {
			if orgID == *resourceOrgID {
				return true
			}
		}
		return false
	}

	accessibleOrgIDs, ok := s.GetAccessibleOrgIDs(c)
	if !ok {
		return false
	}
	for _, orgID := range accessibleOrgIDs {
		if orgID == *resourceOrgID {
			return true
		}
	}
	return false
}

// ApplyOrgFilter 为查询添加组织过滤条件的通用函数
// db: gorm数据库查询对象
// c: gin上下文
// 返回: 添加了组织过滤条件的查询对象
func (s *org) ApplyOrgFilter(db *gorm.DB, c *gin.Context) *gorm.DB {
	userID := sys_utils.GetUserID(c)
	currentOrgID := sys_utils.GetOrgId(c)
	userAuthorityID := sys_utils.GetUserAuthorityId(c)

	// 首先检查用户的系统角色权限等级
	systemLevel, systemOk := PermissionService.GetAuthorityLevel(userAuthorityID)

	// 平台超管也只能通过普通业务接口访问当前企业；跨企业治理走专用平台 API。
	if systemOk && systemLevel == permission.ALL {
		companyIDs := s.GetOrgCompanyScopeIDs(c)
		if len(companyIDs) == 0 {
			return db.Where("1 = 0")
		}
		return db.Where("org_id IN ?", companyIDs)
	}

	// 获取用户在当前组织的权限级别
	level, ok := PermissionService.GetUserAuthorityLevel(userID, currentOrgID)
	if !ok {
		// 没有权限，返回空结果
		return db.Where("1 = 0")
	}

	switch level {
	case permission.ALL:
		companyIDs := s.GetOrgCompanyScopeIDs(c)
		if len(companyIDs) == 0 {
			return db.Where("1 = 0")
		}
		return db.Where("org_id IN ?", companyIDs)
	}

	orgIDs, ok := s.GetAccessibleOrgIDs(c)
	if !ok || len(orgIDs) == 0 {
		return db.Where("1 = 0")
	}
	return db.Where("org_id IN ?", orgIDs)
}

// IsSystemUser 判断是否为系统用户（拥有全局权限）
func (s *org) IsSuperAdmin(c *gin.Context) bool {
	return sys_utils.GetUserAuthorityId(c) == 888
}

// GetCurrentUserType 获取当前用户类型
func (s *org) GetCurrentUserType(c *gin.Context) string {
	if s.IsSuperAdmin(c) {
		return "system_admin"
	}
	userID := sys_utils.GetUserID(c)
	currentOrgID := sys_utils.GetOrgId(c)

	level, ok := PermissionService.GetUserAuthorityLevel(userID, currentOrgID)
	if !ok {
		return "unknown"
	}

	switch level {
	case permission.ALL:
		return "company_admin"
	case permission.COMPANY, permission.COMPANY_ONLY:
		return "company_admin"
	case permission.DEPARTMENT, permission.DEPARTMENT_ONLY:
		return "dept_admin"
	case permission.SELF:
		return "normal_user"
	default:
		return "unknown"
	}
}
