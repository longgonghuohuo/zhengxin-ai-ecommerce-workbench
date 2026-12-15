/**
 * 用户登录组织管理Hook
 */

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { getUserLoginList, changeLoginOrganization } from '../api'
import { useAuthStore } from '@/store/auth.store'
import { useRouterStore } from '@/store/router.store'
import { toast } from 'sonner'
import type { UserLoginOrganization } from '../types'

/**
 * 获取用户可登录组织列表
 */
export function useUserLoginOrganizations() {
  const user = useAuthStore((state) => state.user)

  return useQuery({
    queryKey: ['userLoginOrganizations', user?.ID],
    // 不 try/catch 吞错误:否则接口瞬时失败会以「成功+[]」落缓存,react-query 不重试、
    // isError 永远 false,团队负责人会在一次网络抖动后被误判为无权限且 5 分钟不恢复。
    queryFn: async () => {
      const data = await getUserLoginList()
      return Array.isArray(data) ? data : []
    },
    enabled: !!user?.ID,
    staleTime: 5 * 60 * 1000, // 5分钟
  })
}

/**
 * 切换登录组织
 */
export function useChangeLoginOrganization() {
  const queryClient = useQueryClient()
  const getUserInfo = useAuthStore((state) => state.getUserInfo)

  return useMutation({
    mutationFn: async (orgId: number) => {
      const response = await changeLoginOrganization({ org_id: orgId })
      return response
    },
    onSuccess: async () => {
      // 后端通过 Header 返回新 token，axios 拦截器会自动处理。
      // 这里额外刷新用户信息和动态菜单，确保当前组织展示、权限和路由都同步到新组织。
      await getUserInfo()
      await useRouterStore.getState().setDynamicRoutes()

      await queryClient.invalidateQueries({ queryKey: ['userLoginOrganizations'] })
      await queryClient.invalidateQueries()

      toast.success('组织切换成功')
    },
    onError: (error: unknown) => {
      console.error('切换组织失败:', error)
      toast.error(error instanceof Error ? error.message : '切换组织失败')
    },
  })
}

/**
 * 获取用户可切换的组织列表（包含当前组织的标识）
 */
export function useUserOrganizationsWithCurrent() {
  const user = useAuthStore((state) => state.user)
  const { data: allOrganizations, ...query } = useUserLoginOrganizations()

  // 确保 allOrganizations 是数组
  const safeOrganizations = Array.isArray(allOrganizations) ? allOrganizations : []

  // 标记当前组织，但不过滤没有角色的组织（给用户提示）
  const organizationsWithCurrent = safeOrganizations.map((org: UserLoginOrganization) => ({
    ...org,
    isCurrent: user?.org_id ? org.org_id === user.org_id : false,
    hasRole: !!(org.authority_id && org.authority_id > 0), // 添加角色状态标识
  }))

  return {
    ...query,
    data: organizationsWithCurrent,
  }
}

/**
 * 获取当前用户的其他可登录组织（排除当前组织）
 */
export function useOtherLoginOrganizations() {
  const { data: organizationsWithCurrent, ...query } = useUserOrganizationsWithCurrent()

  // 确保是数组并过滤非当前组织
  const safeOrganizations = Array.isArray(organizationsWithCurrent) ? organizationsWithCurrent : []
  const otherOrganizations = safeOrganizations.filter((org) => !org.isCurrent)

  return {
    ...query,
    data: otherOrganizations,
  }
}

/**
 * 获取当前登录的组织信息
 */
export function useCurrentOrganization() {
  const { data: organizationsWithCurrent, ...query } = useUserOrganizationsWithCurrent()

  // 确保是数组并查找当前登录的组织
  const safeOrganizations = Array.isArray(organizationsWithCurrent) ? organizationsWithCurrent : []
  const currentOrganization = safeOrganizations.find((org) => org.isCurrent)

  return {
    ...query,
    data: currentOrganization,
  }
}
