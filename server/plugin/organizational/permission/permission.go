package permission

import (
	"fmt"
	"sync"

	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/global"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/model"
	"github.com/longgonghuohuo/zhengxin-ai-ecommerce-workbench/server/plugin/organizational/utils"
)

type Level int
type NODE_TYPE int

const (
	NONE            Level = 0 //无权限
	ALL             Level = 1 //所有权限
	COMPANY         Level = 2 //本公司及子公司
	COMPANY_ONLY    Level = 3 //本公司
	DEPARTMENT      Level = 4 //部门及子部门 本公司范围
	DEPARTMENT_ONLY Level = 5 //本部门
	SELF            Level = 6 //仅自己
)

// 组织架构节点类型
const (
	COMPANY_TYPE    NODE_TYPE = 1 // 公司
	DEPARTMENT_TYPE NODE_TYPE = 2 // 部门
)

type Permission struct {
	mu sync.RWMutex // 读写锁保护所有缓存字段

	AuthorityLevelCache map[uint]Level //角色id -> 权限等级
	//用户在该组织的权限等级
	NodeUserLevelCache map[uint]map[uint]Level // 节点id -> 用户id -> 权限等级

	/*
		该节点所属公司ID
	*/
	NodeCompanyIDCache map[uint]uint // 节点id -> 公司id

	/*
		组织架构树 含子公司
		key:节点id
		说明:该map存储了所有节点的children 含子公司
	*/
	OrgTerrCache map[uint]*model.Organizational // 组织架构树

	/*
		组织架构树 不含子公司
		key:节点id
		说明:该map存储了所有节点的children 不含子公司
	*/
	OrgTerrNoSubsCache map[uint]*model.Organizational

	/*
		组织展平 含子公司  展平 ids
		key:节点id
		说明:该map存储了所有节点 的所有子节点ids
		如 nodeId = 1  ->  [1,2,3,4,5,6,7,8,9,10]
		如 nodeId = 5  ->  [5,6,8,10]
	*/
	OrgTerrIDsCache map[uint][]uint

	/*
		组织展平 不含子公司 ids
		key:节点id
		说明:该map存储了所有节点 的所有子节点ids 不含子公司
		如 nodeId = 1  ->  [1,2,3,6,7,9,10]
		如 nodeId = 5  ->  [5,6,10]
	*/
	OrgTerrNoSubsIDsCache map[uint][]uint
}
type Service struct{}

var (
	permissionService = Permission{}
)

// 输出缓存
func (s *Service) Test() map[string]interface{} {
	return map[string]interface{}{
		"NodeUserLevelCache": permissionService.NodeUserLevelCache,
		"OrgTerrNoSubsCache": permissionService.OrgTerrNoSubsCache,
	}
}
func (s *Service) Init() (err error) {
	permissionService.mu.Lock()
	defer permissionService.mu.Unlock()

	// 初始化缓存
	permissionService.AuthorityLevelCache = make(map[uint]Level)
	permissionService.NodeUserLevelCache = make(map[uint]map[uint]Level) //第二层map未初始化 直接访问会panic
	permissionService.NodeCompanyIDCache = make(map[uint]uint)
	permissionService.OrgTerrCache = make(map[uint]*model.Organizational)
	permissionService.OrgTerrIDsCache = make(map[uint][]uint)
	permissionService.OrgTerrNoSubsCache = make(map[uint]*model.Organizational)
	permissionService.OrgTerrNoSubsIDsCache = make(map[uint][]uint)

	var AuthorityLevel []*model.OrgAuthorityPermission
	err = global.GVA_DB.Model(&model.OrgAuthorityPermission{}).Find(&AuthorityLevel).Error
	if err != nil {
		return fmt.Errorf("获取角色权限失败: %v", err)
	}
	authorityLevelMap := make(map[uint]Level)
	for _, v := range AuthorityLevel {
		if v.Level != nil {
			authorityLevelMap[*v.AuthorityId] = Level(*v.Level)
		} else {
			authorityLevelMap[*v.AuthorityId] = Level(0)
		}
	}
	permissionService.AuthorityLevelCache = authorityLevelMap

	var user []*model.OrgOrganizationalUser
	err = global.GVA_DB.Model(&model.OrgOrganizationalUser{}).Find(&user).Error
	if err != nil {
		return fmt.Errorf("获取用户权限失败: %v", err)
	}

	NodeUserLevelCache := make(map[uint]map[uint]Level)
	for _, v := range user {
		if v.OrgID == nil || v.UserID == nil {
			continue
		}
		if NodeUserLevelCache[*v.OrgID] == nil {
			NodeUserLevelCache[*v.OrgID] = make(map[uint]Level)
		}
		lvl := Level(0)
		if v.AuthorityId != nil {
			lvl = authorityLevelMap[*v.AuthorityId]
		}
		// 兜底：组织成员的角色没配数据权限(NONE/0，含新建角色 org_authority_permission 走 DB 默认 0)时，
		// 至少给「仅自己」(SELF)。否则该成员在所有走组织过滤的列表里 WHERE 1=0，连自己创建的资源都看不到。
		if lvl == Level(0) {
			lvl = SELF
		}
		NodeUserLevelCache[*v.OrgID][*v.UserID] = lvl
	}

	permissionService.NodeUserLevelCache = NodeUserLevelCache

	var org []*model.Organizational
	err = global.GVA_DB.Model(&model.Organizational{}).Find(&org).Error
	if err != nil {
		return fmt.Errorf("获取组织架构失败: %v", err)
	}

	//复制一份org
	org2 := utils.OrgCopy(org)

	//构建组织架构树 含子公司 及 不含子公司
	permissionService.OrgTerrCache = utils.BuildTreeMap(org)
	permissionService.OrgTerrNoSubsCache = utils.BuildTreeMapNoSubs(org2)

	//展平组织架构树ID  含子公司 及 不含子公司
	permissionService.OrgTerrIDsCache = utils.DFS(permissionService.OrgTerrCache)
	permissionService.OrgTerrNoSubsIDsCache = utils.DFS(permissionService.OrgTerrNoSubsCache)

	//获取节点的companyID
	permissionService.NodeCompanyIDCache = utils.BuildNodeCompanyIDsMap(permissionService.OrgTerrCache)

	return nil
}

// RefreshOrgBalanceCache 只刷新单个组织节点在缓存中的积分余额,替代每笔扣费后全量 Init()。
// Init() 会三表全扫+重建整棵树+持全局写锁,而全站所有 AI 计费都走扣费入口——按次重建是系统级放大器。
// 组织树里的 *Organizational 与 OrgTerrCache 是同一指针(BuildTreeMap),更新一处即同步到树。
func (s *Service) RefreshOrgBalanceCache(orgID uint) {
	if orgID == 0 {
		return
	}
	var balance int
	if err := global.GVA_DB.Model(&model.Organizational{}).
		Where("id = ?", orgID).Pluck("points_balance", &balance).Error; err != nil {
		return
	}
	permissionService.mu.Lock()
	defer permissionService.mu.Unlock()
	if o, ok := permissionService.OrgTerrCache[orgID]; ok && o != nil {
		o.PointsBalance = balance
	}
	if o, ok := permissionService.OrgTerrNoSubsCache[orgID]; ok && o != nil {
		o.PointsBalance = balance
	}
}

// GetAuthorityLevel 安全获取角色权限等级
func (s *Service) GetAuthorityLevel(authorityID uint) (Level, bool) {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	v, ok := permissionService.AuthorityLevelCache[authorityID]
	return v, ok
}

// GetNodeCompanyID 安全获取节点所属公司ID
func (s *Service) GetNodeCompanyID(nodeID uint) (uint, bool) {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	companyID, ok := permissionService.NodeCompanyIDCache[nodeID]
	return companyID, ok
}

// 安全获取用户在该组织的权限等级
func (s *Service) GetUserAuthorityLevel(userID uint, orgID uint) (Level, bool) {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	authorityLevel, ok := permissionService.NodeUserLevelCache[orgID][userID]
	return authorityLevel, ok
}

// GetNodeAncestorAndSelfIDs 安全获取节点自身及全部祖先节点ID（沿 ParentID 上溯到根，跨公司边界）。
// 用于级联分配反查：资源分配给某节点 = 该节点整棵子树可见，故登录组织命中链上任一节点即视为获配。
func (s *Service) GetNodeAncestorAndSelfIDs(nodeID uint) []uint {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	if nodeID == 0 {
		return nil
	}

	ids := make([]uint, 0, 8)
	cur := nodeID
	for i := 0; i < 64; i++ { // 深度上限防脏数据成环
		node, ok := permissionService.OrgTerrCache[cur]
		if !ok {
			break
		}
		ids = append(ids, cur)
		if node.ParentID == 0 || node.ParentID == cur {
			break
		}
		cur = node.ParentID
	}
	if len(ids) == 0 {
		// 缓存未命中兜底：至少含自身，保证直配本组织仍可见
		ids = append(ids, nodeID)
	}
	return ids
}

// 安全获取节点及子节点 Ids
func (s *Service) GetOrgTerrIDs(nodeID uint, sub bool) ([]uint, bool) {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()
	if sub {
		ids, ok := permissionService.OrgTerrIDsCache[nodeID]
		return ids, ok
	} else {
		ids, ok := permissionService.OrgTerrNoSubsIDsCache[nodeID]
		return ids, ok
	}
}

// GetPermissionNodeIDs resolves a data-permission level to its complete node
// scope. DFS caches contain descendants only, so every bounded scope must add
// its anchor without mutating the cached slice.
func (s *Service) GetPermissionNodeIDs(level Level, nodeID uint) ([]uint, bool) {
	withAnchor := func(anchor uint, ids []uint, ok bool) ([]uint, bool) {
		if !ok {
			return nil, false
		}
		result := make([]uint, 0, len(ids)+1)
		result = append(result, anchor)
		for _, id := range ids {
			if id != anchor {
				result = append(result, id)
			}
		}
		return result, true
	}

	switch level {
	case ALL:
		return nil, true
	case COMPANY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, false
		}
		ids, ok := s.GetOrgTerrIDs(companyID, true)
		return withAnchor(companyID, ids, ok)
	case COMPANY_ONLY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, false
		}
		ids, ok := s.GetOrgTerrIDs(companyID, false)
		return withAnchor(companyID, ids, ok)
	case DEPARTMENT:
		ids, ok := s.GetOrgTerrIDs(nodeID, false)
		return withAnchor(nodeID, ids, ok)
	case DEPARTMENT_ONLY, SELF:
		return []uint{nodeID}, true
	default:
		return nil, false
	}
}

// 安全获取组织架构树
func (s *Service) GetOrgTerr(nodeID uint, sub bool) (model.Organizational, bool) {
	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	if sub {
		if org, ok := permissionService.OrgTerrCache[nodeID]; ok {
			return *org, ok
		} else {
			return model.Organizational{}, false
		}
	} else {
		if org, ok := permissionService.OrgTerrNoSubsCache[nodeID]; ok {
			return *org, ok
		} else {
			return model.Organizational{}, false
		}
	}
}

// 安全获取多节点组织成员(去重)
func (s *Service) GetNodesUserIDs(nodeIDs []uint) ([]uint, bool) {
	if len(nodeIDs) == 0 {
		return nil, false
	}

	permissionService.mu.RLock()
	defer permissionService.mu.RUnlock()

	seen := make(map[uint]struct{})
	var CheckuserIDs []uint
	for _, v := range nodeIDs {
		UserIDsMap, ok := permissionService.NodeUserLevelCache[v]
		if !ok {
			continue
		}
		for k := range UserIDsMap {
			if _, exists := seen[k]; !exists {
				seen[k] = struct{}{}
				CheckuserIDs = append(CheckuserIDs, k)
			}
		}
	}

	return CheckuserIDs, true
}

// 更新缓存 部门成员 NodeUserLevelCache 删除成员
func (s *Service) CacheDelNodeUser(nodeID uint, userID uint) {
	permissionService.mu.Lock()
	defer permissionService.mu.Unlock()

	if _, ok := permissionService.NodeUserLevelCache[nodeID]; ok {
		delete(permissionService.NodeUserLevelCache[nodeID], userID)
	}
}

// levelForAuthority 角色→数据等级,与 Init 建缓存同口径:未配置(NONE/0)兜底 SELF。
// 运行时写缓存若不做这个兜底,同一成员的等级会在「入职后」与「重启后」不一致
// (影响可见范围与 is_admin 保底判定,行为随重启翻转)。调用方需自行持锁。
func levelForAuthority(AuthorityId uint) Level {
	lvl := permissionService.AuthorityLevelCache[AuthorityId]
	if lvl == Level(0) {
		lvl = SELF
	}
	return lvl
}

// 更新缓存 部门成员 NodeUserLevelCache 新增成员
func (s *Service) CacheAddNodeUser(nodeID uint, userID uint, AuthorityId uint) {
	permissionService.mu.Lock()
	defer permissionService.mu.Unlock()

	if permissionService.NodeUserLevelCache[nodeID] == nil {
		permissionService.NodeUserLevelCache[nodeID] = make(map[uint]Level)
	}

	permissionService.NodeUserLevelCache[nodeID][userID] = levelForAuthority(AuthorityId)
}

// 更新缓存 部门成员 NodeUserLevelCache 修改成员Level
func (s *Service) CacheUpdateNodeUserLevel(nodeID uint, userID uint, AuthorityId uint) {
	permissionService.mu.Lock()
	defer permissionService.mu.Unlock()

	if permissionService.NodeUserLevelCache[nodeID] == nil {
		permissionService.NodeUserLevelCache[nodeID] = make(map[uint]Level)
	}
	permissionService.NodeUserLevelCache[nodeID][userID] = levelForAuthority(AuthorityId)
}

/*
CheckPermissionNodeIds 辅助函数
  - 参数:Level 节点id 访问节点ids
  - 返回:bool
*/
func (s *Service) CheckPermissionNodeIds(level Level, nodeID uint, ToNodeIds []uint) bool {
	if level == ALL {
		return true
	}
	checkNodeIDs, ok := s.GetPermissionNodeIDs(level, nodeID)
	if !ok {
		return false
	}
	only, _, _ := utils.DiffSets(ToNodeIds, checkNodeIDs)
	return len(only) == 0
}

/*
CheckPermissionUserIds 辅助函数
  - 参数:Level 节点id 访问UserIds
  - 返回:bool
*/
func (s *Service) CheckPermissionUserIds(level Level, nodeID uint, userID uint, ToUserIds []uint) bool {
	if level == ALL {
		return true
	}
	if level == SELF {
		for _, targetUserID := range ToUserIds {
			if targetUserID != userID {
				return false
			}
		}
		return true
	}
	checkNodeIDs, ok := s.GetPermissionNodeIDs(level, nodeID)
	if !ok {
		return false
	}
	checkUserIDs, ok := s.GetNodesUserIDs(checkNodeIDs)
	if !ok {
		return false
	}
	only, _, _ := utils.DiffSets(ToUserIds, checkUserIDs)
	return len(only) == 0
}

// 判断当前用户是否有部门或用户权限
//   - 参数: JWT当前登录用户id JWT当前登录节点id 访问节点ids 访问用户ids
//   - 返回: bool
//   - 说明: ToNodeIds ToUserIds 不能同时为空
func (s *Service) CheckPermission(userID uint, nodeID uint, ToNodeIds []uint, ToUserIds []uint) bool {
	if len(ToNodeIds) == 0 && len(ToUserIds) == 0 {
		return false
	}
	level, ok := s.GetUserAuthorityLevel(userID, nodeID)
	if !ok {
		return false
	}

	if len(ToNodeIds) > 0 {
		ok = s.CheckPermissionNodeIds(level, nodeID, ToNodeIds)
	}

	if len(ToUserIds) > 0 && ok {
		ok = s.CheckPermissionUserIds(level, nodeID, userID, ToUserIds)
	}
	return ok
}

/*
节点管理员获取可支配角色列表
  - 参数:JWT当前登录用户id JWT当前登录节点id
  - 返回:[]*model.OrgAuthorityPermission , error
*/
func (s *Service) GetNodeAdminAuthorityList(userID uint, nodeID uint) (list []*model.OrgAuthorityPermission, err error) {
	level, ok := s.GetUserAuthorityLevel(userID, nodeID)
	if !ok {
		return nil, fmt.Errorf("用户权限不足")
	}
	return s.GetAuthorityListByLevel(level)
}

// GetAuthorityListByLevel 给定权限等级可支配的角色列表(同级及更窄)。
// 供调用方先算出有效等级(如含 is_admin 保底提升)再取范围,与按节点查缓存的入口分开。
func (s *Service) GetAuthorityListByLevel(level Level) (list []*model.OrgAuthorityPermission, err error) {
	var AuthorityIds []Level
	switch level {
	// case NONE:
	case ALL:
		AuthorityIds = []Level{NONE, ALL, COMPANY, COMPANY_ONLY, DEPARTMENT, DEPARTMENT_ONLY, SELF}
	case COMPANY:
		AuthorityIds = []Level{COMPANY, COMPANY_ONLY, DEPARTMENT, DEPARTMENT_ONLY, SELF}
	case COMPANY_ONLY:
		AuthorityIds = []Level{COMPANY_ONLY, DEPARTMENT, DEPARTMENT_ONLY, SELF}
	case DEPARTMENT:
		AuthorityIds = []Level{DEPARTMENT, DEPARTMENT_ONLY, SELF}
	case DEPARTMENT_ONLY:
		AuthorityIds = []Level{DEPARTMENT_ONLY, SELF}
	case SELF:
		AuthorityIds = []Level{SELF}

	default:
		return nil, fmt.Errorf("用户权限不足")
	}

	err = global.GVA_DB.Model(&model.OrgAuthorityPermission{}).Where("level in ?", AuthorityIds).Preload("Authority").Find(&list).Error
	return
}

/*
节点管理员获取可支配节点ids
- 参数:JWT当前登录用户id JWT当前登录节点id
- 返回:[]uint, error
*/
func (s *Service) GetNodeAdminNodeIds(userID uint, nodeID uint) (nodeIds []uint, err error) {
	level, ok := s.GetUserAuthorityLevel(userID, nodeID)
	if !ok {
		return nil, fmt.Errorf("用户权限不足")
	}
	switch level {
	case ALL:
		var Ids []uint
		global.GVA_DB.Model(&model.Organizational{}).Where("parent_id = ?", 0).Pluck("id", &Ids)
		for _, v := range Ids {
			o, ok := s.GetOrgTerrIDs(v, true)
			if ok {
				nodeIds = append(nodeIds, o...)
			}
		}
	case COMPANY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		nodeIds, ok := s.GetOrgTerrIDs(companyID, true)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		return nodeIds, nil
	case COMPANY_ONLY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		nodeIds, ok := s.GetOrgTerrIDs(companyID, false)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		return nodeIds, nil
	case DEPARTMENT:
		nodeIds, ok := s.GetOrgTerrIDs(nodeID, false)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		return nodeIds, nil
	case DEPARTMENT_ONLY:
		return []uint{nodeID}, nil

	default: //NONE SELF
		return nil, fmt.Errorf("用户权限不足")

	}
	return
}

/*
节点管理员获取可支配用户ids
- 参数:JWT当前登录用户id JWT当前登录节点id
- 返回:[]uint, error
*/
func (s *Service) GetNodeAdminUserIds(userID uint, nodeID uint) (userIds []uint, err error) {
	level, ok := s.GetUserAuthorityLevel(userID, nodeID)
	if !ok {
		return nil, fmt.Errorf("用户权限不足")
	}
	switch level {
	case ALL:
		var Ids []uint
		global.GVA_DB.Model(&model.Organizational{}).Where("parent_id = ?", 0).Pluck("id", &Ids)
		var nIds []uint
		for _, v := range Ids {
			o, ok := s.GetOrgTerrIDs(v, true)
			if ok {
				nIds = append(nIds, o...)
			}
		}
		userIds, ok = s.GetNodesUserIDs(nIds)
		if !ok {
			return nil, fmt.Errorf("用户权限不足")
		}

		return userIds, nil
	case COMPANY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		nIds, ok := s.GetOrgTerrIDs(companyID, true)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		userIds, ok := s.GetNodesUserIDs(nIds)
		if !ok {
			return nil, fmt.Errorf("用户权限不足")
		}
		return userIds, nil
	case COMPANY_ONLY:
		companyID, ok := s.GetNodeCompanyID(nodeID)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		nIds, ok := s.GetOrgTerrIDs(companyID, false)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		userIds, ok := s.GetNodesUserIDs(nIds)
		if !ok {
			return nil, fmt.Errorf("用户权限不足")
		}
		return userIds, nil
	case DEPARTMENT:
		nIds, ok := s.GetOrgTerrIDs(nodeID, false)
		if !ok {
			return nil, fmt.Errorf("获取公司失败")
		}
		userIds, ok := s.GetNodesUserIDs(nIds)
		if !ok {
			return nil, fmt.Errorf("用户权限不足")
		}
		return userIds, nil
	case DEPARTMENT_ONLY:
		userIds, ok := s.GetNodesUserIDs([]uint{nodeID})
		if !ok {
			return nil, fmt.Errorf("用户权限不足")
		}
		return userIds, nil
	case SELF:
		return []uint{userID}, nil

	default: //NONE
		return nil, fmt.Errorf("用户权限不足")
	}
}
