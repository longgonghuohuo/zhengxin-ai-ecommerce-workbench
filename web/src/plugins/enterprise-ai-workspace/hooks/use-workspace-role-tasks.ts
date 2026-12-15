import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  createWorkspaceRoleTask,
  deleteWorkspaceRoleTask,
  getWorkspaceRoleTaskList,
  updateWorkspaceRoleTask,
} from '../api'
import type { WorkspaceRoleTaskInput } from '../types'
import { WORKSPACE_QUERY_KEY } from './use-workspace-today'

const ROLE_TASKS_KEY = [WORKSPACE_QUERY_KEY, 'role-tasks'] as const

/** 管理员：按角色读取岗位工作模板。 */
export function useWorkspaceRoleTasks(authorityId: number | undefined, enabled = true) {
  return useQuery({
    queryKey: [...ROLE_TASKS_KEY, { authorityId: authorityId ?? 0 }],
    queryFn: () => getWorkspaceRoleTaskList(authorityId ? { authorityId } : {}),
    enabled,
  })
}

/** 管理员：模板新建 / 更新 / 删除；成功后同时失效模板列表与今日工作。 */
export function useWorkspaceRoleTaskMutations() {
  const queryClient = useQueryClient()
  const invalidate = () => {
    queryClient.invalidateQueries({ queryKey: ROLE_TASKS_KEY })
    queryClient.invalidateQueries({
      predicate: (query) =>
        Array.isArray(query.queryKey) &&
        query.queryKey[0] === WORKSPACE_QUERY_KEY &&
        query.queryKey.includes('today'),
    })
  }
  const onError = (action: string) => (error: unknown) => {
    const message = error instanceof Error ? error.message : String(error)
    toast.error(`${action}失败：${message}`)
  }

  const create = useMutation({
    mutationFn: (data: WorkspaceRoleTaskInput) => createWorkspaceRoleTask(data),
    onSuccess: () => {
      toast.success('模板已创建')
      invalidate()
    },
    onError: onError('创建模板'),
  })
  const update = useMutation({
    mutationFn: (data: WorkspaceRoleTaskInput & { ID: number }) => updateWorkspaceRoleTask(data),
    onSuccess: () => {
      toast.success('模板已更新')
      invalidate()
    },
    onError: onError('更新模板'),
  })
  const remove = useMutation({
    mutationFn: (id: number) => deleteWorkspaceRoleTask(id),
    onSuccess: () => {
      toast.success('模板已删除')
      invalidate()
    },
    onError: onError('删除模板'),
  })

  return { create, update, remove }
}
