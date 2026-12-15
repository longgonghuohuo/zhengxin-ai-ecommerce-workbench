// ================= 服务器状态相关类型 =================

/**
 * 操作系统信息
 */
export interface OSInfo {
  goos: string
  numCpu: number
  compiler: string
  goVersion: string
  numGoroutine: number
}

/**
 * CPU信息
 */
export interface CPUInfo {
  cores: number
  cpus: number[]
}

/**
 * 内存信息
 */
export interface RAMInfo {
  totalMb: number
  usedMb: number
  usedPercent: number
  totalGb: number
  usedGb: number
}

/**
 * 磁盘信息
 */
export interface DiskInfo {
  mountPoint: string
  totalMb: number
  usedMb: number
  totalGb: number
  usedGb: number
  usedPercent: number
}

/**
 * 服务器状态
 */
export interface ServerState {
  os: OSInfo
  cpu: CPUInfo
  ram: RAMInfo
  disk: DiskInfo[]
}

/**
 * 系统状态响应
 */
export interface SystemStateResponse {
  server: ServerState
}

/**
 * 系统健康状态
 */
export type HealthLevel = 'good' | 'warning' | 'danger'

/**
 * 系统统计信息
 */
export interface SystemStats {
  cpuUsage: number
  ramUsage: number
  diskUsage: number
  healthLevel: HealthLevel
}
