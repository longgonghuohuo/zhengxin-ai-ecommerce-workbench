/**
 * 组织成员相关类型定义
 */

/**
 * 用户信息
 */
export interface User {
  ID: number
  nickName: string
  userName?: string
  email?: string
  phone?: string
  headerImg?: string // 对齐后端 SysUser.headerImg(原写成 avatar 是幽灵字段)
  enable?: number // 用户状态：1正常 2冻结
}

/**
 * 权限角色信息
 */
export interface Authority {
  CreatedAt: string
  UpdatedAt: string
  DeletedAt?: string | null
  authorityId: number
  authorityName: string
  parentId: number
  dataAuthorityId?: number | null
  children?: Authority[] | null
  menus?: unknown[] | null
  defaultRouter: string
}

/**
 * 组织成员信息
 */
export interface OrganizationMember {
  // OrgOrganizationalUser join 行:后端只返回 org_id/user_id/authority_id/is_admin + Preload 的 user/authority
  ID?: number // join 行通常不返回主键,标可选;列表 key 优先用 user_id
  user_id: number
  org_id: number
  authority_id: number | null // 未设角色时后端为 null
  is_admin: boolean
  user?: User | null // 成员被软删时后端 Preload 返回 null,标可空避免解引用崩溃
  authority?: Authority | null
}

/**
 * 权限角色列表项
 */
export interface AuthorityListItem {
  authority_id?: number
  authority?: Authority
  level?: number
  parent_id?: number
}

/**
 * 组织成员查询参数
 */
export interface OrganizationMemberParams {
  ID: number
  page: number
  pageSize: number
}

/**
 * 用户登录组织信息
 */
export interface UserLoginOrganization {
  org_id: number
  user_id: number
  authority_id: number | null
  is_admin: boolean
  organizational: import('./organization').Organization
  authority: Authority | null
  isCurrent?: boolean // 是否为当前登录的组织
  hasRole?: boolean // 是否有角色
}

/**
 * 加入组织成员请求
 */
export interface JoinOrganizationMemberRequest {
  org_id: number
  user_ids: number[]
}

/**
 * 移除组织成员请求
 */
export interface RemoveOrganizationMemberRequest {
  org_id: number
  user_ids: number[]
}

/**
 * 设置组织成员权限请求
 */
export interface SetOrganizationMemberAuthorityRequest {
  user_ids: number[]
  org_id: number
  authority_id: number
}

/**
 * 设置节点管理员请求
 */
export interface SetNodeAdminRequest {
  user_id: number
  org_id: number
  is_admin: boolean
}

/**
 * 切换登录组织请求
 */
export interface ChangeLoginOrgRequest {
  orgId: number
}

/**
 * 用户加入表单数据
 */
export interface UserJoinFormData {
  user_ids: number[]
}
