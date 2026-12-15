// ================= 系统监控类型统一导出 =================

// 服务器状态相关类型
export type {
  OSInfo,
  CPUInfo,
  RAMInfo,
  DiskInfo,
  ServerState,
  SystemStateResponse,
  HealthLevel,
  SystemStats,
} from './server'

// 系统配置相关类型
export type {
  SystemConfig,
  SetSystemConfigRequest,
  SystemConfigResponse,
  ReloadSystemRequest,
  ConfigValidationResult,
} from './config'

// UI组件相关类型
export type {
  ProgressColor,
  SystemInfoCardProps,
  CircularProgressProps,
  SystemConfigFormProps,
  ServerStateCardProps,
} from './ui'

// 状态管理相关类型
export type { SystemMonitorState } from './state'
