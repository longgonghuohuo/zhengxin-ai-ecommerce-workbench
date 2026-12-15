import service from '@/lib/axios'
import type { PageResult } from '@/types'

import type {
  Authority,
  AuthorityListRequest,
  CreateAuthorityRequest,
  UpdateAuthorityRequest,
} from '../types'

// ================= API 路径常量 =================

const API_PREFIX = '/authority'

// ==================== 权限管理 API ====================

/**
 * 获取权限列表
 */
export const getAuthorityList = async (
  params?: AuthorityListRequest
): Promise<PageResult<Authority>> => {
  return service.post(`${API_PREFIX}/getAuthorityList`, params || {})
}

/**
 * 创建权限
 */
export const createAuthority = async (data: CreateAuthorityRequest): Promise<Authority> => {
  return service.post(`${API_PREFIX}/createAuthority`, data)
}

/**
 * 更新权限
 */
export const updateAuthority = async (data: UpdateAuthorityRequest): Promise<Authority> => {
  return service.post(`${API_PREFIX}/updateAuthority`, data)
}

/**
 * 删除权限
 */
export const deleteAuthority = async (authorityId: number): Promise<void> => {
  return service.post(`${API_PREFIX}/deleteAuthority`, { authorityId })
}

/**
 * 根据ID获取权限详情
 */
export const getAuthorityById = async (authorityId: number): Promise<Authority> => {
  return service.post(`${API_PREFIX}/getAuthorityList`, { authorityId })
}

/**
 * 设置权限API
 */
export const setDataAuthority = async (data: {
  authorityId: number
  dataAuthorityId: number[]
}): Promise<void> => {
  return service.post(`${API_PREFIX}/setDataAuthority`, data)
}

/**
 * 复制权限
 */
export const copyAuthority = async (data: {
  authority: CreateAuthorityRequest
  oldAuthorityId: number
}): Promise<Authority> => {
  return service.post(`${API_PREFIX}/copyAuthority`, data)
}
