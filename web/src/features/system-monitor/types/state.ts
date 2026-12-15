// ================= 状态管理相关类型 =================

import type { ServerState } from './server'
import type { SystemConfig } from './config'

/**
 * 系统监控状态
 */
export interface SystemMonitorState {
  // 服务器状态
  serverState: ServerState | null
  loading: boolean

  // 系统配置
  systemConfig: SystemConfig | null
  configLoading: boolean

  // 自动刷新
  autoRefresh: boolean
  refreshInterval: number

  // 操作方法
  fetchServerState: () => Promise<void>
  fetchSystemConfig: () => Promise<void>
  updateSystemConfig: (config: SystemConfig) => Promise<void>
  reloadSystem: () => Promise<void>

  // UI 控制
  setAutoRefresh: (enabled: boolean) => void
  setRefreshInterval: (interval: number) => void
}
