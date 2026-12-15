// 通知中心 - 通知记录类型定义
// 后端 NotificationLog 不继承 GVA_MODEL，字段 json tag 为小写 id/createdAt

import type { PageInfo } from '@/types'

// 通知级别
export type NotificationLevel = 'info' | 'warning' | 'error'

// 通知记录状态
export type NotificationLogStatus = 'sent' | 'partial' | 'failed' | 'skipped'

// 通知记录
export interface NotificationLog {
  id: number
  title: string
  content: string
  level: NotificationLevel
  dedupKey: string
  channelsTried: string // 本次尝试的渠道名，逗号分隔
  successCount: number
  failCount: number
  status: NotificationLogStatus
  detail: string // 各渠道失败原因摘要
  createdAt: string
}

// 通知记录分页查询参数
export type ListLogsRequest = PageInfo
