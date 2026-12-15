import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  listTasks,
  getTaskDetail,
  listTaskTypes,
  runTask,
  deleteTask,
  archiveTask,
  cancelTask,
  batchTaskAction,
} from '../api'
import type { ListTasksParams, TaskDetailParams } from '../types'
import { TASK_MONITOR_QUERY_KEY } from './use-queues'

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 任务列表（分页，5s 轮询保持实时）
export const useTasks = (params: ListTasksParams, enabled = true) => {
  return useQuery({
    queryKey: [TASK_MONITOR_QUERY_KEY, 'tasks', params],
    queryFn: () => listTasks(params),
    enabled: enabled && !!params.queue && !!params.state,
    refetchInterval: 5000,
  })
}

// 任务详情
export const useTaskDetail = (params: TaskDetailParams | null) => {
  return useQuery({
    queryKey: [TASK_MONITOR_QUERY_KEY, 'task-detail', params?.queue, params?.taskId],
    queryFn: () => getTaskDetail(params as TaskDetailParams),
    enabled: !!params?.queue && !!params?.taskId,
  })
}

// task type 注册元数据（静态，缓存长）
export const useTaskTypes = () => {
  return useQuery({
    queryKey: [TASK_MONITOR_QUERY_KEY, 'task-types'],
    queryFn: listTaskTypes,
    staleTime: 5 * 60 * 1000,
  })
}

// 任务操作 mutation（重试/删除/归档/取消/批量）
export const useTaskActions = () => {
  const qc = useQueryClient()
  const invalidate = () => {
    qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'tasks'] })
    qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'queues'] })
  }

  const runMutation = useMutation({
    mutationFn: runTask,
    onSuccess: () => {
      toast.success('已重新入队')
      invalidate()
    },
    onError: (e) => toast.error(errMsg(e, '重试失败')),
  })

  const deleteMutation = useMutation({
    mutationFn: deleteTask,
    onSuccess: () => {
      toast.success('已删除任务')
      invalidate()
    },
    onError: (e) => toast.error(errMsg(e, '删除失败')),
  })

  const archiveMutation = useMutation({
    mutationFn: archiveTask,
    onSuccess: () => {
      toast.success('已归档任务')
      invalidate()
    },
    onError: (e) => toast.error(errMsg(e, '归档失败')),
  })

  const cancelMutation = useMutation({
    mutationFn: cancelTask,
    onSuccess: () => {
      toast.success('已发送取消信号')
      invalidate()
    },
    onError: (e) => toast.error(errMsg(e, '取消失败')),
  })

  const batchMutation = useMutation({
    mutationFn: batchTaskAction,
    onSuccess: (count) => {
      toast.success(`批量操作完成，影响 ${count} 条`)
      invalidate()
    },
    onError: (e) => toast.error(errMsg(e, '批量操作失败')),
  })

  return { runMutation, deleteMutation, archiveMutation, cancelMutation, batchMutation }
}
