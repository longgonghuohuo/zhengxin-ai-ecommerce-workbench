import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { getAgentSessionList } from '@/plugins/agent/api'
import { WORKSPACE_QUERY_KEY } from './use-workspace-today'

/** 首页「进行中事项」：当前用户最近更新的会话。 */
export function useWorkspaceSessions(pageSize = 6, enabled = true) {
  const userID = useAuthStore((state) => state.user?.ID ?? null)

  return useQuery({
    queryKey: [WORKSPACE_QUERY_KEY, { userID }, 'sessions', { pageSize }],
    queryFn: () => getAgentSessionList({ page: 1, pageSize }),
    enabled,
  })
}
