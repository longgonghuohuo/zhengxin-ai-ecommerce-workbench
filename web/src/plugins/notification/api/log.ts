import service from '@/lib/axios'
import type { PageResult } from '@/types'
import type { NotificationLog, ListLogsRequest } from '../types'

const PREFIX = '/notification'

// 分页获取通知记录（后端返回 { list, total, page, pageSize }，剥包装兜底空列表）
export const listLogs = async (
  params: ListLogsRequest
): Promise<PageResult<NotificationLog>> => {
  const response: PageResult<NotificationLog> = await service({
    url: `${PREFIX}/listLogs`,
    method: 'get',
    params,
  })
  return {
    list: response?.list ?? [],
    total: response?.total ?? 0,
    page: response?.page ?? params.page,
    pageSize: response?.pageSize ?? params.pageSize,
  }
}
