/**
 * 组织成员管理API
 */

import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type { OrganizationMember, UserLoginOrganization } from '../types'

/**
 * 获取当前企业的在职成员候选(用于把人分配进部门)
 *
 * 必须用这个接口而不是平台级 /user/getUserList —— 后者是全表查询、不做企业过滤,
 * 且返回邮箱手机号,企业管理员调它等于看到全平台所有账号的联系方式。
 * 本接口按 JWT 里的企业过滤,只返回 ID 与昵称。
 */
export const getTenantMemberCandidates = async (): Promise<
  Array<{ ID: number; nickName: string }>
> => {
  return service({ url: '/org/getUser', method: 'get' })
}

/**
 * 获取组织成员（分页）
 */
export const getOrganizationalMember = async (params: {
  ID: number
  page?: number
  pageSize?: number
}): Promise<PageResult<OrganizationMember> & { canManage: boolean }> => {
  return service({
    url: '/org/getOrganizationalMember',
    method: 'get',
    params,
  })
}

/**
 * 添加组织成员
 */
export const joinOrganizationalMember = async (data: {
  user_ids: number[]
  org_id: number
}): Promise<void> => {
  return service({
    url: '/org/joinOrganizationalMember',
    method: 'post',
    data,
  })
}

/**
 * 移除组织成员
 */
export const removeOrganizationalMember = async (data: {
  user_ids: number[]
  org_id: number
}): Promise<void> => {
  return service({
    url: '/org/removeOrganizationalMember',
    method: 'delete',
    data,
  })
}

/**
 * 设置组织成员权限
 */
export const setMemberAuthority = async (data: {
  user_ids: number[]
  org_id: number
  authority_id: number
}): Promise<void> => {
  return service({
    url: '/org/setOrganizationalMemberAuthority',
    method: 'put',
    data,
  })
}

/**
 * 设置节点管理员
 */
export const setNodeAdmin = async (data: {
  user_id: number
  org_id: number
  is_admin: boolean
}): Promise<void> => {
  return service({
    url: '/org/setNodeAdmin',
    method: 'put',
    data,
  })
}

/**
 * 获取用户登录组织列表
 */
export const getUserLoginList = async (): Promise<UserLoginOrganization[]> => {
  return service({
    url: '/org/getUserLoginList',
    method: 'get',
  })
}

/**
 * 获取用户当前登录组织
 */
export const getUserLoginOrganization = async (): Promise<UserLoginOrganization> => {
  return service({
    url: '/org/getUserLoginOrganization',
    method: 'get',
  })
}

/**
 * 切换登录组织
 */
export const switchLoginOrganization = async (organizationId: number): Promise<void> => {
  return service({
    url: '/org/switchLoginOrganization',
    method: 'post',
    data: { organizationId },
  })
}

/**
 * 切换登录组织（新方法名）
 */
export const changeLoginOrganization = async (data: { org_id: number }): Promise<void> => {
  return service({
    url: '/org/changeLoginOrg',
    method: 'put',
    data: { orgId: data.org_id },
  })
}
