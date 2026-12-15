import { useQuery, keepPreviousData } from '@tanstack/react-query'
import { listLogs } from '../api'
import type { ListLogsRequest } from '../types'
import { NOTIFICATION_QUERY_KEY } from './use-channels'

// 通知记录分页（翻页时保留上一页数据，避免闪烁；不做轮询）
export const useLogs = (params: ListLogsRequest) => {
  return useQuery({
    queryKey: [NOTIFICATION_QUERY_KEY, 'logs', params],
    queryFn: () => listLogs(params),
    placeholderData: keepPreviousData,
  })
}
