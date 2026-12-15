import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { listServers, pauseQueue, unpauseQueue, enqueueNow } from '../api'
import { TASK_MONITOR_QUERY_KEY } from './use-queues'

const errMsg = (e: unknown, fallback: string) =>
  e instanceof Error ? e.message : fallback

// 存活 worker 服务进程列表（10s 轮询）
export const useServers = () => {
  return useQuery({
    queryKey: [TASK_MONITOR_QUERY_KEY, 'servers'],
    queryFn: listServers,
    refetchInterval: 10000,
  })
}

// 暂停队列
export const usePauseQueue = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: pauseQueue,
    onSuccess: () => {
      toast.success('已暂停队列')
      qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'queues'] })
    },
    onError: (e) => toast.error(errMsg(e, '暂停失败')),
  })
}

// 恢复队列
export const useUnpauseQueue = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: unpauseQueue,
    onSuccess: () => {
      toast.success('已恢复队列')
      qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'queues'] })
    },
    onError: (e) => toast.error(errMsg(e, '恢复失败')),
  })
}

// 立即入队一次
export const useEnqueueNow = () => {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: enqueueNow,
    onSuccess: (result) => {
      toast.success(`已入队，id=${result.taskId}`)
      qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'tasks'] })
      qc.invalidateQueries({ queryKey: [TASK_MONITOR_QUERY_KEY, 'queues'] })
    },
    onError: (e) => toast.error(errMsg(e, '入队失败')),
  })
}
