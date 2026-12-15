import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import {
  listScheduledTasks,
  listSchedulerEntries,
  createScheduledTask,
  updateScheduledTask,
  deleteScheduledTask,
  toggleScheduledTask,
  clearTaskError,
} from '../api'
import { TASK_MONITOR_QUERY_KEY } from './use-queues'

const SCHEDULED_KEY = [TASK_MONITOR_QUERY_KEY, 'scheduled']
const SCHEDULER_ENTRIES_KEY = [TASK_MONITOR_QUERY_KEY, 'scheduler-entries']

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 定时任务列表（本平台 DB 管理的）
export const useScheduledTasks = () => {
  return useQuery({
    queryKey: SCHEDULED_KEY,
    queryFn: listScheduledTasks,
  })
}

// 运行中的全部定时任务（含各插件在代码里硬注册的，来自 asynq Inspector）
export const useSchedulerEntries = () => {
  return useQuery({
    queryKey: SCHEDULER_ENTRIES_KEY,
    queryFn: listSchedulerEntries,
    refetchInterval: 15000,
  })
}

// 创建
export const useCreateScheduledTask = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createScheduledTask,
    onSuccess: () => {
      toast.success('创建成功')
      qc.invalidateQueries({ queryKey: SCHEDULED_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '创建失败')),
  })
}

// 更新
export const useUpdateScheduledTask = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: updateScheduledTask,
    onSuccess: () => {
      toast.success('更新成功')
      qc.invalidateQueries({ queryKey: SCHEDULED_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '更新失败')),
  })
}

// 删除
export const useDeleteScheduledTask = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteScheduledTask,
    onSuccess: () => {
      toast.success('删除成功')
      qc.invalidateQueries({ queryKey: SCHEDULED_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '删除失败')),
  })
}

// 清除某 task type 的报错记录
export const useClearTaskError = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: clearTaskError,
    onSuccess: () => {
      toast.success('已清除报错记录')
      qc.invalidateQueries({ queryKey: SCHEDULER_ENTRIES_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '清除失败')),
  })
}

// 启停
export const useToggleScheduledTask = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: toggleScheduledTask,
    onSuccess: (t) => {
      toast.success(t.enabled ? '已启用' : '已停用')
      qc.invalidateQueries({ queryKey: SCHEDULED_KEY })
    },
    onError: (e) => toast.error(errMsg(e, '操作失败')),
  })
}
