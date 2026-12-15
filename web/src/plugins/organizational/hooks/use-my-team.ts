/**
 * 「我的团队」页面数据 Hooks(团队负责人自助控制台)
 */

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { useAuthStore } from '@/store/auth.store'
import {
  createInvite,
  disableInvite,
  getInviteList,
  getMemberPointsList,
  getOrganizationalMember,
  getOrganizationPointBalance,
  getPointsRechargeConfig,
  resetMemberPointsUsed,
  setMemberPointsLimit,
} from '../api'
import type { CreateInviteRequest, SetMemberPointsLimitRequest } from '../types'
import { useCurrentOrganization } from './useUserLoginOrganizations'

/**
 * 当前登录团队 + 是否有管理权(团队负责人 is_admin 或超管 888)
 */
export function useMyTeam() {
  const user = useAuthStore((state) => state.user)
  const { data: currentOrg, isLoading } = useCurrentOrganization()

  const isSuperAdmin = user?.authorityId === 888
  const isTeamLeader = !!currentOrg?.is_admin

  return {
    orgId: currentOrg?.org_id ?? user?.org_id,
    orgName: currentOrg?.organizational?.name ?? '',
    orgLogo: currentOrg?.organizational?.logo ?? '',
    orgBrandEnabled: currentOrg?.organizational?.brandEnabled ?? false,
    isSuperAdmin,
    isTeamLeader,
    canManage: isSuperAdmin || isTeamLeader,
    isLoading,
  }
}

/**
 * 团队账户余额(分)
 */
export function useTeamBalance(orgId?: number) {
  return useQuery({
    queryKey: ['orgPointsBalance', orgId],
    queryFn: () => getOrganizationPointBalance(orgId),
    enabled: !!orgId,
  })
}

/**
 * 团队成员列表(一次拉全量,团队规模可控)
 */
export function useTeamMembers(orgId?: number) {
  return useQuery({
    queryKey: ['organizationMembers', orgId],
    queryFn: async () => {
      const res = await getOrganizationalMember({ ID: orgId!, page: 1, pageSize: 1000 })
      return res.list ?? []
    },
    enabled: !!orgId,
  })
}

/**
 * 团队成员消费额度列表(金额,分)
 */
export function useTeamMemberPoints(orgId?: number) {
  return useQuery({
    queryKey: ['memberPointsList', orgId],
    queryFn: () => getMemberPointsList(orgId!),
    enabled: !!orgId,
  })
}

/**
 * 团队邀请记录列表
 */
export function useTeamInvites(orgId?: number, enabled = true) {
  return useQuery({
    queryKey: ['orgInvites', orgId],
    queryFn: () => getInviteList(orgId!),
    enabled: !!orgId && enabled,
  })
}

/**
 * 充值配置(金额汇率)
 */
export function usePointsRechargeConfig() {
  return useQuery({
    queryKey: ['pointsRechargeConfig'],
    queryFn: getPointsRechargeConfig,
    staleTime: 10 * 60 * 1000,
  })
}

/**
 * 创建邀请链接
 */
export function useCreateInvite() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: CreateInviteRequest) => createInvite(data),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({ queryKey: ['orgInvites', variables.orgNodeId] })
      toast.success('邀请链接已生成')
    },
    onError: (error: Error) => {
      toast.error(error?.message || '创建邀请失败')
    },
  })
}

/**
 * 停用邀请链接
 */
export function useDisableInvite(orgId?: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (id: number) => disableInvite(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['orgInvites', orgId] })
      toast.success('邀请已停用')
    },
    onError: (error: Error) => {
      toast.error(error?.message || '停用邀请失败')
    },
  })
}

/**
 * 设置成员消费额度上限(入参 pointsLimit 单位为「分」,由调用方将元 ×100 后传入)
 */
export function useSetMemberPointsLimit(orgId?: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (data: SetMemberPointsLimitRequest) => setMemberPointsLimit(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['memberPointsList', orgId] })
      toast.success('额度已更新')
    },
    onError: (error: Error) => {
      toast.error(error?.message || '设置额度失败')
    },
  })
}

/**
 * 重置成员已用额度
 */
export function useResetMemberPointsUsed(orgId?: number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (userId: number) => resetMemberPointsUsed(orgId!, userId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['memberPointsList', orgId] })
      toast.success('已重置该成员的已用额度')
    },
    onError: (error: Error) => {
      toast.error(error?.message || '重置失败')
    },
  })
}
