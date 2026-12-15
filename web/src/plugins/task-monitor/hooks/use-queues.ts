import { useQuery } from '@tanstack/react-query'
import { getQueueOverview } from '../api'

export const TASK_MONITOR_QUERY_KEY = 'task-monitor'

// 队列总览：5s 轮询
export const useQueues = () => {
  return useQuery({
    queryKey: [TASK_MONITOR_QUERY_KEY, 'queues'],
    queryFn: getQueueOverview,
    refetchInterval: 5000,
  })
}
