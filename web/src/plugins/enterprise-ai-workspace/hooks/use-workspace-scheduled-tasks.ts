import { useQuery } from '@tanstack/react-query'
import { useAuthStore } from '@/store/auth.store'
import { listScheduledTasks } from '@/plugins/agent/api/scheduled-task'
import { WORKSPACE_QUERY_KEY } from './use-workspace-today'

/** 首页/每日执行「今日执行」：当前用户的定时任务。 */
export function useWorkspaceScheduledTasks(enabled = true) {
  const userID = useAuthStore((state) => state.user?.ID ?? null)

  return useQuery({
    queryKey: [WORKSPACE_QUERY_KEY, { userID }, 'scheduled-tasks'],
    queryFn: () => listScheduledTasks(),
    enabled,
  })
}
