/**
 * 组织架构管理API
 */

import service from '@/lib/axios'
import type {
  Organization,
  CreateOrganizationRequest,
  UpdateOrganizationRequest,
  OrgBranding,
  SetOrgBrandingRequest,
} from '../types'

/**
 * 获取组织树
 */
export const getOrganizationalTree = async (): Promise<Organization[]> => {
  return service({
    url: '/org/getOrganizationalTree',
    method: 'get',
  })
}

/**
 * 创建组织
 */
export const createOrganizational = async (data: CreateOrganizationRequest): Promise<void> => {
  return service({
    url: '/org/createOrganizational',
    method: 'post',
    data,
  })
}

/**
 * 更新组织
 */
export const updateOrganizational = async (data: UpdateOrganizationRequest): Promise<void> => {
  return service({
    url: '/org/updateOrganizational',
    method: 'put',
    data,
  })
}

/**
 * 删除组织
 */
export const deleteOrganizational = async (id: number): Promise<void> => {
  return service({
    url: '/org/deleteOrganizational',
    method: 'delete',
    params: { ID: id },
  })
}

/**
 * 获取当前登录组织的有效品牌(名称+Logo)
 */
export const getOrgBranding = async (): Promise<OrgBranding> => {
  return service({
    url: '/org/getOrgBranding',
    method: 'get',
  })
}

/**
 * 设置组织品牌(仅超级管理员)
 */
export const setOrgBranding = async (data: SetOrgBrandingRequest): Promise<void> => {
  return service({
    url: '/org/setOrgBranding',
    method: 'post',
    data,
  })
}
