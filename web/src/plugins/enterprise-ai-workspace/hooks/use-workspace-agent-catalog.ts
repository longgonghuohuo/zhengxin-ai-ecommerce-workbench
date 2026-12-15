import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { getAgentCategoryGroups } from '@/plugins/agent/api'
import { WORKSPACE_QUERY_KEY } from './use-workspace-today'

/** 企业能力目录：复用智能体中心的一级分类货架（权限隔离由后端完成）。 */
export function useWorkspaceAgentCatalog(enabled = true, limit = 200) {
  const userID = useAuthStore((state) => state.user?.ID ?? null)
  const orgID = useAuthStore((state) => state.user?.org_id ?? null)

  return useQuery({
    queryKey: [WORKSPACE_QUERY_KEY, { userID, orgID }, 'agent-catalog', { limit }],
    queryFn: () => getAgentCategoryGroups({ limit }),
    enabled,
    staleTime: 1000 * 60 * 2,
  })
}
