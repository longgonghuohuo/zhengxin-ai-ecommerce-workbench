/**
 * 团队邀请注册API
 */

import service from '@/lib/axios'
import type {
  CreateInviteRequest,
  InviteInfo,
  InviteItem,
  OrgInvite,
  RegisterByInviteRequest,
} from '../types'

export interface CreateOrgMemberRequest {
  orgNodeId: number
  authorityId: number
  username: string
  password: string
  nickName: string
  phone?: string
  email?: string
}

export const createOrgMember = async (data: CreateOrgMemberRequest): Promise<void> => {
  await service({ url: '/org/createOrgMember', method: 'post', data })
}

/**
 * 创建团队邀请链接(超管或团队负责人)
 */
export const createInvite = async (data: CreateInviteRequest): Promise<OrgInvite> => {
  return service({
    url: '/org/createInvite',
    method: 'post',
    data,
  })
}

/**
 * 获取团队邀请记录列表
 */
export const getInviteList = async (orgNodeId: number): Promise<InviteItem[]> => {
  return service({
    url: '/org/getInviteList',
    method: 'get',
    params: { orgNodeId },
  })
}

/**
 * 停用邀请链接
 */
export const disableInvite = async (id: number): Promise<void> => {
  await service({
    url: '/org/disableInvite',
    method: 'post',
    data: { id },
  })
}

/**
 * 凭邀请码查看团队信息(公开接口,注册页用)
 */
export const getInviteInfo = async (code: string): Promise<InviteInfo> => {
  return service({
    url: '/org/getInviteInfo',
    method: 'get',
    params: { code },
  })
}

/**
 * 凭邀请码注册新用户并加入团队(公开接口)
 */
export const registerByInvite = async (data: RegisterByInviteRequest): Promise<void> => {
  await service({
    url: '/org/registerByInvite',
    method: 'post',
    data,
  })
}
