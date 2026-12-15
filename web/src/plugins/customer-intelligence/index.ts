export * from './api'
export * from './components'
export * from './hooks'
export * from './pages'
export * from './types'
export * from './fixtures'

export const CUSTOMER_INTELLIGENCE_PLUGIN_INFO = {
  name: 'customer-intelligence',
  version: '0.2.0',
  description: '客户情报、经理分配、周跟进与服务端隔离的客户/会议 AI 对谈',
  dataSource: 'shared-rest-v1',
  writesCustomerData: true,
} as const
