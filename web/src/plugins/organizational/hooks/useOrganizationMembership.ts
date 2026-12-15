/**
 * 组织成员关系管理Hook
 */

import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  joinOrganizationalMember,
  setMemberAuthority,
  setNodeAdmin,
  removeOrganizationalMember,
  changeLoginOrganization,
} from '../api'
import { toast } from 'sonner'

/**
 * 加入组织（只建立成员关系）
 */
export function useJoinOrganization() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: { user_ids: number[]; org_id: number }) => {
      return await joinOrganizationalMember(data)
    },
    onSuccess: () => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      toast.success('成功加入组织')
    },
    onError: (error: any) => {
      toast.error(error?.message || '加入组织失败')
    },
  })
}

/**
 * 加入组织并设置角色
 */
export function useJoinOrganizationWithRole() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: { user_ids: number[]; org_id: number; authority_id: number }) => {
      // 1. 先加入组织
      await joinOrganizationalMember({
        user_ids: data.user_ids,
        org_id: data.org_id,
      })

      // 2. 设置角色
      await setMemberAuthority({
        user_ids: data.user_ids,
        org_id: data.org_id,
        authority_id: data.authority_id,
      })

      return { success: true }
    },
    onSuccess: () => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      toast.success('成功加入组织并设置角色')
    },
    onError: (error: any) => {
      toast.error(error?.message || '加入组织失败')
    },
  })
}

/**
 * 加入组织、设置角色并立即切换
 */
export function useJoinAndSwitchOrganization() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: {
      user_ids: number[]
      org_id: number
      authority_id: number
      switch_immediately?: boolean // 是否立即切换
    }) => {
      // 1. 先加入组织
      await joinOrganizationalMember({
        user_ids: data.user_ids,
        org_id: data.org_id,
      })

      // 2. 设置角色
      await setMemberAuthority({
        user_ids: data.user_ids,
        org_id: data.org_id,
        authority_id: data.authority_id,
      })

      // 3. 如果需要立即切换（且只有一个用户）
      if (data.switch_immediately && data.user_ids.length === 1) {
        await changeLoginOrganization({
          org_id: data.org_id,
        })
      }

      return { success: true }
    },
    onSuccess: (_, variables) => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })

      if (variables.switch_immediately) {
        toast.success('成功加入组织并切换，页面即将刷新')
        setTimeout(() => {
          window.location.reload()
        }, 1000)
      } else {
        toast.success('成功加入组织并设置角色')
      }
    },
    onError: (error: any) => {
      toast.error(error?.message || '操作失败')
    },
  })
}

/**
 * 移除组织成员
 */
export function useRemoveFromOrganization() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: { user_ids: number[]; org_id: number }) => {
      return await removeOrganizationalMember(data)
    },
    onSuccess: () => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      toast.success('成功移除组织成员')
    },
    onError: (error: any) => {
      toast.error(error?.message || '移除成员失败')
    },
  })
}

/**
 * 设置组织成员角色
 */
export function useSetMemberAuthority() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: { user_ids: number[]; org_id: number; authority_id: number }) => {
      return await setMemberAuthority(data)
    },
    onSuccess: () => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      toast.success('成功设置成员角色')
    },
    onError: (error: any) => {
      toast.error(error?.message || '设置角色失败')
    },
  })
}

/**
 * 设置节点管理员
 */
export function useSetNodeAdmin() {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: { user_id: number; org_id: number; is_admin: boolean }) => {
      return await setNodeAdmin(data)
    },
    onSuccess: () => {
      // 刷新相关查询
      queryClient.invalidateQueries({ queryKey: ['organizationMembers'] })
      queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      toast.success('成功设置节点管理员')
    },
    onError: (error: any) => {
      toast.error(error?.message || '设置管理员失败')
    },
  })
}
