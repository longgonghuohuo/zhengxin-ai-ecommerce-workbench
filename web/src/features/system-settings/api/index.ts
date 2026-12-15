/**
 * 系统设置模块API接口
 */

// 系统配置API
export {
  getSystemConfig,
  setSystemConfig,
  reloadSystem,
  testEmail,
  testDatabaseConnection,
  generateUUID,
} from './system-config'

// 重新导出类型供外部使用
export type * from '../types'
