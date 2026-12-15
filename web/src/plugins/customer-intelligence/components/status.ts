import type { ManagerStatus, SourceStatus, SourceType } from '../types'

const managerLabels: Record<ManagerStatus, string> = {
  confirmed: '已确认',
  no_owner: '确认未分配',
  pending: '待人工确认',
  historical: '历史归属',
}

const sourceLabels: Record<SourceStatus, string> = {
  healthy: '健康',
  stale: '数据过期',
  missing: '来源缺失',
  error: '来源异常',
  unknown: '待确认',
}

const sourceTypeLabels: Record<SourceType, string> = {
  chat: '聊天',
  meeting: '会议',
  manual: '人工材料',
}

export const managerStatusLabel = (status: ManagerStatus): string => managerLabels[status]

export const sourceStatusLabel = (status: SourceStatus): string => sourceLabels[status]

export const sourceTypeLabel = (sourceType: SourceType): string => sourceTypeLabels[sourceType]
