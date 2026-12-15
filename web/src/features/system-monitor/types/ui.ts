// ================= UI组件相关类型 =================

import type { ServerState } from './server'
import type { SystemConfig } from './config'

/**
 * 进度条颜色配置
 */
export interface ProgressColor {
  color: string
  percentage: number
}

/**
 * 系统信息卡片属性
 */
export interface SystemInfoCardProps {
  title: string
  loading?: boolean
  children: React.ReactNode
  className?: string
}

/**
 * 进度环形图属性
 */
export interface CircularProgressProps {
  percentage: number
  size?: 'small' | 'medium' | 'large'
  strokeWidth?: number
  colors?: ProgressColor[]
}

/**
 * 系统配置表单属性
 */
export interface SystemConfigFormProps {
  config: SystemConfig
  loading?: boolean
  onSubmit: (config: SystemConfig) => void
  onCancel?: () => void
}

/**
 * 服务器状态卡片属性
 */
export interface ServerStateCardProps {
  serverState: ServerState
  loading?: boolean
  autoRefresh?: boolean
  onToggleAutoRefresh?: (enabled: boolean) => void
}
