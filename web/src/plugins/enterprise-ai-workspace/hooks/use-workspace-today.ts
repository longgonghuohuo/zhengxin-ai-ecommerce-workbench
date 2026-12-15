import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { getWorkspaceToday } from '../api'
import { isForbiddenError } from '../lib/workspace-errors'

export const WORKSPACE_QUERY_KEY = 'enterprise-ai-workspace'

/** 首页「今日工作」：当前用户角色的模板 + 实时推导状态。 */
export function useWorkspaceToday(enabled = true) {
  const userID = useAuthStore((state) => state.user?.ID ?? null)
  const authorityID = useAuthStore((state) => state.user?.authorityId ?? null)

  return useQuery({
    queryKey: [WORKSPACE_QUERY_KEY, { userID, authorityID }, 'today'],
    queryFn: getWorkspaceToday,
    enabled,
    retry: (failureCount, error) => !isForbiddenError(error) && failureCount < 1,
  })
}
