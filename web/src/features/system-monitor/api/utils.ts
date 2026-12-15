import type { SystemConfig, ConfigValidationResult, ProgressColor, HealthLevel } from '../types'

// ==================== 工具函数 ====================

/**
 * 格式化字节数为可读格式
 */
export const formatBytes = (bytes: number, decimals: number = 2): string => {
  if (bytes === 0) return '0 Bytes'

  const k = 1024
  const dm = decimals < 0 ? 0 : decimals
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB']

  const i = Math.floor(Math.log(bytes) / Math.log(k))

  return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i]
}

/**
 * 格式化MB为GB
 */
export const formatMbToGb = (mb: number, decimals: number = 2): string => {
  return (mb / 1024).toFixed(decimals)
}

/**
 * 获取进度条颜色
 */
export const getProgressColor = (percentage: number): string => {
  if (percentage <= 20) return '#5cb87a'
  if (percentage <= 40) return '#e6a23c'
  if (percentage <= 80) return '#f56c6c'
  return '#f56c6c'
}

/**
 * 获取进度条颜色配置
 */
export const getProgressColors = (): ProgressColor[] => [
  { color: '#5cb87a', percentage: 20 },
  { color: '#e6a23c', percentage: 40 },
  { color: '#f56c6c', percentage: 80 },
]

/**
 * 格式化CPU使用率
 */
export const formatCpuUsage = (usage: number): string => {
  return usage.toFixed(1) + '%'
}

/**
 * 获取系统状态等级
 */
export const getSystemHealthLevel = (
  cpuUsage: number,
  ramUsage: number,
  diskUsage: number
): HealthLevel => {
  const maxUsage = Math.max(cpuUsage, ramUsage, diskUsage)

  if (maxUsage <= 60) return 'good'
  if (maxUsage <= 80) return 'warning'
  return 'danger'
}

/**
 * 格式化运行时间
 */
export const formatUptime = (seconds: number): string => {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)

  if (days > 0) {
    return `${days}天 ${hours}小时 ${minutes}分钟`
  } else if (hours > 0) {
    return `${hours}小时 ${minutes}分钟`
  } else {
    return `${minutes}分钟`
  }
}

/**
 * 验证系统配置
 */
export const validateSystemConfig = (config: SystemConfig): ConfigValidationResult => {
  const errors: string[] = []

  // 验证基本配置
  if (!config.system.addr) {
    errors.push('服务器地址不能为空')
  }

  if (config.system['iplimit-count'] < 0) {
    errors.push('IP限制次数不能为负数')
  }

  if (config.system['iplimit-time'] < 0) {
    errors.push('IP限制时间不能为负数')
  }

  // 验证数据库配置
  if (config.system['db-type'] === 'mysql' && config.mysql) {
    if (!config.mysql.path) errors.push('MySQL主机地址不能为空')
    if (!config.mysql.port) errors.push('MySQL端口不能为空')
    if (!config.mysql['db-name']) errors.push('MySQL数据库名不能为空')
    if (!config.mysql.username) errors.push('MySQL用户名不能为空')
  }

  // 验证Redis配置
  if (config.system['use-redis'] && config.redis) {
    if (!config.redis.addr) errors.push('Redis地址不能为空')
  }

  // 验证OSS配置
  if (config.system['oss-type'] === 'qiniu' && config.qiniu) {
    if (!config.qiniu.bucket) errors.push('七牛云存储桶名不能为空')
    if (!config.qiniu['access-key']) errors.push('七牛云AccessKey不能为空')
    if (!config.qiniu['secret-key']) errors.push('七牛云SecretKey不能为空')
  }

  return {
    valid: errors.length === 0,
    errors,
  }
}
