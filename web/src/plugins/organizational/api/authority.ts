/**
 * 权限管理API
 */

import service from '@/lib/axios'
import type { Authority, AuthorityListItem } from '../types'

/**
 * 获取系统权限角色列表
 */
export const getSysAuthorityList = async (): Promise<AuthorityListItem[]> => {
  return service({
    url: '/org/getSysAuthorityList',
    method: 'get',
  })
}

/**
 * 同步系统权限角色
 */
export const syncAuthority = async (): Promise<void> => {
  return service({
    url: '/org/syncAuthority',
    method: 'put',
  })
}

/**
 * 设置权限角色级别
 */
export const setAuthorityLevel = async (data: {
  authorityId: number
  level: number
}): Promise<void> => {
  return service({
    url: '/org/setAuthorityLevel',
    method: 'put',
    data: {
      authority_id: data.authorityId,
      level: data.level,
    },
  })
}

/**
 * 获取节点管理员可支配角色列表
 * @param orgNodeId 目标组织节点;传入后按该节点(沿祖先找管理员锚点)计算,
 *                  与后端分配校验同口径。不传则按当前登录节点。
 */
export const getNodeAdminAuthorityList = async (orgNodeId?: number): Promise<AuthorityListItem[]> => {
  return service({
    url: '/org/getNodeAdminAuthorityList',
    method: 'get',
    params: orgNodeId ? { orgNodeId } : undefined,
  })
}

/** 获取当前登录角色的全部后代角色，专用于邀请注册。 */
export const getInviteAuthorityList = async (orgNodeId: number): Promise<Authority[]> => {
  return service({
    url: '/org/getInviteAuthorityList',
    method: 'get',
    params: { orgNodeId },
  })
}
